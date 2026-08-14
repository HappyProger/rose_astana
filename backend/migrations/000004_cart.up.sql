-- Carts live server-side so they survive a device change for signed-in users
-- and a browser restart for guests. A guest cart is addressed by an opaque
-- session token held in an httpOnly cookie; on sign-in it is merged into the
-- user's cart and the guest row is dropped.
CREATE TABLE carts (
    id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id       uuid        REFERENCES users (id) ON DELETE CASCADE,
    session_token text        UNIQUE,
    created_at    timestamptz NOT NULL DEFAULT now(),
    updated_at    timestamptz NOT NULL DEFAULT now(),

    CONSTRAINT carts_owner_present
        CHECK (user_id IS NOT NULL OR session_token IS NOT NULL)
);

-- One cart per signed-in user.
CREATE UNIQUE INDEX carts_user_id_key ON carts (user_id) WHERE user_id IS NOT NULL;

-- Lets a cleanup job sweep abandoned guest carts.
CREATE INDEX carts_updated_at_idx ON carts (updated_at) WHERE user_id IS NULL;

CREATE TRIGGER carts_set_updated_at
    BEFORE UPDATE ON carts
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE cart_items (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    cart_id    uuid        NOT NULL REFERENCES carts (id) ON DELETE CASCADE,
    product_id uuid        NOT NULL REFERENCES products (id) ON DELETE CASCADE,
    quantity   integer     NOT NULL CHECK (quantity > 0),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),

    -- Adding the same product twice bumps the quantity instead of adding a row.
    CONSTRAINT cart_items_unique_product UNIQUE (cart_id, product_id)
);

CREATE INDEX cart_items_cart_id_idx ON cart_items (cart_id);

CREATE TRIGGER cart_items_set_updated_at
    BEFORE UPDATE ON cart_items
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();
