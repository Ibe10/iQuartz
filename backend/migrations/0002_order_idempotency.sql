-- Lets a client retry POST /api/orders safely. The key lives on the order itself,
-- so "the order exists" and "the key is used" can never disagree.
ALTER TABLE sales_orders
    ADD COLUMN idempotency_key TEXT UNIQUE,
    ADD COLUMN request_hash    BYTEA, -- tells a retry apart from a reused key
    ADD CHECK ((idempotency_key IS NULL) = (request_hash IS NULL));
