-- +goose Up
CREATE TABLE users (
    id            UUID PRIMARY KEY,
    email         TEXT NOT NULL,
    password_hash TEXT NOT NULL,
    timezone      TEXT NOT NULL DEFAULT 'America/Santiago',
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at    TIMESTAMPTZ
);
CREATE UNIQUE INDEX users_email_key ON users (email)
    WHERE deleted_at IS NULL;

CREATE TABLE categories (
    id         UUID PRIMARY KEY,
    user_id    UUID NOT NULL REFERENCES users (id),
    name       TEXT NOT NULL,
    icon       TEXT NOT NULL DEFAULT '',
    color      TEXT NOT NULL DEFAULT '',
    type       TEXT NOT NULL CHECK (type IN ('expense', 'income')),
    is_default BOOLEAN NOT NULL DEFAULT false,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ
);
CREATE UNIQUE INDEX categories_name_key
    ON categories (user_id, type, lower(name))
    WHERE deleted_at IS NULL;

CREATE TABLE transactions (
    id          UUID PRIMARY KEY,
    user_id     UUID NOT NULL REFERENCES users (id),
    type        TEXT NOT NULL CHECK (type IN ('expense', 'income')),
    kind        TEXT CHECK (kind IN ('variable', 'fixed', 'planned')),
    amount      BIGINT NOT NULL CHECK (amount > 0),
    currency    TEXT NOT NULL DEFAULT 'CLP',
    category_id UUID REFERENCES categories (id),
    occurred_at TIMESTAMPTZ NOT NULL,
    note        TEXT NOT NULL DEFAULT '',
    source      TEXT NOT NULL CHECK (source IN ('manual', 'recurring')),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at  TIMESTAMPTZ,
    -- Only expenses have a kind.
    CHECK ((type = 'expense') = (kind IS NOT NULL))
);
CREATE INDEX transactions_user_date_idx
    ON transactions (user_id, occurred_at DESC)
    WHERE deleted_at IS NULL;

CREATE TABLE pay_cycles (
    id              UUID PRIMARY KEY,
    user_id         UUID NOT NULL REFERENCES users (id),
    starts_on       DATE NOT NULL,
    ends_on         DATE NOT NULL,
    expected_income BIGINT NOT NULL CHECK (expected_income >= 0),
    currency        TEXT NOT NULL DEFAULT 'CLP',
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (ends_on >= starts_on),
    UNIQUE (user_id, starts_on)
);

-- +goose Down
DROP TABLE pay_cycles;
DROP TABLE transactions;
DROP TABLE categories;
DROP TABLE users;
