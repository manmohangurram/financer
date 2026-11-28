package sqlite

import (
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/mohan9182/financer/internal/db"
)

// newMappingRepo opens a fresh database and returns the mapping repo, its
// writer handle, the user repo (for the isolation tests) and one seeded user.
func newMappingRepo(t *testing.T) (*StatementMappingRepo, *sql.DB, *UserRepo, string, func()) {
	t.Helper()
	dbs, err := db.Open(filepath.Join(t.TempDir(), "financer.db"))
	if err != nil {
		t.Fatalf("opening test db: %v", err)
	}
	users := NewUserRepo(dbs.Write)
	uid, err := users.Create("mapping@test.com", "hash", "Mapping")
	if err != nil {
		t.Fatal(err)
	}
	cleanup := func() {
		dbs.Write.Close()
		dbs.Read.Close()
	}
	return NewStatementMappingRepo(dbs.Write), dbs.Write, users, uid, cleanup
}

func TestStatementMappingUpsertKeepsID(t *testing.T) {
	r, _, _, uid, cleanup := newMappingRepo(t)
	defer cleanup()

	first, err := r.Upsert(uid, "HDFC", `{"mode":"2col"}`)
	if err != nil {
		t.Fatal(err)
	}
	if first.ID == "" || first.CreatedAt == "" || first.UpdatedAt == "" {
		t.Fatalf("first = %+v", first)
	}

	second, err := r.Upsert(uid, "HDFC", `{"mode":"1col"}`)
	if err != nil {
		t.Fatal(err)
	}
	if second.ID != first.ID {
		t.Fatalf("id = %q, want %q (replace keeps the id)", second.ID, first.ID)
	}
	if second.CreatedAt != first.CreatedAt {
		t.Fatalf("createdAt = %q, want %q", second.CreatedAt, first.CreatedAt)
	}
	if second.Spec != `{"mode":"1col"}` {
		t.Fatalf("spec = %q", second.Spec)
	}

	rows, err := r.List(uid)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 {
		t.Fatalf("rows = %d, want 1", len(rows))
	}
	if rows[0].ID != first.ID || rows[0].Spec != `{"mode":"1col"}` {
		t.Fatalf("listed = %+v", rows[0])
	}

	if missing, err := r.GetByName(uid, "absent"); err != nil || missing != nil {
		t.Fatalf("GetByName(absent) = %+v, %v", missing, err)
	}
}

func TestStatementMappingListNewestUpdatedFirst(t *testing.T) {
	r, dbh, _, uid, cleanup := newMappingRepo(t)
	defer cleanup()

	if _, err := r.Upsert(uid, "A", `{}`); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Upsert(uid, "B", `{}`); err != nil {
		t.Fatal(err)
	}
	// Pin the timestamps so creation order cannot decide the result.
	setUpdatedAt(t, dbh, uid, "A", "2026-01-02 00:00:00 +0000 UTC")
	setUpdatedAt(t, dbh, uid, "B", "2026-01-01 00:00:00 +0000 UTC")

	rows, err := r.List(uid)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 {
		t.Fatalf("rows = %d, want 2", len(rows))
	}
	if rows[0].Name != "A" || rows[1].Name != "B" {
		t.Fatalf("order = [%s, %s], want [A, B]", rows[0].Name, rows[1].Name)
	}
}

func TestStatementMappingUsersAreIsolated(t *testing.T) {
	r, _, users, uid, cleanup := newMappingRepo(t)
	defer cleanup()

	other, err := users.Create("other-mapping@test.com", "hash", "Other")
	if err != nil {
		t.Fatal(err)
	}

	mine, err := r.Upsert(uid, "same", `{"who":"mine"}`)
	if err != nil {
		t.Fatal(err)
	}
	theirs, err := r.Upsert(other, "same", `{"who":"theirs"}`)
	if err != nil {
		t.Fatal(err)
	}
	if mine.ID == theirs.ID {
		t.Fatal("the same name for two users must be two rows")
	}

	myRows, err := r.List(uid)
	if err != nil {
		t.Fatal(err)
	}
	if len(myRows) != 1 || myRows[0].ID != mine.ID {
		t.Fatalf("my rows = %+v", myRows)
	}
	theirRows, err := r.List(other)
	if err != nil {
		t.Fatal(err)
	}
	if len(theirRows) != 1 || theirRows[0].ID != theirs.ID {
		t.Fatalf("other rows = %+v", theirRows)
	}

	// Delete is scoped: another user's id deletes nothing.
	ok, err := r.Delete(other, mine.ID)
	if err != nil {
		t.Fatal(err)
	}
	if ok {
		t.Fatal("deleted another user's mapping")
	}
	ok, err = r.Delete(uid, mine.ID)
	if err != nil || !ok {
		t.Fatalf("delete own = %v, %v", ok, err)
	}
	ok, err = r.Delete(uid, mine.ID)
	if err != nil {
		t.Fatal(err)
	}
	if ok {
		t.Fatal("second delete must report nothing matched")
	}
}

func setUpdatedAt(t *testing.T, dbh *sql.DB, uid, name, ts string) {
	t.Helper()
	if _, err := dbh.Exec(
		`UPDATE statement_mappings SET updated_at = ? WHERE user_id = ? AND name = ?`, ts, uid, name,
	); err != nil {
		t.Fatal(err)
	}
}
