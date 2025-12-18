-- +goose Up
-- SQL in section 'Up' is executed when this migration is applied
CREATE TABLE logs
(
    id         SERIAL PRIMARY KEY,
    message    TEXT      NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

-- +goose Down
-- SQL in section 'Down' is executed when this migration is rolled back
DROP TABLE IF EXISTS logs;