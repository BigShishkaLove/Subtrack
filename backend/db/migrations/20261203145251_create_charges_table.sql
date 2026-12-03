-- +goose Up
CREATE TABLE charges (
    user_id bigint NOT NULL REFERENCES users ON DELETE CASCADE,
    subscription_id bigint NOT NULL,
    due date NOT NULL,
    name text NOT NULL,
    category text NOT NULL,
    amount numeric(14, 2) NOT NULL,
    PRIMARY KEY (user_id, subscription_id, due)
);

-- +goose StatementBegin
CREATE FUNCTION record_charges(s subscriptions) RETURNS void LANGUAGE sql AS $$
    INSERT INTO charges(user_id, subscription_id, due, name, category, amount)
    SELECT s.user_id, s.id, payment::date, s.name, s.category, s.amount
    FROM generate_series(
        0,
        greatest(
            0,
            ((extract(year from current_date)::int - extract(year from s.first_due)::int) * 12
             + extract(month from current_date)::int - extract(month from s.first_due)::int) / s.months
        )
    ) n,
    LATERAL (SELECT s.first_due + make_interval(months => n * s.months) AS payment) dates
    WHERE payment::date BETWEEN s.started AND current_date
    ON CONFLICT DO NOTHING
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION preserve_charges() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    PERFORM record_charges(OLD);
    IF TG_OP = 'DELETE' THEN
        RETURN OLD;
    END IF;
    RETURN NEW;
END
$$;
-- +goose StatementEnd

CREATE TRIGGER preserve_billed
    BEFORE UPDATE OR DELETE ON subscriptions
    FOR EACH ROW
    EXECUTE FUNCTION preserve_charges();

-- +goose Down
DROP TRIGGER IF EXISTS preserve_billed ON subscriptions;
DROP FUNCTION IF EXISTS preserve_charges();
DROP FUNCTION IF EXISTS record_charges(subscriptions);
DROP TABLE IF EXISTS charges;