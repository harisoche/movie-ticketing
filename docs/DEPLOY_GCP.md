# Deploy to GCP (Cloud Run + Cloud SQL)

This deploys the ticketing API so students only consume it — they never touch
the backend. Target architecture:

```
Flutter app ──HTTPS──> Cloud Run (api)            ──unix socket──> Cloud SQL (Postgres 17)
                          ▲                                            ▲
                          │                                            │
                       Secret Manager (JWT_SECRET, DB_PASSWORD)        │
                                                                       │
                       Cloud Run Job (migrate) ─────────────────────────┘
```

One container image runs both the API and the migration job — the migrate job
overrides the entrypoint to `/app/migrate`.

---

## 0. Prerequisites

```bash
gcloud auth login
gcloud config set project YOUR_PROJECT_ID

export PROJECT_ID=$(gcloud config get-value project)
export REGION=asia-southeast2          # Jakarta; change to your region
export SQL_INSTANCE=ticketing-pg
export DB_NAME=ticketing_db
export DB_USER=ticketing_user
export SERVICE=ticketing-api
export REPO=ticketing                  # Artifact Registry repo name
export IMAGE=$REGION-docker.pkg.dev/$PROJECT_ID/$REPO/api
```

Enable required APIs:

```bash
gcloud services enable \
  run.googleapis.com \
  sqladmin.googleapis.com \
  artifactregistry.googleapis.com \
  cloudbuild.googleapis.com \
  secretmanager.googleapis.com
```

---

## 1. Cloud SQL (Postgres 17)

```bash
# Cheapest tier suitable for a class
gcloud sql instances create $SQL_INSTANCE \
  --database-version=POSTGRES_17 \
  --tier=db-f1-micro \
  --region=$REGION \
  --storage-size=10GB \
  --storage-auto-increase

# DB + user
gcloud sql databases create $DB_NAME --instance=$SQL_INSTANCE

# Generate a strong password and create the user
DB_PASSWORD=$(openssl rand -base64 24)
gcloud sql users create $DB_USER --instance=$SQL_INSTANCE --password="$DB_PASSWORD"

# Full instance connection name, e.g. project:region:instance
export INSTANCE_CONN=$(gcloud sql instances describe $SQL_INSTANCE \
  --format='value(connectionName)')
echo "INSTANCE_CONN=$INSTANCE_CONN"
```

---

## 2. Secret Manager

Store the JWT secret and DB password as secrets — Cloud Run mounts them as
env vars at runtime so they never appear in deploy commands or `gcloud`
history.

```bash
JWT_SECRET=$(openssl rand -base64 48)

printf '%s' "$JWT_SECRET"   | gcloud secrets create jwt-secret  --data-file=-
printf '%s' "$DB_PASSWORD"  | gcloud secrets create db-password --data-file=-
```

---

## 3. Artifact Registry

```bash
gcloud artifacts repositories create $REPO \
  --repository-format=docker \
  --location=$REGION \
  --description="Ticketing API images"
```

---

## 4. Build and push the image

Easiest path: let Cloud Build do it (no local Docker required).

```bash
gcloud builds submit --tag $IMAGE:latest .
```

If you prefer local Docker:

```bash
gcloud auth configure-docker $REGION-docker.pkg.dev
docker build -t $IMAGE:latest .
docker push $IMAGE:latest
```

---

## 5. Run migrations (Cloud Run Job)

The Cloud Run **Job** runs the `migrate` binary once. It connects to Cloud SQL
through Cloud Run's built-in connector (Unix socket).

For Unix-socket connections, the DSN uses `host=/cloudsql/<INSTANCE_CONN>`:

```
postgres://<user>:<pass>@/<db>?host=/cloudsql/<INSTANCE_CONN>&sslmode=disable
```

`sslmode=disable` is correct here — the connection is over a local Unix
socket inside Google's network, not over the public internet.

We let `config.Load()` rebuild the DSN from `DB_*` env vars instead of
passing a literal `DATABASE_URL` — that way the password stays in Secret
Manager and never appears in `gcloud` history.

