-- +goose Up
-- +goose StatementBegin
ALTER TABLE users ADD COLUMN ui_nav TEXT NOT NULL DEFAULT '';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
SELECT 1;
-- +goose StatementEnd
