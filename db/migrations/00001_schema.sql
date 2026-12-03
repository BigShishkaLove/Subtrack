-- +goose Up
CREATE TABLE users (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 login text NOT NULL UNIQUE,
 name text NOT NULL, age smallint CHECK (age BETWEEN 1 AND 130),
 password_hash text NOT NULL, token text UNIQUE, expires_at timestamptz,
 create_at timestamptz NOT NULL DEFAULT now(), update_at timestamptz NOT NULL DEFAULT now(),
 email text NOT NULL DEFAULT '', telegram text NOT NULL DEFAULT '', whatsapp text NOT NULL DEFAULT '',
 notify_days int NOT NULL DEFAULT 3 CHECK (notify_days BETWEEN 0 AND 30),
 email_on boolean NOT NULL DEFAULT true, telegram_on boolean NOT NULL DEFAULT false, whatsapp_on boolean NOT NULL DEFAULT false,
 onboarded boolean NOT NULL DEFAULT false
);
CREATE TABLE catalog (id text PRIMARY KEY, name text NOT NULL, payload jsonb NOT NULL);
CREATE INDEX catalog_names ON catalog(lower(name));
CREATE TABLE subscriptions (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY, user_id bigint NOT NULL REFERENCES users ON DELETE CASCADE,
 service text REFERENCES catalog(id), name text NOT NULL, category text NOT NULL, amount numeric(14,2) NOT NULL CHECK(amount>0),
 months int NOT NULL CHECK(months BETWEEN 1 AND 120), first_due date NOT NULL, started date NOT NULL DEFAULT current_date
);
CREATE INDEX subscriptions_user ON subscriptions(user_id);
CREATE TABLE reminders (
 subscription_id bigint NOT NULL REFERENCES subscriptions ON DELETE CASCADE, due date NOT NULL, channel text NOT NULL,
 lease_until timestamptz NOT NULL, sent_at timestamptz,
 PRIMARY KEY (subscription_id,due,channel)
);
-- +goose Down
DROP TABLE reminders, subscriptions, catalog, users;
