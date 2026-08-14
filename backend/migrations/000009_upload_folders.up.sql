-- Extends uploads.folder so the bouquet constructor's images have their own
-- directories instead of sharing the products folder. The constraint is
-- replaced in place; Postgres backs it with a scan on the table, which is
-- small for an uploads audit table.
ALTER TABLE uploads DROP CONSTRAINT uploads_folder_check;
ALTER TABLE uploads ADD CONSTRAINT uploads_folder_check
    CHECK (folder IN ('products', 'categories', 'banners', 'avatars', 'flowers', 'wrappings'));