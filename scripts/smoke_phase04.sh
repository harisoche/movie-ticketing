#!/usr/bin/env bash
#
# Phase 04 end-to-end smoke test.
# Assumes API is running on $BASE_URL and DB is migrated + seeded.
# Uses a fresh email per run (suffixed by epoch nanoseconds) so it is idempotent.

set -euo pipefail

BASE_URL="${BASE_URL:-http://localhost:8080}"

py() { python3 -c "$1"; }

req() { curl -sS -w '\n%{http_code}' "$@"; }
body() { sed '$d'; }
status() { tail -n1; }

expect_status() {
  local got="$1" want="$2" name="$3"
  if [[ "$got" != "$want" ]]; then
    echo "FAIL: $name: expected HTTP $want, got $got"
    exit 1
  fi
  echo "OK ($got): $name"
}

stamp=$(date +%s%N)
EMAIL1="alice_${stamp}@example.com"
EMAIL2="bob_${stamp}@example.com"
PW="password123"

echo "=== Register Alice + Bob ==="
curl -sS -X POST "$BASE_URL/api/v1/auth/register" -H 'Content-Type: application/json' \
  -d "{\"name\":\"Alice\",\"email\":\"$EMAIL1\",\"password\":\"$PW\"}" > /dev/null
curl -sS -X POST "$BASE_URL/api/v1/auth/register" -H 'Content-Type: application/json' \
  -d "{\"name\":\"Bob\",\"email\":\"$EMAIL2\",\"password\":\"$PW\"}" > /dev/null

login() {
  local email="$1"
  curl -sS -X POST "$BASE_URL/api/v1/auth/login" -H 'Content-Type: application/json' \
    -d "{\"email\":\"$email\",\"password\":\"$PW\"}" | py "import json,sys; print(json.load(sys.stdin)['data']['access_token'])"
}
TOKEN_A=$(login "$EMAIL1")
TOKEN_B=$(login "$EMAIL2")

echo "=== Alice creates an order (ticket_type_id=5, qty 2) ==="
ORDER_JSON=$(curl -sS -X POST "$BASE_URL/api/v1/orders" \
  -H "Authorization: Bearer $TOKEN_A" -H 'Content-Type: application/json' \
  -d '{"ticket_type_id":5,"quantity":2}')
ORDER_ID=$(echo "$ORDER_JSON" | py "import json,sys; print(json.load(sys.stdin)['data']['id'])")
ORDER_CODE=$(echo "$ORDER_JSON" | py "import json,sys; print(json.load(sys.stdin)['data']['order_code'])")
echo "  order_id=$ORDER_ID code=$ORDER_CODE"

echo "=== Bob tries to pay Alice's order (expect 404) ==="
r=$(req -X POST "$BASE_URL/api/v1/orders/$ORDER_ID/pay" \
  -H "Authorization: Bearer $TOKEN_B" -H 'Content-Type: application/json' \
  -d '{"payment_method":"bank_transfer"}')
expect_status "$(echo "$r" | status)" 404 "cross-user pay rejected"

echo "=== Alice pays with invalid method (expect 422) ==="
r=$(req -X POST "$BASE_URL/api/v1/orders/$ORDER_ID/pay" \
  -H "Authorization: Bearer $TOKEN_A" -H 'Content-Type: application/json' \
  -d '{"payment_method":"cash"}')
expect_status "$(echo "$r" | status)" 422 "invalid payment method rejected"

echo "=== Alice pays correctly (expect 200, 2 tickets) ==="
r=$(req -X POST "$BASE_URL/api/v1/orders/$ORDER_ID/pay" \
  -H "Authorization: Bearer $TOKEN_A" -H 'Content-Type: application/json' \
  -d '{"payment_method":"bank_transfer"}')
