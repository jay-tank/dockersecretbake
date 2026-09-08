-- Fixes the DI001 finding raised by 002_create_orders_unindexed_fk.sql:
-- adds a leading-column index that covers orders.user_id.
CREATE INDEX CONCURRENTLY idx_orders_user_id ON orders (user_id);
