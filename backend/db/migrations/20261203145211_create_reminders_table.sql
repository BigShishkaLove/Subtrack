-- +goose Up
CREATE TABLE reminders (
    subscription_id bigint NOT NULL REFERENCES subscriptions ON DELETE CASCADE,
    due date NOT NULL,
    channel text NOT NULL,
    lease_until timestamptz NOT NULL,
    sent_at timestamptz,
    PRIMARY KEY (subscription_id, due, channel)
);

-- +goose Down
DROP TABLE IF EXISTS reminders;