```bash
# Create the job (first time)
gcloud run jobs create ticketing-migrate \
  --image=$IMAGE:latest \
  --region=$REGION \
  --command="/app/migrate" \
  --args="up" \
  --set-cloudsql-instances=$INSTANCE_CONN \
  --set-secrets="DB_PASSWORD=db-password:latest" \
  --set-env-vars="DB_USER=$DB_USER,DB_NAME=$DB_NAME,DB_HOST=/cloudsql/$INSTANCE_CONN,DB_PORT=5432,DB_SSL_MODE=disable"

# (Subsequent times, replace `create` with `update` and keep the same flags.)

# Execute it
gcloud run jobs execute ticketing-migrate --region=$REGION --wait
```

> When `DATABASE_URL` is empty, `config.Load()` rebuilds the DSN from
> `DB_USER/PASSWORD/HOST/PORT/NAME/SSL_MODE`. Setting `DB_HOST` to the socket
> path (`/cloudsql/<INSTANCE_CONN>`) makes pgx connect through the Cloud SQL
> Unix socket exposed by Cloud Run's built-in connector.
>
> The `migrate` binary's default `-dir` is `database/migrations` and the image
> WORKDIR is `/app`, so no `-dir` flag is needed.

Re-run this job after every schema change (i.e. before deploying a new API
revision that depends on the new schema).

---

## 6. Deploy the API (Cloud Run service)

```bash
gcloud run deploy $SERVICE \
  --image=$IMAGE:latest \
  --region=$REGION \
  --platform=managed \
  --allow-unauthenticated \
  --port=8080 \
  --cpu=1 --memory=512Mi \
  --min-instances=0 --max-instances=4 \
  --set-cloudsql-instances=$INSTANCE_CONN \
  --set-secrets="JWT_SECRET=jwt-secret:latest,DB_PASSWORD=db-password:latest" \
  --set-env-vars="APP_ENV=production,APP_NAME=ticketing-api,JWT_ISSUER=ticketing-api,JWT_ACCESS_TOKEN_TTL_MINUTES=1440,ORDER_EXPIRATION_MINUTES=30,DB_USER=$DB_USER,DB_NAME=$DB_NAME,DB_HOST=/cloudsql/$INSTANCE_CONN,DB_PORT=5432,DB_SSL_MODE=disable"
```

Cloud Run will print a URL like `https://ticketing-api-xxxxx-uc.a.run.app`.
Smoke it:

```bash
curl https://YOUR-CLOUD-RUN-URL/health
# {"data":{"status":"ok"},"message":"success"}

curl https://YOUR-CLOUD-RUN-URL/api/v1/events
```

That URL is what students put in their Flutter app's `baseUrl`.

---

## 7. CI redeploy (one-liner)

After any code change:

```bash
gcloud builds submit --tag $IMAGE:latest .
gcloud run jobs execute ticketing-migrate --region=$REGION --wait      # only if migrations changed
gcloud run deploy $SERVICE --image=$IMAGE:latest --region=$REGION
```

---

## 8. Cost notes

- Cloud Run: scales to zero. With `min-instances=0` you pay near-zero when
  idle; cold start adds ~1–2s on first request after idle.
- Cloud SQL `db-f1-micro`: ~$8–10/month; this is the unavoidable floor.
- Artifact Registry: pennies for one image.

For a class that runs only during sessions you can `gcloud sql instances
patch $SQL_INSTANCE --activation-policy=NEVER` to stop the DB between
sessions and `=ALWAYS` to start it again.

---

## 9. Things students should be told

- Base URL: the Cloud Run HTTPS URL.
- Auth: `Authorization: Bearer <token>` exactly as `README.md` describes.
- CORS is open (`*`) — Flutter web works without any proxy.
- Rate limits / abuse: there are none yet. If a class needs them, add
  `echomw.RateLimiter` in `internal/delivery/http/router.go`.
