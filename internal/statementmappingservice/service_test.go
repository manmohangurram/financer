package statementmappingservice

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mohan9182/financer/internal/db"
	"github.com/mohan9182/financer/internal/errors"
	"github.com/mohan9182/financer/internal/repo/sqlite"
)

func setup(t *testing.T) (*Service, string, func()) {
	t.Helper()
	dbs, err := db.Open(filepath.Join(t.TempDir(), "financer.db"))
	if err != nil {
		t.Fatalf("opening test db: %v", err)
	}
	users := sqlite.NewUserRepo(dbs.Write)
	uid, err := users.Create("svc-mapping@test.com", "hash", "Svc")
	if err != nil {
		t.Fatal(err)
	}
	cleanup := func() {
		dbs.Write.Close()
		dbs.Read.Close()
	}
	return New(sqlite.NewStatementMappingRepo(dbs.Write)), uid, cleanup
}

func TestSaveTrimsNameCompactsSpecAndReportsCreated(t *testing.T) {
	svc, uid, cleanup := setup(t)
	defer cleanup()

	first, created, err := svc.Save(uid, "  HDFC  ", json.RawMessage(`{ "mode" : "2col" }`))
	if err != nil {
		t.Fatal(err)
	}
	if !created {
		t.Fatal("first save must be reported as created")
	}
	if first.Name != "HDFC" {
		t.Fatalf("name = %q, want trimmed %q", first.Name, "HDFC")
	}
	if string(first.Spec) != `{"mode":"2col"}` {
		t.Fatalf("spec = %s, want compact JSON", first.Spec)
	}

	second, created, err := svc.Save(uid, "HDFC", json.RawMessage(`{"mode":"1col"}`))
	if err != nil {
		t.Fatal(err)
	}
	if created {
		t.Fatal("saving an existing name must be reported as replaced")
	}
	if second.ID != first.ID {
		t.Fatalf("id = %q, want %q", second.ID, first.ID)
	}

	list, err := svc.List(uid)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 {
		t.Fatalf("list = %d, want 1", len(list))
	}
	if string(list[0].Spec) != `{"mode":"1col"}` {
		t.Fatalf("listed spec = %s", list[0].Spec)
	}
}

func TestListEmptyIsNotNil(t *testing.T) {
	svc, uid, cleanup := setup(t)
	defer cleanup()

	list, err := svc.List(uid)
	if err != nil {
		t.Fatal(err)
	}
	if list == nil {
		t.Fatal("list must be an empty slice, never nil")
	}
	if len(list) != 0 {
		t.Fatalf("list = %d, want 0", len(list))
	}
}

func TestSaveValidation(t *testing.T) {
	svc, uid, cleanup := setup(t)
	defer cleanup()

	oversized := json.RawMessage(`{"blob":"` + strings.Repeat("x", 9000) + `"}`)
	cases := []struct {
		label   string
		name    string
		spec    json.RawMessage
		wantMsg string
	}{
		{"empty name", "", json.RawMessage(`{"a":1}`), "name is required"},
		{"blank name", "   ", json.RawMessage(`{"a":1}`), "name is required"},
		{"81-char name", strings.Repeat("n", 81), json.RawMessage(`{"a":1}`), "name is too long (max 80 characters)"},
		{"null spec", "x", json.RawMessage(`null`), "spec must be a JSON object"},
		{"array spec", "x", json.RawMessage(`[]`), "spec must be a JSON object"},
		{"string spec", "x", json.RawMessage(`"nope"`), "spec must be a JSON object"},
		{"missing spec", "x", nil, "spec must be a JSON object"},
		{"oversized spec", "x", oversized, "spec is too large (max 8 KB)"},
	}
	for _, tc := range cases {
		t.Run(tc.label, func(t *testing.T) {
			_, created, err := svc.Save(uid, tc.name, tc.spec)
			if created {
				t.Fatal("rejected save must not report created")
			}
			apiErr, ok := err.(*errors.Error)
			if !ok {
				t.Fatalf("err = %v, want *errors.Error", err)
			}
			if apiErr.Status != 400 {
				t.Fatalf("status = %d, want 400", apiErr.Status)
			}
			if apiErr.Message != tc.wantMsg {
				t.Fatalf("message = %q, want %q", apiErr.Message, tc.wantMsg)
			}
		})
	}

	list, err := svc.List(uid)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 0 {
		t.Fatalf("rejected saves stored %d mappings", len(list))
	}
}

func TestDeleteMissingIsNotFound(t *testing.T) {
	svc, uid, cleanup := setup(t)
	defer cleanup()

	err := svc.Delete(uid, "does-not-exist")
	apiErr, ok := err.(*errors.Error)
	if !ok {
		t.Fatalf("err = %v, want *errors.Error", err)
	}
	if apiErr.Status != 404 {
		t.Fatalf("status = %d, want 404", apiErr.Status)
	}
}

func TestEightKBObjectIsAccepted(t *testing.T) {
	svc, uid, cleanup := setup(t)
	defer cleanup()

	// 8180 payload bytes + {"blob":""} overhead = 8191, just under the limit.
	spec := json.RawMessage(`{"blob":"` + strings.Repeat("x", 8180) + `"}`)
	if len(spec) > maxSpecBytes {
		t.Fatalf("test fixture is %d bytes", len(spec))
	}
	if _, _, err := svc.Save(uid, "fit", spec); err != nil {
		t.Fatalf("spec of %d bytes must be accepted: %v", len(spec), err)
	}
}
