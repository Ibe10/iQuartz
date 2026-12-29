-- The daily sales report reads one day of orders.
CREATE INDEX sales_orders_created_at_idx ON sales_orders (created_at);
