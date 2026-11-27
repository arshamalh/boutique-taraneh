-- Users and sessions -------------------------------------------------------

CREATE TABLE users (
    id            BIGSERIAL PRIMARY KEY,
    phone         TEXT        NOT NULL UNIQUE,          -- normalized 09xxxxxxxxx
    name          TEXT        NOT NULL DEFAULT '',
    password_hash TEXT        NOT NULL,
    is_admin      BOOLEAN     NOT NULL DEFAULT FALSE,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE sessions (
    token_hash BYTEA       PRIMARY KEY,                 -- sha256 of the cookie token
    user_id    BIGINT      NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX sessions_user_idx ON sessions (user_id);

-- Catalog -------------------------------------------------------------------

CREATE TABLE categories (
    id         BIGSERIAL PRIMARY KEY,
    slug       TEXT NOT NULL UNIQUE,
    name       TEXT NOT NULL,
    sort_order INT  NOT NULL DEFAULT 0
);

CREATE TABLE products (
    id               BIGSERIAL PRIMARY KEY,
    slug             TEXT        NOT NULL UNIQUE,
    name             TEXT        NOT NULL,
    description      TEXT        NOT NULL DEFAULT '',
    category_id      BIGINT      REFERENCES categories(id) ON DELETE SET NULL,
    price            BIGINT      NOT NULL DEFAULT 0 CHECK (price >= 0),          -- Toman
    compare_at_price BIGINT      CHECK (compare_at_price >= 0),                  -- "was" price
    status           TEXT        NOT NULL DEFAULT 'draft'
                                 CHECK (status IN ('draft', 'active', 'archived')),
    featured         BOOLEAN     NOT NULL DEFAULT FALSE,
    source_ref       TEXT        UNIQUE,  -- e.g. Instagram post id, keeps imports idempotent
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX products_listing_idx ON products (status, category_id, created_at DESC);

CREATE TABLE product_variants (
    id         BIGSERIAL PRIMARY KEY,
    product_id BIGINT NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    size       TEXT   NOT NULL DEFAULT '',
    color      TEXT   NOT NULL DEFAULT '',
    stock      INT    NOT NULL DEFAULT 0 CHECK (stock >= 0),
    UNIQUE (product_id, size, color)
);

CREATE TABLE media (
    id         BIGSERIAL PRIMARY KEY,
    product_id BIGINT      REFERENCES products(id) ON DELETE CASCADE,
    kind       TEXT        NOT NULL CHECK (kind IN ('image', 'video')),
    path       TEXT        NOT NULL,           -- relative to MEDIA_DIR
    alt        TEXT        NOT NULL DEFAULT '',
    sort_order INT         NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX media_product_idx ON media (product_id, sort_order);

-- Orders (payment gateway comes later; orders wait in pending_payment) ------

CREATE TABLE orders (
    id          BIGSERIAL PRIMARY KEY,
    user_id     BIGINT      NOT NULL REFERENCES users(id),
    status      TEXT        NOT NULL DEFAULT 'pending_payment'
                            CHECK (status IN ('pending_payment', 'paid', 'shipped', 'delivered', 'cancelled')),
    total       BIGINT      NOT NULL,
    recipient   TEXT        NOT NULL,
    phone       TEXT        NOT NULL,
    province    TEXT        NOT NULL,
    city        TEXT        NOT NULL,
    address     TEXT        NOT NULL,
    postal_code TEXT        NOT NULL DEFAULT '',
    note        TEXT        NOT NULL DEFAULT '',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX orders_user_idx ON orders (user_id, created_at DESC);

CREATE TABLE order_items (
    id         BIGSERIAL PRIMARY KEY,
    order_id   BIGINT NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    product_id BIGINT REFERENCES products(id) ON DELETE SET NULL,
    variant_id BIGINT REFERENCES product_variants(id) ON DELETE SET NULL,
    name       TEXT   NOT NULL,       -- snapshot at order time
    size       TEXT   NOT NULL DEFAULT '',
    color      TEXT   NOT NULL DEFAULT '',
    unit_price BIGINT NOT NULL,
    quantity   INT    NOT NULL CHECK (quantity > 0)
);

-- Starting categories, taken from the shop's Instagram bio ------------------

INSERT INTO categories (slug, name, sort_order) VALUES
    ('women',     'زنانه',              1),
    ('men',       'مردانه',             2),
    ('kids',      'بچگانه',             3),
    ('sleepwear', 'لباس راحتی و خواب',  4),
    ('underwear', 'لباس زیر',           5),
    ('scarves',   'شال و روسری',        6),
    ('socks',     'جوراب',              7);
