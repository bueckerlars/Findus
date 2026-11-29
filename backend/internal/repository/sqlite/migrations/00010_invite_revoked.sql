-- +goose Up
-- +goose StatementBegin
ALTER TABLE invites ADD COLUMN revoked_at TEXT;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
SELECT 1;
-- +goose StatementEnd
