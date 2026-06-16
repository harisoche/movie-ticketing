#!/usr/bin/env bash
#
# End-to-end smoke test covering Phases 01-04:
#   - Health
#   - Auth (register, login, logout, /me)
#   - Catalogue (categories, events with filter+search+sort, event detail)
#   - Order (create, list, detail, cancel, stock check)
#   - Payment + Tickets (pay, generated tickets, QR check, ownership isolation)
#
# Requires:
#   - API running at $BASE_URL (default http://localhost:8080)
#   - Postgres migrated + seed data present
#   - jq and python3 on PATH
#
# Each run uses fresh emails (epoch-nano suffix) so it is idempotent across runs.

set -euo pipefail

BASE_URL="${BASE_URL:-http://localhost:8080}"
PASS=0
FAIL=0

stamp=$(date +%s%N)
EMAIL1="alice_${stamp}@example.com"
EMAIL2="bob_${stamp}@example.com"
PW="password123"

py() { python3 -c "$1"; }
jget() { py "import json,sys; d=json.load(sys.stdin); print($1)"; }

req() { curl -sS -w '\n%{http_code}' "$@"; }
body() { sed '$d'; }
status() { tail -n1; }

check_status() {
  local got="$1" want="$2" name="$3"
  if [[ "$got" == "$want" ]]; then
    echo "  OK  [$got] $name"
    PASS=$((PASS+1))
  else
    echo "  FAIL [$got, want $want] $name"
    FAIL=$((FAIL+1))
  fi
}

assert_eq() {
  local got="$1" want="$2" name="$3"
  if [[ "$got" == "$want" ]]; then
    echo "  OK  [=$got] $name"
    PASS=$((PASS+1))
  else
    echo "  FAIL [got=$got want=$want] $name"
    FAIL=$((FAIL+1))
  fi
}

assert_match() {
  local got="$1" pattern="$2" name="$3"
  if [[ "$got" == $pattern ]]; then
    echo "  OK  [match] $name"
    PASS=$((PASS+1))
  else
    echo "  FAIL [got=$got pattern=$pattern] $name"
    FAIL=$((FAIL+1))
  fi
}

section() { echo; echo "=== $1 ==="; }

section "Phase 01 — Auth"

r=$(req "$BASE_URL/health")
check_status "$(echo "$r" | status)" 200 "/health"

r=$(req -X POST "$BASE_URL/api/v1/auth/register" -H 'Content-Type: application/json' \
  -d "{\"name\":\"Alice\",\"email\":\"$EMAIL1\",\"password\":\"$PW\"}")
check_status "$(echo "$r" | status)" 201 "register Alice"
TOKEN_A=$(echo "$r" | body | jget "d['data']['access_token']")

r=$(req -X POST "$BASE_URL/api/v1/auth/register" -H 'Content-Type: application/json' \
  -d "{\"name\":\"Bob\",\"email\":\"$EMAIL2\",\"password\":\"$PW\"}")
check_status "$(echo "$r" | status)" 201 "register Bob"

r=$(req -X POST "$BASE_URL/api/v1/auth/register" -H 'Content-Type: application/json' \
  -d "{\"name\":\"X\",\"email\":\"$EMAIL1\",\"password\":\"$PW\"}")
check_status "$(echo "$r" | status)" 422 "register short name → 422"

r=$(req -X POST "$BASE_URL/api/v1/auth/register" -H 'Content-Type: application/json' \
  -d "{\"name\":\"Alice 2\",\"email\":\"$EMAIL1\",\"password\":\"$PW\"}")
check_status "$(echo "$r" | status)" 409 "duplicate email → 409"

r=$(req -X POST "$BASE_URL/api/v1/auth/login" -H 'Content-Type: application/json' \
  -d "{\"email\":\"$EMAIL1\",\"password\":\"$PW\"}")
check_status "$(echo "$r" | status)" 200 "login Alice"
TOKEN_A=$(echo "$r" | body | jget "d['data']['access_token']")

r=$(req -X POST "$BASE_URL/api/v1/auth/login" -H 'Content-Type: application/json' \
  -d "{\"email\":\"$EMAIL1\",\"password\":\"nope\"}")
check_status "$(echo "$r" | status)" 401 "wrong password → 401"

r=$(req -X POST "$BASE_URL/api/v1/auth/login" -H 'Content-Type: application/json' \
  -d "{\"email\":\"$EMAIL2\",\"password\":\"$PW\"}")
TOKEN_B=$(echo "$r" | body | jget "d['data']['access_token']")
check_status "$(echo "$r" | status)" 200 "login Bob"

