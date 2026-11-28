package db

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMigrationsApply(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "financer.db")
	dbs, err := Open(path)
	if err != nil {
		t.Fatalf("opening db: %v", err)
	}
	defer dbs.Write.Close()
	defer dbs.Read.Close()

	var cnt int
	if err := dbs.Write.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&cnt); err != nil {
		t.Fatalf("users table missing: %v", err)
	}

	var versions []string
	rows, err := dbs.Write.Query(`SELECT version FROM _financer_applied_migrations ORDER BY version`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var v string
		if err := rows.Scan(&v); err != nil {
			t.Fatal(err)
		}
		versions = append(versions, v)
	}
	if len(versions) == 0 || !strings.HasPrefix(versions[0], "000001_initial_schema") {
		t.Fatalf("applied migrations = %v, want the baseline first", versions)
	}
	if versions[len(versions)-1] != "000011_account_archive.up.sql" {
		t.Fatalf("last migration = %q", versions[len(versions)-1])
	}

	// The baseline must carry the final columns; a compile/plan check is enough.
	for _, q := range []string{
		`SELECT avatar_url, token_version FROM users`,
		`SELECT total_credit, total_debit, ending_numbers, archived_at FROM accounts`,
		`SELECT clean_name, external_id FROM transactions`,
		`SELECT scope FROM user_keys`,
	} {
		r, err := dbs.Write.Query(q)
		if err != nil {
			t.Errorf("%s: %v", q, err)
			continue
		}
		r.Close()
	}

	// Email ingest is gone: its tables must not survive the migration run.
	for _, table := range []string{"mail_messages", "mail_rules", "mail_accounts", "mail_templates", "user_llm_settings"} {
		var exists bool
		if err := dbs.Write.QueryRow(
			`SELECT EXISTS(SELECT 1 FROM sqlite_master WHERE type = 'table' AND name = ?)`, table,
		).Scan(&exists); err != nil {
			t.Fatal(err)
		}
		if exists {
			t.Errorf("table %s still exists", table)
		}
	}

	for _, idx := range []string{
		"idx_transactions_user_occurred",
		"idx_transactions_user_account_occurred",
		"idx_transactions_external_id",
		"idx_transaction_categories_category",
		"idx_rules_user_priority",
		"idx_user_keys_key_hash",
		"idx_transfer_links_debit",
		"idx_rule_conditions_rule",
		"idx_rule_actions_rule",
		"idx_statement_mappings_user_name",
		"idx_statement_mappings_user_updated",
	} {
		var exists bool
		if err := dbs.Write.QueryRow(
			`SELECT EXISTS(SELECT 1 FROM sqlite_master WHERE type = 'index' AND name = ?)`, idx,
		).Scan(&exists); err != nil {
			t.Fatal(err)
		}
		if !exists {
			t.Errorf("missing index %s", idx)
		}
	}
}

func TestWALModeActive(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "financer.db")
	dbs, err := Open(path)
	if err != nil {
		t.Fatalf("opening db: %v", err)
	}
	defer dbs.Write.Close()
	defer dbs.Read.Close()

	var mode string
	if err := dbs.Write.QueryRow(`PRAGMA journal_mode`).Scan(&mode); err != nil {
		t.Fatalf("reading journal mode: %v", err)
	}
	if !strings.EqualFold(mode, "wal") {
		t.Fatalf("journal mode = %q, want wal", mode)
	}
}

func TestOpenCreatesDataDir(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "nested", "data")
	path := filepath.Join(dir, "financer.db")
	dbs, err := Open(path)
	if err != nil {
		t.Fatalf("opening db in new dir: %v", err)
	}
	defer dbs.Write.Close()
	defer dbs.Read.Close()
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("db file not created: %v", err)
	}
}
