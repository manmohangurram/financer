package accountservice

import (
	"path/filepath"
	"testing"

	"github.com/mohan9182/financer/internal/db"
	"github.com/mohan9182/financer/internal/errors"
	"github.com/mohan9182/financer/internal/model"
	"github.com/mohan9182/financer/internal/repo/sqlite"
)

func statusOf(t *testing.T, err error, want int) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected a %d error, got nil", want)
	}
	apiErr, ok := err.(*errors.Error)
	if !ok {
		t.Fatalf("expected *errors.Error, got %T (%v)", err, err)
	}
	if apiErr.Status != want {
		t.Fatalf("status = %d, want %d (%v)", apiErr.Status, want, err)
	}
}

// An account is only deletable once it is archived, and archiving removes it
// from every total while keeping it readable.
func TestArchiveLifecycle(t *testing.T) {
	dbs, err := db.Open(filepath.Join(t.TempDir(), "financer.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer dbs.Write.Close()
	defer dbs.Read.Close()
	uid, err := sqlite.NewUserRepo(dbs.Write).Create("archive@test.com", "hash", "Archive")
	if err != nil {
		t.Fatal(err)
	}
	repo := sqlite.NewAccountRepo(dbs.Write)
	svc := New(repo)

	savings, err := svc.Create(uid, "Bank", "Savings", "SAVINGS", "1234")
	if err != nil {
		t.Fatal(err)
	}
	card, err := svc.Create(uid, "IDFC", "Card", "CREDIT_CARD", "5678")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := dbs.Write.Exec("UPDATE accounts SET balance = 1000 WHERE id = ?", savings.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := dbs.Write.Exec("UPDATE accounts SET balance = -500 WHERE id = ?", card.ID); err != nil {
		t.Fatal(err)
	}

	if total, err := svc.SumBalance(uid); err != nil || total != 500 {
		t.Fatalf("net worth = %v, %v; want 500", total, err)
	}

	// Deleting before archiving is refused by the server.
	statusOf(t, svc.Delete(uid, savings.ID), 409)
	// ...and the account is still there.
	if list, _ := svc.List(uid, model.AccountStatusActive); len(list) != 2 {
		t.Fatalf("accounts after refused delete = %d, want 2", len(list))
	}

	archived, err := svc.Archive(uid, savings.ID)
	if err != nil {
		t.Fatal(err)
	}
	if archived.ArchivedAt == nil {
		t.Fatal("archivedAt not set on the archived account")
	}
	statusOf(t, func() error { _, err := svc.Archive(uid, savings.ID); return err }(), 409)

	list, err := svc.List(uid, model.AccountStatusActive)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0].ID != card.ID {
		t.Fatalf("active list = %d accounts, want only the card", len(list))
	}
	if total, err := svc.SumBalance(uid); err != nil || total != -500 {
		t.Fatalf("net worth after archive = %v, %v; want -500", total, err)
	}

	gone, err := svc.List(uid, model.AccountStatusArchived)
	if err != nil {
		t.Fatal(err)
	}
	if len(gone) != 1 || gone[0].ID != savings.ID {
		t.Fatalf("archived list = %d, want the savings account", len(gone))
	}

	// An archived account is still openable by id: the detail view reads it.
	row, err := repo.GetByID(uid, savings.ID)
	if err != nil || row == nil {
		t.Fatalf("archived account not readable by id: %v", err)
	}
	if row.ArchivedAt == nil {
		t.Fatal("archived_at not persisted")
	}

	if _, err := svc.Restore(uid, savings.ID); err != nil {
		t.Fatal(err)
	}
	statusOf(t, func() error { _, err := svc.Restore(uid, savings.ID); return err }(), 409)
	if total, err := svc.SumBalance(uid); err != nil || total != 500 {
		t.Fatalf("net worth after restore = %v, %v; want 500", total, err)
	}

	// Archived then deleted is the only path to deletion.
	if _, err := svc.Archive(uid, savings.ID); err != nil {
		t.Fatal(err)
	}
	if err := svc.Delete(uid, savings.ID); err != nil {
		t.Fatalf("delete after archive: %v", err)
	}
	if row, err := repo.GetByID(uid, savings.ID); err != nil || row != nil {
		t.Fatalf("account still present after delete: %v, %v", row, err)
	}
}

// The account page reads one account, archived or not.
func TestGetAccount(t *testing.T) {
	dbs, err := db.Open(filepath.Join(t.TempDir(), "financer.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer dbs.Write.Close()
	defer dbs.Read.Close()
	uid, err := sqlite.NewUserRepo(dbs.Write).Create("get@test.com", "hash", "Get")
	if err != nil {
		t.Fatal(err)
	}
	svc := New(sqlite.NewAccountRepo(dbs.Write))
	acc, err := svc.Create(uid, "Bank", "Mine", "SAVINGS", "1234")
	if err != nil {
		t.Fatal(err)
	}

	got, err := svc.Get(uid, acc.ID)
	if err != nil || got.ID != acc.ID {
		t.Fatalf("get active = %v, %v", got, err)
	}
	if _, err := svc.Archive(uid, acc.ID); err != nil {
		t.Fatal(err)
	}
	archived, err := svc.Get(uid, acc.ID)
	if err != nil {
		t.Fatal(err)
	}
	if archived.ArchivedAt == nil {
		t.Fatal("archived account lost its archivedAt on read")
	}

	// The account page's band reads these, so they have to survive the round trip.
	if _, err := dbs.Write.Exec("UPDATE accounts SET total_credit = 1200.5, total_debit = 700.25 WHERE id = ?", acc.ID); err != nil {
		t.Fatal(err)
	}
	totalled, err := svc.Get(uid, acc.ID)
	if err != nil {
		t.Fatal(err)
	}
	if totalled.TotalCredit != 1200.5 || totalled.TotalDebit != 700.25 {
		t.Fatalf("totals = %v/%v, want 1200.5/700.25", totalled.TotalCredit, totalled.TotalDebit)
	}

	statusOf(t, func() error { _, err := svc.Get(uid, "nope"); return err }(), 404)
}

// Archiving someone else's account must not touch it.
func TestArchiveIsUserScoped(t *testing.T) {
	dbs, err := db.Open(filepath.Join(t.TempDir(), "financer.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer dbs.Write.Close()
	defer dbs.Read.Close()
	users := sqlite.NewUserRepo(dbs.Write)
	owner, err := users.Create("owner@test.com", "hash", "Owner")
	if err != nil {
		t.Fatal(err)
	}
	other, err := users.Create("other@test.com", "hash", "Other")
	if err != nil {
		t.Fatal(err)
	}
	svc := New(sqlite.NewAccountRepo(dbs.Write))
	acc, err := svc.Create(owner, "Bank", "Mine", "SAVINGS", "1234")
	if err != nil {
		t.Fatal(err)
	}
	statusOf(t, func() error { _, err := svc.Archive(other, acc.ID); return err }(), 404)
	if list, _ := svc.List(owner, model.AccountStatusActive); len(list) != 1 {
		t.Fatalf("owner accounts = %d, want 1", len(list))
	}
}
