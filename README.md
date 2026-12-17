# Shopping Basket Manager

[![PostgreSQL integration](https://github.com/alirezaprf/basket-manager/actions/workflows/test.yml/badge.svg)](https://github.com/alirezaprf/basket-manager/actions/workflows/test.yml)
![Go](https://img.shields.io/badge/Go-006D80?logo=go&logoColor=white)
![PostgreSQL](https://img.shields.io/badge/PostgreSQL-315B7D?logo=postgresql&logoColor=white)
[![MIT](https://img.shields.io/badge/license-MIT-247560)](LICENSE)

A Go API for managing shopping baskets, originally built **December 13–16, 2023**. Each account owns its baskets. You can edit a pending basket, mark it complete, and still retrieve its contents. Once completed, it rejects further edits.

The key operation is a single conditional database update. PostgreSQL checks the basket ID, the authenticated owner and the current state at the point of writing. A client cannot reopen an order by sending `PENDING` after another request has completed it.

```mermaid
stateDiagram-v2
    [*] --> PENDING: Create
    PENDING --> PENDING: Edit data
    PENDING --> COMPLETED: Complete
    PENDING --> [*]: Delete
    COMPLETED --> [*]: Delete
```

## Try it with two accounts

The [integration test](handlers/basket_test.go) signs in as Alice and Bob against a disposable PostgreSQL instance. It uses Echo's HTTP test interface and the same JWT middleware and GORM queries as the running server.

| Operation | Alice owns basket 1 | Bob is signed in separately |
| --- | --- | --- |
| List baskets | Includes basket 1 | Empty for a new account |
| Read basket 1 | `200` | `404` |
| Edit it while pending | `200` | `400` |
| Edit it after completion | `400` | `400` |
| Delete it | `200` with `deleted: true` | `200` with `deleted: false` |

The table shows the original API's response conventions. For deletion, check the flag as well as the HTTP status. The [design notes](docs/design.md) explain the contract and the write path.

## Run locally

Use Go 1.22 or newer, Docker Compose, Bash and OpenSSL. Run from the repository root in one shell. Compose starts only PostgreSQL. The Go service runs on the host.

```bash
export POSTGRES_PASSWORD="$(openssl rand -hex 24)"
export BASKET_JWT_SECRET="$(openssl rand -hex 32)"
export BASKET_DATABASE_URL="postgres://postgres:${POSTGRES_PASSWORD}@127.0.0.1:55432/basket?sslmode=disable"

docker compose up -d --wait
go test ./...
BASKET_INTEGRATION=1 go test -count=1 -v ./handlers
go run .
```

The API listens on `127.0.0.1:1323`. Integration tests create sample accounts, so use a disposable database. Compose keeps its database volume on `docker compose down`. Reuse its original password when restarting. The local ports overlap with Celegram's default demo, so run one demo at a time.

## Create and complete a basket

Run these requests in another Bash terminal with `curl`, `jq` and OpenSSL. The original HTTP format carries basket data as a **string containing JSON**. PostgreSQL stores its contents as JSONB.

```bash
api=http://127.0.0.1:1323
user="shop-$(openssl rand -hex 5)"
pass="$(openssl rand -hex 16)"

curl -fsS -d "username=$user&password=$pass" "$api/signup"
token=$(curl -fsS -d "username=$user&password=$pass" "$api/login" | jq -r .token)
auth="Authorization: Bearer $token"

id=$(curl -fsS -H "$auth" -H 'Content-Type: application/json' \
  -d '{"data":"[{\"sku\":\"tea\",\"qty\":2}]","state":"PENDING"}' \
  "$api/basket/" | jq -r .id)

curl -fsS -X PATCH -H "$auth" -H 'Content-Type: application/json' \
  -d '{"state":"COMPLETED"}' "$api/basket/$id"

curl -fsS -H "$auth" "$api/basket/$id" | jq '{state, items: (.data | fromjson)}'
```

Expected final projection

```json
{
  "state": "COMPLETED",
  "items": [{"sku": "tea", "qty": 2}]
}
```

## History

The [eight original commits](https://github.com/alirezaprf/basket-manager/commits/bf22cafa7d30ce2dd830992a85c2b0a4cd329ba5/) preserve the author, committer, messages and timestamps from the 2023 project. Embedded database settings and JWT signing material were removed from the historical revisions. That changed the affected commit IDs.

The publication work added partial-update handling, input checks, environment-based setup, Docker Compose, documentation and tests. The original scope is basket management. Pricing, inventory and payment processing are outside the API.

[HTTP and database design](docs/design.md) · [Test workflow](.github/workflows/test.yml) · [MIT license](LICENSE)
