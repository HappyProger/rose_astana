ALTER TABLE order_items
    DROP COLUMN IF EXISTS bouquet_composition;

DROP INDEX IF EXISTS cart_items_bouquet_idx;

ALTER TABLE cart_items
    DROP CONSTRAINT IF EXISTS cart_items_one_subject,
    DROP COLUMN IF EXISTS bouquet_id;

-- Restoring NOT NULL requires the column to hold no NULLs. Any line that was
-- a bouquet has just lost its subject, so those rows are removed first —
-- there is nothing left for them to refer to.
DELETE FROM cart_items WHERE product_id IS NULL;

ALTER TABLE cart_items
    ALTER COLUMN product_id SET NOT NULL;

DROP TABLE IF EXISTS custom_bouquet_items;
DROP TABLE IF EXISTS custom_bouquets;
DROP TABLE IF EXISTS wrappings;
DROP TABLE IF EXISTS flowers;
