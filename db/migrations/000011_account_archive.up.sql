ALTER TABLE accounts ADD COLUMN archived_at TEXT;

CREATE INDEX idx_accounts_user_archived ON accounts(user_id, archived_at);
