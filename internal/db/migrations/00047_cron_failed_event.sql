-- A new event, cron.failed (ADR 0055). Webhooks and notification channels keep the list of events
-- they were given, so one set up for everything would never hear of it: those that are told of
-- failed deployments are told of failed cron runs too.

-- +goose Up
UPDATE webhooks SET events = array_append(events, 'cron.failed')
    WHERE 'deployment.failed' = ANY (events) AND NOT 'cron.failed' = ANY (events);
UPDATE notification_channels SET events = array_append(events, 'cron.failed')
    WHERE 'deployment.failed' = ANY (events) AND NOT 'cron.failed' = ANY (events);

-- +goose Down
UPDATE webhooks SET events = array_remove(events, 'cron.failed');
UPDATE notification_channels SET events = array_remove(events, 'cron.failed');
