-- Case-insensitive text, used for email uniqueness.
CREATE EXTENSION IF NOT EXISTS citext;

-- Trigram index support for fuzzy product search (ILIKE / similarity).
CREATE EXTENSION IF NOT EXISTS pg_trgm;

-- Every table with an updated_at column attaches this trigger, so the
-- application never has to remember to bump the timestamp itself.
CREATE OR REPLACE FUNCTION set_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = now();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;
