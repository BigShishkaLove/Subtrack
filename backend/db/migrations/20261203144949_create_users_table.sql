-- +goose Up
CREATE TABLE users (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    login text NOT NULL UNIQUE,
    name text NOT NULL,
    age smallint CHECK (age BETWEEN 1 AND 130),
    password_hash text NOT NULL,
    token text UNIQUE,
    expires_at timestamptz,
    create_at timestamptz NOT NULL DEFAULT now(),
    update_at timestamptz NOT NULL DEFAULT now(),
    email text NOT NULL DEFAULT '',
    telegram text NOT NULL DEFAULT '',
    whatsapp text NOT NULL DEFAULT '',
    notify_days int NOT NULL DEFAULT 3 CHECK (notify_days BETWEEN 0 AND 30),
    email_on boolean NOT NULL DEFAULT true,
    telegram_on boolean NOT NULL DEFAULT false,
    whatsapp_on boolean NOT NULL DEFAULT false,
    onboarded boolean NOT NULL DEFAULT false
);

-- +goose Down
DROP TABLE IF EXISTS users;