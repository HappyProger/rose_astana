-- Wrapping becomes optional: the constructor now offers "no wrapping", for the
-- customer who wants the stems as they are.
--
-- Only the NOT NULL goes. The foreign key stays exactly as it was, RESTRICT
-- included, so a wrapping that some bouquet still references cannot be deleted
-- out from under it. wrapping_price keeps its CHECK (>= 0) and carries 0 for a
-- bouquet assembled without one.
ALTER TABLE custom_bouquets ALTER COLUMN wrapping_id DROP NOT NULL;
