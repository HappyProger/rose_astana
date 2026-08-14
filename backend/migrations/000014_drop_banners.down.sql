-- Restores the banners table exactly as 000007 created it. The rows are gone
-- for good: dropping a table is not a reversible operation, and the hero copy
-- that replaced them lives in settings under the "home_hero" key.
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

-- Hero uploads have to be re-labelled before the narrower constraint can come
-- back, or the ALTER fails on its own validation scan.
UPDATE uploads SET folder = 'banners' WHERE folder = 'hero';

ALTER TABLE uploads DROP CONSTRAINT uploads_folder_check;
ALTER TABLE uploads ADD CONSTRAINT uploads_folder_check
    CHECK (folder IN ('products', 'categories', 'banners', 'avatars', 'flowers', 'wrappings'));