r=$(req "$BASE_URL/api/v1/me" -H "Authorization: Bearer $TOKEN_A")
check_status "$(echo "$r" | status)" 200 "/me with token"

r=$(req "$BASE_URL/api/v1/me")
check_status "$(echo "$r" | status)" 401 "/me without token → 401"

r=$(req -X PATCH "$BASE_URL/api/v1/me" -H "Authorization: Bearer $TOKEN_A" \
  -H 'Content-Type: application/json' -d '{"name":"Alice Updated"}')
check_status "$(echo "$r" | status)" 200 "PATCH /me"
got_name=$(echo "$r" | body | jget "d['data']['name']")
assert_eq "$got_name" "Alice Updated" "name updated"

section "Phase 02 — Catalogue"

r=$(req "$BASE_URL/api/v1/categories")
check_status "$(echo "$r" | status)" 200 "GET /categories"
cat_count=$(echo "$r" | body | jget "len(d['data'])")
assert_eq "$cat_count" "5" "5 seeded categories"

r=$(req "$BASE_URL/api/v1/events")
check_status "$(echo "$r" | status)" 200 "GET /events"
ev_total=$(echo "$r" | body | jget "d['meta']['total']")
assert_eq "$ev_total" "3" "3 published events"

r=$(req "$BASE_URL/api/v1/events?search=music")
titles=$(echo "$r" | body | jget "[e['title'] for e in d['data']]")
assert_eq "$titles" "['Bandung Music Festival']" "search 'music'"

r=$(req "$BASE_URL/api/v1/events?category_id=2")
titles=$(echo "$r" | body | jget "[e['title'] for e in d['data']]")
assert_eq "$titles" "['Jakarta Developer Conference']" "filter category_id=2"

r=$(req "$BASE_URL/api/v1/events?city=Bandung")
titles=$(echo "$r" | body | jget "[e['title'] for e in d['data']]")
assert_eq "$titles" "['Bandung Music Festival']" "filter city=Bandung"

r=$(req "$BASE_URL/api/v1/events?sort=price_asc")
ord=$(echo "$r" | body | jget "[int(e['min_price']) for e in d['data']]")
assert_eq "$ord" "[25000, 75000, 100000]" "sort price_asc"

r=$(req "$BASE_URL/api/v1/events/1")
check_status "$(echo "$r" | status)" 200 "event detail id=1"
tt_count=$(echo "$r" | body | jget "len(d['data']['ticket_types'])")
assert_eq "$tt_count" "2" "event 1 has 2 ticket types"

r=$(req "$BASE_URL/api/v1/events/999")
check_status "$(echo "$r" | status)" 404 "event 999 → 404"

section "Phase 03 — Orders"

# Pick ticket_type_id=5 (Student, 25k, quota 1000) to avoid colliding with stock from earlier runs.
r=$(req -X POST "$BASE_URL/api/v1/orders" -H "Authorization: Bearer $TOKEN_A" \
  -H 'Content-Type: application/json' -d '{"ticket_type_id":5,"quantity":2}')
check_status "$(echo "$r" | status)" 201 "create order tt=5 qty=2"
ORDER_ID=$(echo "$r" | body | jget "d['data']['id']")
ORDER_CODE=$(echo "$r" | body | jget "d['data']['order_code']")
assert_match "$ORDER_CODE" "ORD-*-*" "order_code format"

r=$(req -X POST "$BASE_URL/api/v1/orders" -H "Authorization: Bearer $TOKEN_A" \
  -H 'Content-Type: application/json' -d '{"ticket_type_id":5,"quantity":11}')
check_status "$(echo "$r" | status)" 422 "quantity 11 → 422"

r=$(req -X POST "$BASE_URL/api/v1/orders" -H "Authorization: Bearer $TOKEN_A" \
  -H 'Content-Type: application/json' -d '{"ticket_type_id":999,"quantity":1}')
check_status "$(echo "$r" | status)" 404 "unknown ticket_type → 404"

r=$(req -X POST "$BASE_URL/api/v1/orders" \
  -H 'Content-Type: application/json' -d '{"ticket_type_id":5,"quantity":1}')
check_status "$(echo "$r" | status)" 401 "create order without auth → 401"

r=$(req "$BASE_URL/api/v1/orders" -H "Authorization: Bearer $TOKEN_A")
check_status "$(echo "$r" | status)" 200 "list orders"
mine=$(echo "$r" | body | jget "d['meta']['total']")

r=$(req "$BASE_URL/api/v1/orders/$ORDER_ID" -H "Authorization: Bearer $TOKEN_A")
check_status "$(echo "$r" | status)" 200 "order detail (owner)"

