-- +goose Up
CREATE TABLE subscriptions (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id bigint NOT NULL REFERENCES users ON DELETE CASCADE,
    service text REFERENCES catalog (id),
    name text NOT NULL,
    category text NOT NULL,
    amount numeric(14, 2) NOT NULL CHECK (amount > 0),
    months int NOT NULL CHECK (months BETWEEN 1 AND 120),
    first_due date NOT NULL,
    started date NOT NULL DEFAULT current_date
);

CREATE INDEX subscriptions_user ON subscriptions (user_id);

-- +goose Down
DROP INDEX IF EXISTS subscriptions_user;
DROP TABLE IF EXISTS subscriptions;