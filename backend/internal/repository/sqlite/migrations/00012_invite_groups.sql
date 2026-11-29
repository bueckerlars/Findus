-- +goose Up
-- +goose StatementBegin
ALTER TABLE invites ADD COLUMN group_ids TEXT NOT NULL DEFAULT '';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
SELECT 1;
-- +goose StatementEnd
