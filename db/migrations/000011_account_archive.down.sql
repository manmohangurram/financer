DROP INDEX IF EXISTS idx_accounts_user_archived;

ALTER TABLE accounts DROP COLUMN archived_at;
