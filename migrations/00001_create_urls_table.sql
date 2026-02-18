-- +goose Up
CREATE TABLE IF NOT EXISTS urls (
  id UUID PRIMARY KEY,
  code TEXT UNIQUE NOT NULL,
  original_url TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  expires_at TIMESTAMPTZ NULL,
  click_count BIGINT NOT NULL DEFAULT 0,
  last_accessed_at TIMESTAMPTZ NULL
);

CREATE INDEX IF NOT EXISTS idx_urls_expires_at ON urls (expires_at);

-- +goose Down
DROP TABLE IF EXISTS urls;
