-- The bouquet constructor lets a customer assemble their own bouquet: pick
-- flower types and how many stems of each, then choose the wrapping.
--
-- Flowers are modelled separately from products rather than as products in a
-- "components" category. A single stem is not a sellable bouquet: it has no
-- slug worth indexing, no product page, and its stock is counted in stems
-- rather than in finished items. Reusing products would also put every stem
-- into the catalog, the sitemap and the search index.

CREATE TABLE flowers (
    id      uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    slug    text NOT NULL UNIQUE,
    name_ru text NOT NULL,
    name_kk text NOT NULL,

    -- Price of one stem, in whole tenge like everywhere else.
    price bigint NOT NULL CHECK (price >= 0),

    -- Counted in stems. The constructor shows this so a customer can see
    -- there are only 12 white roses left before building around them.
    stock_quantity integer NOT NULL DEFAULT 0 CHECK (stock_quantity >= 0),

    image_path text,

    -- Hex swatch shown in the picker when a photo has not been uploaded yet,
    -- so the palette still reads as a palette.
    color_hex text NOT NULL DEFAULT '',

    -- Bounds for a single bouquet. A florist cannot physically assemble one
    -- around 300 stems, and some flowers only work in odd numbers or pairs.
    min_per_bouquet integer NOT NULL DEFAULT 1 CHECK (min_per_bouquet >= 1),
    max_per_bouquet integer NOT NULL DEFAULT 101,

    is_active  boolean     NOT NULL DEFAULT true,
    sort_order integer     NOT NULL DEFAULT 0,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),

    CONSTRAINT flowers_bouquet_bounds CHECK (max_per_bouquet >= min_per_bouquet)
);

CREATE INDEX flowers_active_sort_idx ON flowers (is_active, sort_order, name_ru);

CREATE TRIGGER flowers_set_updated_at
    BEFORE UPDATE ON flowers
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- Wrapping and finishing: kraft paper, a hat box, a basket, a ribbon.
CREATE TABLE wrappings (
    id      uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    slug    text NOT NULL UNIQUE,
    name_ru text NOT NULL,
    name_kk text NOT NULL,

    description_ru text NOT NULL DEFAULT '',
    description_kk text NOT NULL DEFAULT '',

    price      bigint NOT NULL CHECK (price >= 0),
    image_path text,

    is_active  boolean     NOT NULL DEFAULT true,
    sort_order integer     NOT NULL DEFAULT 0,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX wrappings_active_sort_idx ON wrappings (is_active, sort_order);

CREATE TRIGGER wrappings_set_updated_at
    BEFORE UPDATE ON wrappings
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- One assembled bouquet.
--
-- Totals and the composition are snapshotted at assembly time: a flower's
-- price changing overnight must not silently rewrite what is already sitting
-- in somebody's cart.
CREATE TABLE custom_bouquets (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),

    -- RESTRICT rather than CASCADE: deleting a wrapping must not quietly
    -- delete the carts and orders that used it.
    wrapping_id uuid NOT NULL REFERENCES wrappings (id) ON DELETE RESTRICT,

    flowers_total  bigint NOT NULL CHECK (flowers_total >= 0),
    wrapping_price bigint NOT NULL CHECK (wrapping_price >= 0),
    total          bigint NOT NULL CHECK (total >= 0),

    -- Denormalised composition for the florist's assembly sheet and for the
    -- Telegram notification, so neither has to join four tables to say
    -- "9 white roses, 5 eucalyptus, kraft paper".
    composition jsonb NOT NULL DEFAULT '[]'::jsonb,

    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE custom_bouquet_items (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    bouquet_id uuid NOT NULL REFERENCES custom_bouquets (id) ON DELETE CASCADE,

    -- Kept for stock arithmetic at checkout; the snapshot above is what the
    -- customer actually agreed to.
    flower_id uuid NOT NULL REFERENCES flowers (id) ON DELETE RESTRICT,

    quantity   integer NOT NULL CHECK (quantity > 0),
    unit_price bigint  NOT NULL CHECK (unit_price >= 0),

    CONSTRAINT custom_bouquet_items_unique_flower UNIQUE (bouquet_id, flower_id)
);

CREATE INDEX custom_bouquet_items_bouquet_idx ON custom_bouquet_items (bouquet_id);
CREATE INDEX custom_bouquet_items_flower_idx ON custom_bouquet_items (flower_id);

-- A cart line now holds either a catalog product or an assembled bouquet.
ALTER TABLE cart_items
    ALTER COLUMN product_id DROP NOT NULL,
    ADD COLUMN bouquet_id uuid REFERENCES custom_bouquets (id) ON DELETE CASCADE,
    ADD CONSTRAINT cart_items_one_subject
        CHECK (num_nonnulls(product_id, bouquet_id) = 1);

-- The existing UNIQUE (cart_id, product_id) stops a product appearing twice.
-- It does not constrain bouquets, because NULLs are distinct in a unique
-- index — which is exactly right: two assembled bouquets are two different
-- things even if their composition happens to match.
CREATE INDEX cart_items_bouquet_idx ON cart_items (bouquet_id);

-- Orders keep the composition as text, so a past order stays readable even
-- after the bouquet row and the flowers behind it are gone.
ALTER TABLE order_items
    ADD COLUMN bouquet_composition jsonb;
