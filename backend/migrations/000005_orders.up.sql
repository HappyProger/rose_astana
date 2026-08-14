CREATE SEQUENCE orders_number_seq;

CREATE TABLE orders (
    id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),

    -- Human-readable reference the customer quotes on the phone.
    order_number text NOT NULL UNIQUE DEFAULT (
        'GLD-' || to_char(now(), 'YYMMDD') || '-' ||
        lpad(nextval('orders_number_seq')::text, 4, '0')
    ),

    -- Checkout is available to guests, so the user link is optional.
    user_id uuid REFERENCES users (id) ON DELETE SET NULL,

    customer_name  text NOT NULL,
    customer_phone text NOT NULL,
    customer_email citext,

    delivery_address   text NOT NULL,
    delivery_date      date NOT NULL,
    delivery_time_slot text NOT NULL,
    comment            text NOT NULL DEFAULT '',

    payment_method text NOT NULL
        CHECK (payment_method IN ('cash', 'card_on_delivery', 'kaspi', 'bank_transfer')),

    status text NOT NULL DEFAULT 'new'
        CHECK (status IN ('new', 'confirmed', 'assembling', 'delivering', 'completed', 'cancelled')),

    -- Totals are snapshotted at checkout: later price edits must not rewrite
    -- the history of what the customer actually agreed to pay.
    subtotal     bigint NOT NULL CHECK (subtotal >= 0),
    delivery_fee bigint NOT NULL DEFAULT 0 CHECK (delivery_fee >= 0),
    total        bigint NOT NULL CHECK (total >= 0),

    -- Set once the Telegram notification succeeds, so a retry sweep can find
    -- orders the admin was never told about.
    notified_at timestamptz,

    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX orders_user_id_idx ON orders (user_id);
CREATE INDEX orders_status_created_idx ON orders (status, created_at DESC);
CREATE INDEX orders_created_at_idx ON orders (created_at DESC);
CREATE INDEX orders_delivery_date_idx ON orders (delivery_date);
CREATE INDEX orders_phone_idx ON orders (customer_phone);
CREATE INDEX orders_pending_notification_idx ON orders (created_at) WHERE notified_at IS NULL;

CREATE TRIGGER orders_set_updated_at
    BEFORE UPDATE ON orders
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE order_items (
    id       uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id uuid NOT NULL REFERENCES orders (id) ON DELETE CASCADE,

    -- Kept for reporting, but nullable: deleting a product must not erase the
    -- order it appeared in. The snapshot columns below carry the real record.
    product_id uuid REFERENCES products (id) ON DELETE SET NULL,

    product_name_ru text   NOT NULL,
    product_name_kk text   NOT NULL,
    product_slug    text   NOT NULL,
    product_image   text,
    unit_price      bigint NOT NULL CHECK (unit_price >= 0),
    quantity        integer NOT NULL CHECK (quantity > 0),
    total           bigint NOT NULL CHECK (total >= 0),

    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX order_items_order_id_idx ON order_items (order_id);
CREATE INDEX order_items_product_id_idx ON order_items (product_id);
