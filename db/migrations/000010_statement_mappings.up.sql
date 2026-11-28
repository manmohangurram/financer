-- Saved statement-column mappings: a name the reader picks plus the opaque,
-- frontend-owned spec. Unique per user so saving a name again replaces it.
CREATE TABLE IF NOT EXISTS statement_mappings (
  id TEXT PRIMARY KEY,
  user_id TEXT NOT NULL,
  name TEXT NOT NULL,
  spec TEXT NOT NULL,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_statement_mappings_user_name ON statement_mappings(user_id, name);
CREATE INDEX IF NOT EXISTS idx_statement_mappings_user_updated ON statement_mappings(user_id, updated_at DESC);
