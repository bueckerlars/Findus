-- +goose Up
-- +goose StatementBegin
ALTER TABLE locations ADD COLUMN icon TEXT;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
SELECT 1;
-- +goose StatementEnd
