-- +goose Up
CREATE TABLE catalog (
    id text PRIMARY KEY,
    name text NOT NULL,
    payload jsonb NOT NULL
);

CREATE INDEX catalog_names ON catalog (lower(name));

-- +goose Down
DROP INDEX IF EXISTS catalog_names;
DROP TABLE IF EXISTS catalog;