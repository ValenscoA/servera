-- Automatic image updates (ADR 0053): the newest image the updater already tried for a service, so a
-- deployment of it that failed is not tried again and again in the same window.

-- +goose Up
ALTER TABLE image_updates ADD COLUMN auto_tried text NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE image_updates DROP COLUMN auto_tried;
