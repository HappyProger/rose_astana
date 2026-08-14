CREATE TABLE banners (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),

    title_ru    text NOT NULL,
    title_kk    text NOT NULL,
    subtitle_ru text NOT NULL DEFAULT '',
    subtitle_kk text NOT NULL DEFAULT '',

    image_path        text NOT NULL,
    -- Optional narrow crop; the hero photo rarely survives a phone viewport.
    mobile_image_path text,

    link_url       text,
    button_text_ru text NOT NULL DEFAULT '',
    button_text_kk text NOT NULL DEFAULT '',

    -- Which homepage slot the banner fills.
    placement text NOT NULL DEFAULT 'home_hero'
        CHECK (placement IN ('home_hero', 'home_promo', 'catalog_top')),

    sort_order integer NOT NULL DEFAULT 0,
    is_active  boolean NOT NULL DEFAULT true,

    -- Optional scheduling window for seasonal campaigns (8 March, 1 September).
    starts_at timestamptz,
    ends_at   timestamptz,

    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),

    CONSTRAINT banners_valid_window
        CHECK (starts_at IS NULL OR ends_at IS NULL OR starts_at < ends_at)
);

CREATE INDEX banners_placement_idx ON banners (placement, sort_order) WHERE is_active;

CREATE TRIGGER banners_set_updated_at
    BEFORE UPDATE ON banners
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- Editable site-wide content: contacts, delivery zones and fees, working
-- hours, time slots, social links, SEO defaults. A key/value table keeps the
-- admin panel generic instead of needing a migration per new field.
CREATE TABLE settings (
    key        text PRIMARY KEY,
    value      jsonb       NOT NULL,
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TRIGGER settings_set_updated_at
    BEFORE UPDATE ON settings
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- Only file metadata lives in Postgres; bytes go to the storage backend.
-- The path is provider-relative so swapping local disk for S3 later does not
-- invalidate any row.
CREATE TABLE uploads (
    id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    path          text        NOT NULL UNIQUE,
    original_name text        NOT NULL,
    mime_type     text        NOT NULL,
    size_bytes    bigint      NOT NULL CHECK (size_bytes > 0),
    folder        text        NOT NULL
                              CHECK (folder IN ('products', 'categories', 'banners', 'avatars')),
    uploaded_by   uuid        REFERENCES users (id) ON DELETE SET NULL,
    created_at    timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX uploads_folder_created_idx ON uploads (folder, created_at DESC);
