-- +goose Up
-- +goose StatementBegin
ALTER TABLE subscriptions DROP COLUMN IF EXISTS created_at;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE subscriptions ADD COLUMN created_at TIMESTAMP DEFAULT NOW();
-- +goose StatementEnd