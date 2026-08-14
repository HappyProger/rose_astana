CREATE TABLE reviews (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),

    -- NULL means a review of the shop itself rather than of a product;
    -- both kinds are shown on the /reviews page.
    product_id uuid REFERENCES products (id) ON DELETE CASCADE,
    user_id    uuid REFERENCES users (id) ON DELETE SET NULL,

    author_name text     NOT NULL,
    rating      smallint NOT NULL CHECK (rating BETWEEN 1 AND 5),
    body        text     NOT NULL,

    -- Reviews are public input, so nothing is visible until an admin approves.
    is_approved boolean NOT NULL DEFAULT false,

    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX reviews_product_approved_idx
    ON reviews (product_id, created_at DESC) WHERE is_approved;
CREATE INDEX reviews_moderation_idx
    ON reviews (created_at DESC) WHERE NOT is_approved;

CREATE TRIGGER reviews_set_updated_at
    BEFORE UPDATE ON reviews
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- products.rating_avg / review_count are denormalised so the catalog can sort
-- and filter by rating without aggregating reviews on every listing query.
-- Recomputing the one affected product keeps it exact under concurrency,
-- which incremental +1/-1 arithmetic would not.
CREATE OR REPLACE FUNCTION refresh_product_rating(target uuid)
RETURNS void AS $$
BEGIN
    IF target IS NULL THEN
        RETURN;
    END IF;

    UPDATE products p
    SET rating_avg = coalesce(agg.avg_rating, 0),
        review_count = coalesce(agg.total, 0)
    FROM (
        SELECT round(avg(rating)::numeric, 2)::double precision AS avg_rating,
               count(*)                                        AS total
        FROM reviews
        WHERE product_id = target AND is_approved
    ) AS agg
    WHERE p.id = target;
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE FUNCTION reviews_refresh_product_rating()
RETURNS TRIGGER AS $$
BEGIN
    IF TG_OP = 'DELETE' THEN
        PERFORM refresh_product_rating(OLD.product_id);
        RETURN OLD;
    END IF;

    PERFORM refresh_product_rating(NEW.product_id);

    -- A review moved between products: the old one loses a rating too.
    IF TG_OP = 'UPDATE' AND OLD.product_id IS DISTINCT FROM NEW.product_id THEN
        PERFORM refresh_product_rating(OLD.product_id);
    END IF;

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER reviews_rating_sync
    AFTER INSERT OR UPDATE OF rating, is_approved, product_id OR DELETE ON reviews
    FOR EACH ROW EXECUTE FUNCTION reviews_refresh_product_rating();
