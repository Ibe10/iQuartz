# StockFlow

A small inventory and sales module: manage products, adjust stock, and record sales orders that consume stock.

- **Backend:** Go (standard library `net/http`, `pgx`) and PostgreSQL 17
- **Frontend:** React, TypeScript (strict), Vite, TanStack Query, React Router

## Run it

With Docker as the only requirement:

```bash
docker compose up
```

Open **http://localhost:3000** once the `frontend` container has started. This runs PostgreSQL, applies migrations and seed data, then starts the API (http://localhost:8081) and the UI.

The seed contains 16 products (some low, sold out or inactive) and 3 orders, one of them cancelled. To start again with fresh data, run `docker compose down -v` first. After changing code, use `docker compose up --build`.

**Port already in use?** Copy `.env.example` to `.env` and change the port there.

### Development

For hot reload, run only the database in Docker. You need Go 1.27+ and Node 22.12+.

```bash
# 1. PostgreSQL, with migrations and seed data applied
docker compose up -d migrate

# 2. API on http://localhost:8081
cd backend && go run ./cmd/stockflow serve

# 3. In a second terminal: UI on http://localhost:5173
cd frontend && npm install && npm run dev
```

If the full stack is still running, stop its API first: `docker compose stop backend frontend`.

With other ports, start the API with `ADDR` and `DATABASE_URL`, and the UI with `API_URL`, for example `API_URL=http://localhost:9000 npm run dev`.

## Test it

```bash
cd backend && go test -race ./...               # needs `docker compose up -d migrate`
cd frontend && npm test && npm run lint && npm run build
```

Backend tests run against real PostgreSQL, because the rules that matter here live in its transactions and locks. Each test creates its own temporary database and drops it afterwards, so your development data is not touched.

What the backend tests prove:

| Situation | Expected result |
|---|---|
| 50 simultaneous orders for a product with 10 in stock | exactly 10 succeed, stock is 0 |
| 60 simultaneous orders listing the same two products in opposite order | all succeed, no deadlock |
| 20 simultaneous requests with the same `Idempotency-Key` | one order, everyone gets that order |
| 20 simultaneous cancellations of one order | stock is restored once, 19 get a 409 |
| The second item of an order is short | no order, item or movement is written, no stock changes |
| Successful order or adjustment | stock and movement are written together |

## API

```bash
API=http://localhost:8081/api

# Products
curl "$API/products?search=kopi&page=1&limit=10"
curl "$API/products?status=low_stock"
curl -X POST $API/products -d '{"sku":"GRM-RFN-250","name":"Garam Refina 250 g","price":4500}'
curl -X PUT $API/products/1 -d '{"sku":"BRS-RAJ-05","name":"Beras Rajawali 5 kg","price":79000,"is_active":true}'
curl -i -X DELETE $API/products/16      # 204: never had any stock
curl -i -X DELETE $API/products/1       # 409 PRODUCT_HAS_HISTORY

# Stock
curl -X POST $API/products/2/stock -d '{"type":"in","qty":24,"note":"Delivery"}'
curl -i -X POST $API/products/5/stock -d '{"type":"out","qty":9999}'   # 409 INSUFFICIENT_STOCK
curl $API/products/2/movements

# Orders
curl -X POST $API/orders -d '{"customer":"Toko Maju","items":[{"sku":"GLA-GLK-01","qty":2},{"sku":"TEH-SRW-25","qty":5}]}'
curl $API/orders/4
curl -X POST $API/orders/4/cancel
curl -i -X POST $API/orders/4/cancel    # 409 ORDER_ALREADY_CANCELLED
curl -i -X POST $API/orders -d '{"customer":"Toko Maju","items":[{"sku":"GLA-GLK-01","qty":2},{"sku":"TSU-PSO-250","qty":999}]}'   # 409, names the SKU
curl -i -X POST $API/orders -d '{"customer":"","items":[{"sku":"NOPE","qty":0}]}'   # 400, all invalid fields at once

# Report: one day in Jakarta time, today when date is left out
curl "$API/reports/daily-sales?date=2026-12-29"

# Retry safely: run this twice, you get the same order both times
curl -i -X POST $API/orders -H 'Idempotency-Key: demo-1' -d '{"customer":"Toko Maju","items":[{"sku":"SBN-LFB-450","qty":1}]}'
```

