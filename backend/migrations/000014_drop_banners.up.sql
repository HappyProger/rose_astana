-- Drops the banner carousel.
--
-- The table carried placements, sort order and a scheduling window for a
-- rotation the shop never ran: the homepage only ever rendered the first
-- home_hero row. What is left of it — one headline, one subtitle, one photo —
-- moves to the settings table under the "home_hero" key, where the owner edits
-- it in the panel like the contacts block.
DROP TABLE IF EXISTS banners;

-- Hero photos get their own folder. 'banners' stays in the list because the
-- uploads table is an audit log: rows recorded under the old folder must
-- remain valid after the feature that created them is gone.
ALTER TABLE uploads DROP CONSTRAINT uploads_folder_check;
ALTER TABLE uploads ADD CONSTRAINT uploads_folder_check
    CHECK (folder IN ('products', 'categories', 'banners', 'avatars', 'flowers', 'wrappings', 'hero'));
