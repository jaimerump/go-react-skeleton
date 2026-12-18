-- +goose Up
-- +goose StatementBegin
-- An intentionally minimal, illustrative table (see ADR 0002). It models no
-- real domain; it exists to demonstrate the migration + seeding pattern. Real
-- features replace/extend this with their own migrations.
CREATE TABLE example (
    id    TEXT PRIMARY KEY,
    label TEXT NOT NULL
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE example;
-- +goose StatementEnd