r=$(req "$BASE_URL/api/v1/orders/$ORDER_ID" -H "Authorization: Bearer $TOKEN_B")
check_status "$(echo "$r" | status)" 404 "order detail (other user) → 404"

# Stock-restore via cancel of a throwaway order
r=$(req -X POST "$BASE_URL/api/v1/orders" -H "Authorization: Bearer $TOKEN_A" \
  -H 'Content-Type: application/json' -d '{"ticket_type_id":6,"quantity":3}')
THROWAWAY=$(echo "$r" | body | jget "d['data']['id']")
r=$(req -X POST "$BASE_URL/api/v1/orders/$THROWAWAY/cancel" -H "Authorization: Bearer $TOKEN_A")
check_status "$(echo "$r" | status)" 200 "cancel throwaway"
got_status=$(echo "$r" | body | jget "d['data']['status']")
assert_eq "$got_status" "cancelled" "throwaway is cancelled"

r=$(req -X POST "$BASE_URL/api/v1/orders/$THROWAWAY/cancel" -H "Authorization: Bearer $TOKEN_A")
check_status "$(echo "$r" | status)" 400 "double-cancel → 400"

section "Phase 04 — Payment + Tickets"

r=$(req -X POST "$BASE_URL/api/v1/orders/$ORDER_ID/pay" -H "Authorization: Bearer $TOKEN_B" \
  -H 'Content-Type: application/json' -d '{"payment_method":"bank_transfer"}')
check_status "$(echo "$r" | status)" 404 "pay other user's order → 404"

r=$(req -X POST "$BASE_URL/api/v1/orders/$ORDER_ID/pay" -H "Authorization: Bearer $TOKEN_A" \
  -H 'Content-Type: application/json' -d '{"payment_method":"cash"}')
check_status "$(echo "$r" | status)" 422 "invalid method → 422"

r=$(req -X POST "$BASE_URL/api/v1/orders/$ORDER_ID/pay" -H "Authorization: Bearer $TOKEN_A" \
  -H 'Content-Type: application/json' -d '{"payment_method":"bank_transfer"}')
check_status "$(echo "$r" | status)" 200 "pay → 200"
tcount=$(echo "$r" | body | jget "d['data']['generated_ticket_count']")
assert_eq "$tcount" "2" "2 tickets generated"
pay_code=$(echo "$r" | body | jget "d['data']['payment_code']")
assert_match "$pay_code" "PAY-*-*" "payment_code format"

r=$(req -X POST "$BASE_URL/api/v1/orders/$ORDER_ID/pay" -H "Authorization: Bearer $TOKEN_A" \
  -H 'Content-Type: application/json' -d '{"payment_method":"bank_transfer"}')
check_status "$(echo "$r" | status)" 400 "double-pay → 400"

r=$(req "$BASE_URL/api/v1/tickets" -H "Authorization: Bearer $TOKEN_A")
check_status "$(echo "$r" | status)" 200 "Alice list tickets"
tlen=$(echo "$r" | body | jget "len(d['data'])")
TICKET_ID=$(echo "$r" | body | jget "d['data'][0]['id']")
ticket_code=$(echo "$r" | body | jget "d['data'][0]['ticket_code']")
assert_match "$ticket_code" "TIX-*-*" "ticket_code format"

r=$(req "$BASE_URL/api/v1/tickets/$TICKET_ID" -H "Authorization: Bearer $TOKEN_A")
check_status "$(echo "$r" | status)" 200 "Alice ticket detail"
qr=$(echo "$r" | body | jget "d['data']['qr_code_value']")
assert_match "$qr" "${ticket_code}-*" "QR starts with ticket code"

r=$(req "$BASE_URL/api/v1/tickets/$TICKET_ID" -H "Authorization: Bearer $TOKEN_B")
check_status "$(echo "$r" | status)" 404 "Bob can't see Alice's ticket"

section "Auth lifecycle — logout invalidates token"
r=$(req -X POST "$BASE_URL/api/v1/auth/logout" -H "Authorization: Bearer $TOKEN_A")
check_status "$(echo "$r" | status)" 200 "logout"
r=$(req "$BASE_URL/api/v1/me" -H "Authorization: Bearer $TOKEN_A")
check_status "$(echo "$r" | status)" 401 "/me after logout → 401"

echo
echo "========================================"
echo "  RESULTS:  PASS=$PASS  FAIL=$FAIL"
echo "========================================"
if [[ "$FAIL" -gt 0 ]]; then
  exit 1
fi
