# oidc-example

Go backend with OIDC JWT auth using [GoTrue](https://github.com/supabase/auth) and [go-oidc](https://github.com/coreos/go-oidc).

## Quick Start

```bash
# 1. Generate JWT signing key
go run ./cmd/keygen/
cp .env.gotrue-es256 .env

# 2. Start GoTrue + Postgres
docker compose up -d

# 3. Start the API server
go run ./cmd/server/
```

## API

| Endpoint | Auth | Response |
|---|---|---|
| `GET /api/public/hello` | Optional | `"Hello, world!"` or `"Hello, {sub}!"` |
| `GET /api/hello` | Required | `"Hello, {sub}!"` or 401 |

## Commands

```bash
go run ./cmd/keygen/             # Generate ES256 key pair
go run ./cmd/svc-jwt/ --list     # List all users via admin API
go run ./cmd/svc-jwt/ <email>    # Get user by email
go run ./cmd/svc-jwt/ <uuid>     # Get user by ID
```
