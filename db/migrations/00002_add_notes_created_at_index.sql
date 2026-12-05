-- +goose Up
CREATE INDEX idx_notes_created_at ON notes (created_at DESC);

-- +goose Down
DROP INDEX idx_notes_created_at;