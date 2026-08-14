-- Catalog content is bilingual (ru / kk). Two fixed locales are modelled as
-- suffixed columns rather than a translations table: it keeps every read a
-- single-row fetch with no joins, and sqlc generates flat structs for it.
-- A third locale would justify revisiting this.

CREATE TABLE categories (
    id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    slug           text        NOT NULL UNIQUE,
    name_ru        text        NOT NULL,
    name_kk        text        NOT NULL,
    description_ru text        NOT NULL DEFAULT '',
    description_kk text        NOT NULL DEFAULT '',
    image_path     text,
    parent_id      uuid        REFERENCES categories (id) ON DELETE SET NULL,
    sort_order     integer     NOT NULL DEFAULT 0,
    is_active      boolean     NOT NULL DEFAULT true,
    created_at     timestamptz NOT NULL DEFAULT now(),
    updated_at     timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX categories_parent_id_idx ON categories (parent_id);
CREATE INDEX categories_active_sort_idx ON categories (is_active, sort_order);

CREATE TRIGGER categories_set_updated_at
    BEFORE UPDATE ON categories
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE products (
    id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    slug           text        NOT NULL UNIQUE,
    category_id    uuid        NOT NULL REFERENCES categories (id) ON DELETE RESTRICT,
    sku            text        UNIQUE,

    name_ru        text        NOT NULL,
    name_kk        text        NOT NULL,
    description_ru text        NOT NULL DEFAULT '',
    description_kk text        NOT NULL DEFAULT '',

    -- Money is whole tenge stored as bigint. KZT has no subunit in retail use,
    -- so integers stay exact and avoid float/numeric marshalling entirely.
    price          bigint      NOT NULL CHECK (price >= 0),
    old_price      bigint      CHECK (old_price IS NULL OR old_price > price),

    stock_quantity integer     NOT NULL DEFAULT 0 CHECK (stock_quantity >= 0),
    is_active      boolean     NOT NULL DEFAULT true,
    is_featured    boolean     NOT NULL DEFAULT false,

    -- Characteristics as [{key, label_ru, label_kk, value_ru, value_kk}, ...].
    -- Free-form per product, so a jsonb column beats an EAV table here.
    attributes     jsonb       NOT NULL DEFAULT '[]'::jsonb,

    -- Denormalised from approved reviews by a trigger (see 000006).
    -- A display average needs no decimal exactness, and double maps straight
    -- to Go float64 where numeric would force a pgtype wrapper.
    rating_avg     double precision NOT NULL DEFAULT 0,
    review_count   integer          NOT NULL DEFAULT 0,

    created_at     timestamptz NOT NULL DEFAULT now(),
    updated_at     timestamptz NOT NULL DEFAULT now(),

    -- Kazakh has no Snowball stemmer in Postgres, so 'simple' is the honest
    -- choice for kk; ru gets full stemming. Literal configs keep the
    -- expression immutable, which a generated column requires.
    search_vector  tsvector GENERATED ALWAYS AS (
        setweight(to_tsvector('russian', coalesce(name_ru, '')), 'A') ||
        setweight(to_tsvector('simple',  coalesce(name_kk, '')), 'A') ||
        setweight(to_tsvector('russian', coalesce(description_ru, '')), 'B') ||
        setweight(to_tsvector('simple',  coalesce(description_kk, '')), 'B')
    ) STORED
);

CREATE INDEX products_category_id_idx ON products (category_id);
CREATE INDEX products_search_vector_idx ON products USING gin (search_vector);
CREATE INDEX products_attributes_idx ON products USING gin (attributes);

-- Fuzzy fallback when full-text finds nothing (typos, partial words).
CREATE INDEX products_name_ru_trgm_idx ON products USING gin (name_ru gin_trgm_ops);
CREATE INDEX products_name_kk_trgm_idx ON products USING gin (name_kk gin_trgm_ops);

-- Catalog listings are almost always "active, newest first" plus a filter.
CREATE INDEX products_active_created_idx ON products (is_active, created_at DESC);
CREATE INDEX products_active_price_idx ON products (is_active, price);
CREATE INDEX products_featured_idx ON products (is_featured) WHERE is_featured;

CREATE TRIGGER products_set_updated_at
    BEFORE UPDATE ON products
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE product_images (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    product_id uuid        NOT NULL REFERENCES products (id) ON DELETE CASCADE,
    path       text        NOT NULL,
    alt_ru     text        NOT NULL DEFAULT '',
    alt_kk     text        NOT NULL DEFAULT '',
    sort_order integer     NOT NULL DEFAULT 0,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX product_images_product_id_idx ON product_images (product_id, sort_order);

-- The lowest sort_order is the primary image; no is_primary flag to keep
-- consistent, and no way to end up with two primaries.
