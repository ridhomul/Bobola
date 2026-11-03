-- +goose Up
ALTER TABLE players DROP CONSTRAINT players_profile_photo_path_format;

ALTER TABLE players ADD CONSTRAINT players_profile_photo_path_format
    CHECK (profile_photo_path IS NULL OR profile_photo_path ~ '^[a-f0-9-]{36}(-[a-f0-9]+)?\.jpg$');

-- +goose Down
ALTER TABLE players DROP CONSTRAINT players_profile_photo_path_format;

ALTER TABLE players ADD CONSTRAINT players_profile_photo_path_format
    CHECK (profile_photo_path IS NULL OR profile_photo_path ~ '^[a-f0-9-]{36}\.jpg$');
