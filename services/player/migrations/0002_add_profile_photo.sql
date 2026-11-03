-- +goose Up
ALTER TABLE players ADD COLUMN profile_photo_path text;

ALTER TABLE players ADD CONSTRAINT players_profile_photo_path_format
    CHECK (profile_photo_path IS NULL OR profile_photo_path ~ '^[a-f0-9-]{36}(-[a-f0-9]+)?\.jpg$');

-- +goose Down
ALTER TABLE players DROP COLUMN profile_photo_path;
