-- Restores the NOT NULL. Bouquets assembled without wrapping have nothing to
-- point at, and the column cannot be made mandatory while they exist: they are
-- deleted along with their cart lines and stem rows, which is the only way
-- back to a schema where every bouquet has a wrapping.
DELETE FROM cart_items
WHERE bouquet_id IN (SELECT id FROM custom_bouquets WHERE wrapping_id IS NULL);

DELETE FROM custom_bouquet_items
WHERE bouquet_id IN (SELECT id FROM custom_bouquets WHERE wrapping_id IS NULL);

DELETE FROM custom_bouquets WHERE wrapping_id IS NULL;

ALTER TABLE custom_bouquets ALTER COLUMN wrapping_id SET NOT NULL;
