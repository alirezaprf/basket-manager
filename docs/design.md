# Following one basket update

## From token to row

```mermaid
sequenceDiagram
    participant Client
    participant Echo as Echo + JWT
    participant Handler as Basket handler
    participant DB as PostgreSQL
    Client->>Echo: PATCH /basket/1 with Bearer token
    Echo->>Handler: Verified user ID and request
    Handler->>Handler: Validate supplied fields
    Handler->>DB: Update pending row owned by this user
    alt One row matched
        DB-->>Handler: Updated row
        Handler-->>Client: 200 and basket
    else No match
        DB-->>Handler: Zero rows
        Handler-->>Client: 400
    end
```

[Sign-up and login](../handlers/auth.go) use URL-encoded form fields. A GORM hook hashes the password with bcrypt. Login compares the hash and issues an HS256 token with a user ID and a 24-hour expiry. The [middleware](../middlewares/jwt.go) supplies the verified identity to the basket routes.

The [handler](../handlers/basket.go) builds a map containing only supplied fields. The [database layer](../db/db.go) combines the model's primary key with the user and state filters. For a state-only completion, the logical SQL is equivalent to the following, omitting GORM's timestamp bookkeeping.

```sql
UPDATE baskets
SET state = true
WHERE id = $1 AND user_id = $2 AND state = false
RETURNING *;
```

This prevents a stale edit from modifying a completed basket. Two data edits to the same **pending** basket can still overwrite one another. The API has no version column or compare-and-swap check for those requests.

## Why omitted fields matter

The original update bound a full Go struct and wrote both fields every time. A state-only request could therefore send an empty string to the JSONB column. The revised handler uses pointers for the input fields and adds only present values to the update map. The tests verify that completion preserves the previous items.

The [basket model](../models/basket.go) converts the database boolean to the strings `PENDING` and `COMPLETED`. A missing state defaults to pending on creation. Clients may also supply the completed state when creating a basket. Deleting a completed basket is permitted for its owner.

```mermaid
erDiagram
    USERS ||--o{ BASKETS : owns
    USERS {
        bigint id PK
        text username UK
        text password
    }
    BASKETS {
        bigint id PK
        bigint user_id FK
        jsonb data
        boolean state
        timestamp created_at
        timestamp updated_at
    }
```

## Endpoint reference

| Method and path | Request | Result |
| --- | --- | --- |
| `POST /signup` | Form fields `username` and `password` | Creates a user |
| `POST /login` | Same form | Returns a token |
| `GET /basket/` | Bearer token | Lists the caller's baskets |
| `POST /basket/` | Optional `data` string and `state` | Returns basket and owner IDs |
| `GET /basket/:id` | Positive basket ID | Returns one owned basket |
| `PATCH /basket/:id` | `data`, `state` or both | Updates a pending basket |
| `DELETE /basket/:id` | Positive basket ID | Reports whether a row was deleted |

The payload accepts arbitrary valid JSON inside the data string. It does not enforce a particular product schema. The two-account test covers ownership, malformed data, completion, reopening and deletion. The other tests exercise credential validation and state serialization without a database.

[Return to the walkthrough](../README.md)
