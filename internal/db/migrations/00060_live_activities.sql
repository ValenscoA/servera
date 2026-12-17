-- +goose Up
-- Live Activities on paired phones (ADR 0077): a deploy the phone started follows on its Lock
-- Screen. The phone names the deployment and the activity's own push token; the installation
-- sends each new phase through the relay, then ends the activity and forgets the row.
CREATE TABLE live_activities (
    deployment_id uuid        NOT NULL,
    device_id     uuid        NOT NULL,
    token         text        NOT NULL,
    phase         text        NOT NULL DEFAULT '',
    created_at    timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (deployment_id, device_id)
);

-- +goose Down
DROP TABLE live_activities;
