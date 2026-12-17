-- +goose Up
-- What a paired phone receives, and how to reach it (ADR 0077). The phone sets it: the relay it
-- was built with, the grant the relay gave it for this installation, and the public key
-- notifications are sealed to. No foreign key to the phone's token: when the token goes (unpaired,
-- a password reset, SCIM), a sweep tells the relay to drop the grant before the row goes too.
CREATE TABLE device_notifications (
    device_id        uuid PRIMARY KEY,
    user_id          uuid        NOT NULL,
    relay_url        text        NOT NULL,
    grant_enc        bytea       NOT NULL,
    public_key       bytea       NOT NULL CHECK (length(public_key) = 32),
    events           text[]      NOT NULL,
    project_ids      uuid[],
    created_at       timestamptz NOT NULL DEFAULT now(),
    updated_at       timestamptz NOT NULL DEFAULT now(),
    last_status      text        NOT NULL DEFAULT '',
    last_error       text        NOT NULL DEFAULT '',
    last_delivery_at timestamptz
);

-- +goose Down
DROP TABLE device_notifications;
