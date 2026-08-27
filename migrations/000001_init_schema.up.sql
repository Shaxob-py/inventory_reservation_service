CREATE TABLE products (
                          id BIGSERIAL PRIMARY KEY,
                          name TEXT NOT NULL
);

CREATE TABLE warehouses (
                            id BIGSERIAL PRIMARY KEY,
                            name TEXT NOT NULL
);

CREATE TABLE stock (
                       warehouse_id BIGINT NOT NULL REFERENCES warehouses(id),
                       product_id BIGINT NOT NULL REFERENCES products(id),
                       physical_qty INT NOT NULL DEFAULT 0 CHECK (physical_qty >= 0),
                       reserved_qty INT NOT NULL DEFAULT 0 CHECK (reserved_qty >= 0),
                       PRIMARY KEY (warehouse_id, product_id)
);

CREATE TABLE reservations (
                              id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
                              warehouse_id BIGINT NOT NULL REFERENCES warehouses(id),
                              status TEXT NOT NULL DEFAULT 'pending',
                              idempotency_key TEXT UNIQUE NOT NULL,
                              created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
                              expires_at TIMESTAMPTZ NOT NULL
);

CREATE TABLE reservation_items (
                                   reservation_id UUID NOT NULL REFERENCES reservations(id),
                                   product_id BIGINT NOT NULL REFERENCES products(id),
                                   quantity INT NOT NULL CHECK (quantity > 0),
                                   PRIMARY KEY (reservation_id, product_id)
);