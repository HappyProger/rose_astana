-- Reverses 000009_upload_folders.
--
-- Every migration needs a working down file: it is what makes a bad
-- deploy recoverable rather than an incident.
ALTER TABLE uploads DROP CONSTRAINT uploads_folder_check;
ALTER TABLE uploads ADD CONSTRAINT uploads_folder_check
    CHECK (folder IN ('products', 'categories', 'banners', 'avatars'));