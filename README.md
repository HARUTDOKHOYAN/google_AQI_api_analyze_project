# aircase-api-service

Google Maps Platform ingestion microservice for AirCase. Fetches external data
and persists it per user across six domain collections. Holds **no JWT secret**:
it authenticates every request by introspecting the token against
`auth-service`.

- **Module:** `github.com/aircase/api-service`
- **Port:** `8082`
- **Database:** `aircase_api`

## Responsibilities

- Call Google APIs (Air Quality, Weather, Routes, Roads, Geolocation, Address
  Validation, Places, Area Insights, Street View).
- Map + persist each result, stamping the owning `user_id`.
- Enforce auth via **token introspection** + a short-TTL cache (fail-closed).

## Endpoints (all under `/api/v1`, JWT required)

| Method | Path | Purpose |
|---|---|---|
| POST | `/ingest/air-quality` | current AQI at lat/lon |
| POST | `/ingest/weather` | current weather at lat/lon |
| POST | `/ingest/route` | route origin→dest + metrics |
| POST | `/ingest/location` | validate address → location record |
| POST | `/ingest/environmental` | land-use / proximity snapshot |
| GET | `/health` | liveness (public) |
| GET | `/swagger/index.html` | API docs (public) |

## How auth works (Option C — introspection)

`internal/middleware/introspect.go`:

1. Reads the `Authorization: Bearer <jwt>` header.
2. POSTs the token to `AUTH_INTROSPECT_URL` (auth-service).
3. On `active: true`, sets `user_id` in the Gin context (downstream
   `userIDFromContext` is unchanged); caches the result for
   `min(INTROSPECT_CACHE_TTL, token-remaining-life)`, keyed by a SHA-256 of the
   token.
4. **Fails closed:** missing/inactive token → 401; auth-service unreachable with
   no cached entry → 503.

`internal/authclaims/claims.go` is the contract — **duplicated** from
`aircase-auth-service`; keep the two copies identical.

## Run locally

```bash
cp .env.example .env   # set GOOGLE_API_KEY, AUTH_INTROSPECT_URL
go run ./cmd/server     # auth-service must be running for protected routes
```

Regenerate Swagger after changing handler annotations:

```bash
swag init -g cmd/server/main.go -o docs --parseInternal --parseDependency
```
