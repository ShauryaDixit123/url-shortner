-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS url_map (
  code          VARCHAR(10) PRIMARY KEY,
  original_url  TEXT NOT NULL UNIQUE,
  created_at    TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
  click_count  INTEGER DEFAULT 0,
  last_accessed_at TIMESTAMP WITH TIME ZONE 
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS url_map;
-- +goose StatementEnd
