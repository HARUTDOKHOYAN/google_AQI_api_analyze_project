# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## What this service is

`aircase-api-service` (Go module `github.com/aircase/api-service`) is a Google Maps Platform **ingestion** microservice for AirCase. Each `/ingest/*` endpoint fetches data from a Google API, maps it to a domain document stamped with the owning `user_id`, and persists it to MongoDB. It runs on port **8082** against database **aircase_api**.

It holds **no JWT secret**. Every protected request is authenticated by introspecting the bearer token against `auth-service` (see Auth below).

## Commands

```bash
go run ./cmd/server          # run locally (needs auth-service up for protected routes)
go build ./cmd/server        # build
go vet ./...                 # vet
go test ./...                # tests (NOTE: there are currently no test files in the repo)

# Regenerate Swagger docs after editing handler annotations:
swag init -g cmd/server/main.go -o docs --parseInternal --parseDependency
```

Required env: `GOOGLE_API_KEY`, `AUTH_INTROSPECT_URL`. Others have defaults in `internal/config/config.go` (`PORT`, `MONGO_URI`, `MONGO_DB`, `INTROSPECT_CACHE_TTL`). The README references a `.env.example`, but none is checked in — set vars directly or create a `.env` (gitignored, loaded by godotenv).

## Architecture: the ingestion graph

Wiring lives in `cmd/server/main.go`. Each domain follows the same hexagonal chain, composed via small interfaces (defined at the consumer):

```
Google adapter  ─→  service  ─→  repository  ─→  MongoDB
(internal/external/google)  (internal/service)  (internal/repository)
        ↑                          ↑
        └────── handler (internal/handler/ingest.go) reads user_id + lat/lon, calls service.Ingest
```

Five domains are wired today: air_quality, weather, route, location, environmental. Layer responsibilities:

- **`internal/external/google`** — the only outbound adapter. Owns HTTP transport, per-API base URLs, and API-key injection (`client.go`). One file per Google API (`airquality.go`, `weather.go`, …). Returns adapter-local DTOs from `googleDTOs.go`. **This package must never import `internal/model` or the Mongo driver** — mapping DTO→domain is the service's job.
- **`internal/service`** — fetches via the adapter, maps to a `model.*` document (stamping `UserID`, `Position`, `CreatedAt`), and saves via the repository. Each service depends on narrow `…Source` / `…Store` interfaces, not concrete types.
- **`internal/repository`** — one struct per Mongo collection; thin `Save`/query methods.
- **`internal/model`** — persisted BSON documents.

To add a new ingestion domain: add the Google call (+DTO) in the adapter, a `model`, a `repository`, a `service` (with its source/store interfaces), a handler method + interface in `ingest.go`, a route in `router.go`, wiring in `main.go`, and the collection name to `domainCollections` in `internal/db/indexes.go`.

## Auth (token introspection — fail closed)

`internal/middleware/introspect.go` guards the `/api/v1` group:

1. Strips `Bearer ` from the `Authorization` header; empty → 401.
2. Checks an in-memory cache keyed by **SHA-256 of the token** (raw tokens are never used as keys or logged).
3. On miss, POSTs `{token}` to `AUTH_INTROSPECT_URL`. On `active:true` with a `user_id`, caches for `min(INTROSPECT_CACHE_TTL, token-remaining-life)` and sets `user_id` in the Gin context.
4. **Fails closed:** missing/inactive token → 401; auth-service unreachable with no cached entry → 503.

`internal/authclaims/claims.go` is the introspection contract and is **duplicated by hand** from `aircase-auth-service` — there is no shared module. Keep the two copies byte-for-byte identical; any change is a breaking change to both services.

## Conventions worth knowing

- **Geo:** positions are stored as GeoJSON `[lon, lat]` (RFC 7946 order, not lat/lon) — always build them with `model.NewGeoJSONPoint(lat, lon)`. `db.EnsureIndexes` runs on every startup (idempotent) and gives each domain collection a `2dsphere` on `position`, a `{user_id, created_at desc}` index, and a `{user_id, position 2dsphere}` index.
- **`user_id`** flows as a hex string through the Gin context and is parsed to a `bson.ObjectID` in handlers via `userIDFromContext`.
- **HTTP status mapping in handlers:** bad input → 400, missing/bad identity → 401, any downstream (Google or DB) failure → 502 (`http.StatusBadGateway`).
- Uses **`go.mongodb.org/mongo-driver/v2`** (v2 driver — `bson.ObjectID`, not the v1 `primitive.ObjectID`).