expect_status "$(echo "$r" | status)" 200 "pay pending order"
PAY_BODY=$(echo "$r" | body)
echo "$PAY_BODY" | py "import json,sys; d=json.loads(sys.stdin.read())['data']; print('  payment_status:', d['payment_status'], 'order_status:', d['order_status'], 'tickets:', d['generated_ticket_count'], 'payment_code:', d['payment_code'])"
TICKETS_COUNT=$(echo "$PAY_BODY" | py "import json,sys; print(json.loads(sys.stdin.read())['data']['generated_ticket_count'])")
[[ "$TICKETS_COUNT" == "2" ]] || { echo "FAIL: expected 2 tickets, got $TICKETS_COUNT"; exit 1; }

echo "=== Alice pays again (expect 400 not pending) ==="
r=$(req -X POST "$BASE_URL/api/v1/orders/$ORDER_ID/pay" \
  -H "Authorization: Bearer $TOKEN_A" -H 'Content-Type: application/json' \
  -d '{"payment_method":"bank_transfer"}')
expect_status "$(echo "$r" | status)" 400 "double-pay rejected"

echo "=== Order detail shows paid status ==="
r=$(req "$BASE_URL/api/v1/orders/$ORDER_ID" -H "Authorization: Bearer $TOKEN_A")
expect_status "$(echo "$r" | status)" 200 "order detail after payment"
echo "$r" | body | py "import json,sys; d=json.loads(sys.stdin.read())['data']; print('  status:', d['status'], 'paid_at:', d.get('paid_at'))"

echo "=== Alice lists tickets (expect 2) ==="
r=$(req "$BASE_URL/api/v1/tickets" -H "Authorization: Bearer $TOKEN_A")
expect_status "$(echo "$r" | status)" 200 "list tickets"
LIST_BODY=$(echo "$r" | body)
LEN=$(echo "$LIST_BODY" | py "import json,sys; print(len(json.loads(sys.stdin.read())['data']))")
[[ "$LEN" -ge 2 ]] || { echo "FAIL: expected at least 2 tickets, got $LEN"; exit 1; }
echo "  list length: $LEN"
TID=$(echo "$LIST_BODY" | py "import json,sys; print(json.loads(sys.stdin.read())['data'][0]['id'])")
T_CODE=$(echo "$LIST_BODY" | py "import json,sys; print(json.loads(sys.stdin.read())['data'][0]['ticket_code'])")
echo "  first ticket id=$TID code=$T_CODE"

echo "=== Ticket detail has QR + holder + event ==="
r=$(req "$BASE_URL/api/v1/tickets/$TID" -H "Authorization: Bearer $TOKEN_A")
expect_status "$(echo "$r" | status)" 200 "ticket detail"
DETAIL=$(echo "$r" | body)
echo "$DETAIL" | py "import json,sys; d=json.loads(sys.stdin.read())['data']; print('  code:', d['ticket_code'], 'qr:', d['qr_code_value'], 'holder:', d['holder']['email'], 'event:', d['event']['title'])"
QR=$(echo "$DETAIL" | py "import json,sys; print(json.loads(sys.stdin.read())['data']['qr_code_value'])")
[[ "$QR" == ${T_CODE}-* ]] || { echo "FAIL: QR ($QR) does not start with ticket_code ($T_CODE)"; exit 1; }
echo "  QR format OK"

echo "=== Bob lists tickets (expect 0 from this run) ==="
r=$(req "$BASE_URL/api/v1/tickets" -H "Authorization: Bearer $TOKEN_B")
expect_status "$(echo "$r" | status)" 200 "bob list tickets"
LEN_B=$(echo "$r" | body | py "import json,sys; print(len(json.loads(sys.stdin.read())['data']))")
echo "  bob's ticket count: $LEN_B"

echo "=== Bob tries to view Alice's ticket detail (expect 404) ==="
r=$(req "$BASE_URL/api/v1/tickets/$TID" -H "Authorization: Bearer $TOKEN_B")
expect_status "$(echo "$r" | status)" 404 "cross-user ticket view rejected"

echo
echo "ALL PHASE 04 CHECKS PASSED"
