-- Cities the shop can deliver to and that the storefront picker offers.
-- Bilingual like the rest of the catalog: two fixed locales as suffixed
-- columns, no translation table, single-row reads.
CREATE TABLE cities (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    slug       text        NOT NULL UNIQUE,
    name_ru    text        NOT NULL,
    name_kk    text        NOT NULL,
    sort_order integer     NOT NULL DEFAULT 0,
    is_active  boolean     NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

-- The picker reads "active, in order"; inactive cities exist only so nothing
-- is ever deleted outright and its slug can be re-enabled later.
CREATE INDEX cities_active_sort_idx ON cities (is_active, sort_order);

CREATE TRIGGER cities_set_updated_at
    BEFORE UPDATE ON cities
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();