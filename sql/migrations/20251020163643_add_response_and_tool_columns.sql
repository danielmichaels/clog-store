-- +goose Up
-- +goose StatementBegin
ALTER TABLE events ADD COLUMN response_text TEXT;
ALTER TABLE events ADD COLUMN tool_name TEXT;
CREATE INDEX idx_tool_name ON events(tool_name);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_tool_name;
ALTER TABLE events DROP COLUMN tool_name;
ALTER TABLE events DROP COLUMN response_text;
-- +goose StatementEnd