Every error has the same shape. `fields` comes with a 400; `sku` and `available` come with `INSUFFICIENT_STOCK`.

```json
{"error": {"code": "INSUFFICIENT_STOCK", "message": "insufficient stock for TSU-PSO-250: 5 available", "sku": "TSU-PSO-250", "available": 5}}
```

| Status | Codes |
|---|---|
| 400 | `VALIDATION_ERROR` |
| 404 | `NOT_FOUND` |
| 409 | `INSUFFICIENT_STOCK`, `PRODUCT_HAS_HISTORY`, `SKU_TAKEN`, `SKU_IN_USE`, `ORDER_ALREADY_CANCELLED` |
| 422 | `IDEMPOTENCY_KEY_REUSED` |

**Additions to the given contract** (nothing in it was changed):

- `GET /api/products` accepts `status=active|inactive|low_stock`. Filtering in the browser would only see the current page.
- `GET /api/summary` feeds the summary cards with totals over all products.
- `GET /api/orders` lists orders, so existing ones can be opened from the UI.

## Design decisions

### Data safety

- **One function changes stock.** `moveStock` in `backend/internal/store/stock.go` updates the stock and writes the movement in the caller's transaction. Manual adjustments, orders and cancellations all use it, so stock always equals the sum of its movements.
- **The guard is inside the `UPDATE`.** `… WHERE id = $1 AND stock + $2 BETWEEN 0 AND …` is evaluated on the latest committed row while its lock is held. `CHECK (stock >= 0)` is the last line of defence.
- **Orders lock their products in id order** (`SELECT … ORDER BY id FOR UPDATE`) before writing anything. Orders that share products wait for each other instead of deadlocking. The `available` value in a 409 is read under the same lock, so it is exact.
- **Cancelling is a conditional update** (`… WHERE status = 'CREATED'`). Only one of several simultaneous cancellations can match.
- **Retried orders are not duplicated.** An optional `Idempotency-Key` header is stored on the order itself, in the same transaction and under a unique constraint. The same key and body return the first order in its current state, with `Idempotency-Replayed: true`; a different body gets a 422. A failed attempt does not use up its key. Keys do not expire.
- **Deleting relies on foreign keys** rather than checking for history first, because such a check could be outdated when the delete runs.

### Data model

- `last_movement_at` is **derived** from `stock_movements`, not stored on the product. There is no second copy to keep in sync, and an index on `(product_id, created_at DESC, id DESC)` makes it one index lookup per row.
- `sales_orders.total` is `BIGINT`. An `INTEGER` total overflows at about Rp 2.1 billion, which one large order can reach.
- `stock_movements.order_id` was added to trace a movement back to its order.
- `unit_price` is copied to the order item, so later price changes do not alter past sales.
- Order numbers can have gaps. A rejected order rolls back completely, but PostgreSQL sequences do not.

### Behaviour the brief leaves open

- Inactive products cannot be ordered (400). Their stock can still be adjusted.
- `POST /api/products` accepts an optional opening `stock`, recorded as a movement. `PUT` ignores `stock`: it only changes through movements.
- A SKU cannot be changed once an order refers to it (409 `SKU_IN_USE`).
- `GET /api/reports/daily-sales` counts orders by creation date in Asia/Jakarta time and leaves out cancelled orders, so cancelling an order also lowers the figures of the day it was created.
- "Total stock value" and "Low stock" include inactive products, because those goods are still in the warehouse.

### Frontend

- `src/api/client.ts` is the only module that calls `fetch`, builds URLs and parses errors. It also turns a non-JSON reply from a proxy into a normal error, so an API outage always reaches the UI with a retry button.
- `/api` is **proxied** to the backend, by Vite in development and by nginx in Docker. The browser sees one origin, so no CORS setup is needed.
- The UI does not block an overdraw itself. Its stock number may be outdated, so it lets the server decide and shows the answer next to the field that caused it.
- The order form sends an idempotency key. Submitting it again unchanged, for example after a lost connection, reuses the key; any edit creates a new one.
- Every mutation refetches server data, also after a failure: a 409 means the screen was out of date.

## What I would improve

- Authentication, and recording which user made each stock movement.
- Pagination for the movement history, which currently returns everything.
- Trigram indexes for search once there are many thousands of products.
- Browser tests in the repository, and a CI pipeline.

## Time spent

**TODO: fill in the real number of hours before submitting.**
