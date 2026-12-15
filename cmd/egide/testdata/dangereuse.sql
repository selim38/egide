-- Ajoute le suivi des commandes.
CREATE TABLE order_events (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  order_id bigint NOT NULL
);
CREATE INDEX order_events_order_id_idx ON order_events (order_id);

ALTER TABLE orders ADD COLUMN status text NOT NULL;

CREATE INDEX orders_status_idx ON orders (status);
