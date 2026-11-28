package server

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/mohan9182/financer/internal/auth"
	"github.com/mohan9182/financer/internal/model"
)

// call sends an optional JSON body with an optional bearer token and returns
// the status and response body.
func call(t *testing.T, method, url, token, body string) (int, []byte) {
	t.Helper()
	var reader io.Reader
	if body != "" {
		reader = strings.NewReader(body)
	}
	req, err := http.NewRequest(method, url, reader)
	if err != nil {
		t.Fatal(err)
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	out, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return resp.StatusCode, out
}

func decodeMapping(t *testing.T, body []byte) model.StatementMapping {
	t.Helper()
	var m model.StatementMapping
	if err := json.Unmarshal(body, &m); err != nil {
		t.Fatalf("decoding %s: %v", body, err)
	}
	return m
}

func listMappings(t *testing.T, base, token string) []*model.StatementMapping {
	t.Helper()
	code, body := call(t, http.MethodGet, base+"/api/statement-mappings", token, "")
	if code != http.StatusOK {
		t.Fatalf("list status = %d body = %s", code, body)
	}
	var out model.ListStatementMappings
	if err := json.Unmarshal(body, &out); err != nil {
		t.Fatalf("decoding list %s: %v", body, err)
	}
	if out.Mappings == nil {
		t.Fatalf("mappings = null, want [] (body %s)", body)
	}
	return out.Mappings
}

func specString(t *testing.T, raw json.RawMessage, key string) string {
	t.Helper()
	var obj map[string]any
	if err := json.Unmarshal(raw, &obj); err != nil {
		t.Fatalf("decoding spec %s: %v", raw, err)
	}
	v, _ := obj[key].(string)
	return v
}

func TestStatementMappingsCreateReplaceDelete(t *testing.T) {
	ts := newTestServer(t)
	defer ts.close()
	base := ts.url + "/api/statement-mappings"

	code, body := call(t, http.MethodPost, base, ts.token,
		`{"name":"HDFC savings","spec":{"mode":"2col","columns":{"Date":"Date"}}}`)
	if code != http.StatusCreated {
		t.Fatalf("create status = %d body = %s", code, body)
	}
	created := decodeMapping(t, body)
	if created.ID == "" || created.Name != "HDFC savings" {
		t.Fatalf("created = %+v", created)
	}
	if created.CreatedAt == "" || created.UpdatedAt == "" {
		t.Fatalf("timestamps missing: %+v", created)
	}
	if got := specString(t, created.Spec, "mode"); got != "2col" {
		t.Fatalf("spec.mode = %q", got)
	}

	list := listMappings(t, ts.url, ts.token)
	if len(list) != 1 || list[0].ID != created.ID {
		t.Fatalf("list = %+v", list)
	}

	// Saving the same name replaces: 200, same id, one row, new spec.
	code, body = call(t, http.MethodPost, base, ts.token,
		`{"name":"HDFC savings","spec":{"mode":"1col"}}`)
	if code != http.StatusOK {
		t.Fatalf("replace status = %d body = %s", code, body)
	}
	replaced := decodeMapping(t, body)
	if replaced.ID != created.ID {
		t.Fatalf("replace id = %q, want %q", replaced.ID, created.ID)
	}
	if got := specString(t, replaced.Spec, "mode"); got != "1col" {
		t.Fatalf("replaced spec.mode = %q", got)
	}

	list = listMappings(t, ts.url, ts.token)
	if len(list) != 1 {
		t.Fatalf("list after replace = %d rows, want 1", len(list))
	}
	if list[0].ID != created.ID || specString(t, list[0].Spec, "mode") != "1col" {
		t.Fatalf("listed after replace = %+v", list[0])
	}

	// Delete, then confirm the list is an empty JSON array, not null.
	code, body = call(t, http.MethodDelete, base+"/"+created.ID, ts.token, "")
	if code != http.StatusNoContent {
		t.Fatalf("delete status = %d body = %s", code, body)
	}
	code, body = call(t, http.MethodGet, base, ts.token, "")
	if code != http.StatusOK {
		t.Fatalf("list after delete status = %d", code)
	}
	if !strings.Contains(string(body), `"mappings":[]`) {
		t.Fatalf("list after delete = %s, want an empty array", body)
	}

	code, body = call(t, http.MethodDelete, base+"/"+created.ID, ts.token, "")
	if code != http.StatusNotFound {
		t.Fatalf("second delete status = %d body = %s", code, body)
	}
}

func TestStatementMappingsNewestUpdatedFirst(t *testing.T) {
	ts := newTestServer(t)
	defer ts.close()
	base := ts.url + "/api/statement-mappings"

	for _, name := range []string{"older", "newer"} {
		code, body := call(t, http.MethodPost, base, ts.token,
			`{"name":"`+name+`","spec":{"mode":"2col"}}`)
		if code != http.StatusCreated {
			t.Fatalf("create %s status = %d body = %s", name, code, body)
		}
	}
	// Pin updated_at so creation order and same-second timestamps cannot decide.
	if _, err := ts.dbs.Write.Exec(
		`UPDATE statement_mappings SET updated_at = ? WHERE user_id = ? AND name = ?`,
		"2026-01-01 00:00:00 +0000 UTC", ts.uid, "older",
	); err != nil {
		t.Fatal(err)
	}
	if _, err := ts.dbs.Write.Exec(
		`UPDATE statement_mappings SET updated_at = ? WHERE user_id = ? AND name = ?`,
		"2026-02-01 00:00:00 +0000 UTC", ts.uid, "newer",
	); err != nil {
		t.Fatal(err)
	}

	list := listMappings(t, ts.url, ts.token)
	if len(list) != 2 {
		t.Fatalf("list = %d rows, want 2", len(list))
	}
	if list[0].Name != "newer" || list[1].Name != "older" {
		t.Fatalf("order = [%s, %s], want [newer, older]", list[0].Name, list[1].Name)
	}
}

func TestStatementMappingsIsolatedPerUser(t *testing.T) {
	ts := newTestServer(t)
	defer ts.close()
	base := ts.url + "/api/statement-mappings"

	code, body := call(t, http.MethodPost, base, ts.token, `{"name":"mine","spec":{"who":"me"}}`)
	if code != http.StatusCreated {
		t.Fatalf("create status = %d body = %s", code, body)
	}
	mine := decodeMapping(t, body)

	otherID, err := ts.users.Create("other@test.com", "hash", "Other")
	if err != nil {
		t.Fatal(err)
	}
	otherToken, err := auth.New("secret").AccessToken(otherID, "other@test.com", 0)
	if err != nil {
		t.Fatal(err)
	}

	if got := listMappings(t, ts.url, otherToken); len(got) != 0 {
		t.Fatalf("other user sees %d mappings, want 0", len(got))
	}

	code, body = call(t, http.MethodPost, base, otherToken, `{"name":"mine","spec":{"who":"them"}}`)
	if code != http.StatusCreated {
		t.Fatalf("other create status = %d body = %s", code, body)
	}
	theirs := decodeMapping(t, body)
	if theirs.ID == mine.ID {
		t.Fatal("each user needs their own row for the same name")
	}

	myList := listMappings(t, ts.url, ts.token)
	if len(myList) != 1 || myList[0].ID != mine.ID || specString(t, myList[0].Spec, "who") != "me" {
		t.Fatalf("my list = %+v", myList)
	}
	theirList := listMappings(t, ts.url, otherToken)
	if len(theirList) != 1 || theirList[0].ID != theirs.ID || specString(t, theirList[0].Spec, "who") != "them" {
		t.Fatalf("their list = %+v", theirList)
	}

	// One user cannot delete the other's mapping.
	code, body = call(t, http.MethodDelete, base+"/"+mine.ID, otherToken, "")
	if code != http.StatusNotFound {
		t.Fatalf("cross-user delete status = %d body = %s", code, body)
	}
	if got := listMappings(t, ts.url, ts.token); len(got) != 1 || got[0].ID != mine.ID {
		t.Fatalf("my mappings after cross-user delete = %+v", got)
	}
}

func TestStatementMappingValidation(t *testing.T) {
	ts := newTestServer(t)
	defer ts.close()
	base := ts.url + "/api/statement-mappings"

	cases := []struct {
		label string
		body  string
		want  string
	}{
		{"empty name", `{"name":"   ","spec":{"a":1}}`, "name is required"},
		{"81-character name", `{"name":"` + strings.Repeat("n", 81) + `","spec":{"a":1}}`, "name is too long (max 80 characters)"},
		{"null spec", `{"name":"x","spec":null}`, "spec must be a JSON object"},
		{"array spec", `{"name":"x","spec":[]}`, "spec must be a JSON object"},
		{"oversized spec", `{"name":"x","spec":{"blob":"` + strings.Repeat("x", 9000) + `"}}`, "spec is too large (max 8 KB)"},
	}
	for _, tc := range cases {
		t.Run(tc.label, func(t *testing.T) {
			code, body := call(t, http.MethodPost, base, ts.token, tc.body)
			if code != http.StatusBadRequest {
				t.Fatalf("status = %d body = %s, want 400", code, body)
			}
			if !strings.Contains(string(body), tc.want) {
				t.Fatalf("body = %s, want message %q", body, tc.want)
			}
		})
	}

	if got := listMappings(t, ts.url, ts.token); len(got) != 0 {
		t.Fatalf("rejected saves stored %d mappings", len(got))
	}
}

func TestStatementMappingsDocumentedInOpenAPI(t *testing.T) {
	ts := newTestServer(t)
	defer ts.close()

	resp, err := http.Get(ts.url + "/openapi.json")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var spec map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&spec); err != nil {
		t.Fatal(err)
	}

	paths, ok := spec["paths"].(map[string]any)
	if !ok {
		t.Fatal("spec has no paths")
	}
	collection, ok := paths["/api/statement-mappings"].(map[string]any)
	if !ok {
		t.Fatal("spec is missing /api/statement-mappings")
	}
	for _, method := range []string{"get", "post"} {
		if _, ok := collection[method]; !ok {
			t.Errorf("/api/statement-mappings is missing %s", method)
		}
	}
	item, ok := paths["/api/statement-mappings/{id}"].(map[string]any)
	if !ok {
		t.Fatal("spec is missing /api/statement-mappings/{id}")
	}
	if _, ok := item["delete"]; !ok {
		t.Error("/api/statement-mappings/{id} is missing delete")
	}

	schemas, ok := spec["components"].(map[string]any)["schemas"].(map[string]any)
	if !ok {
		t.Fatal("spec has no schemas")
	}
	if _, ok := schemas["StatementMapping"]; !ok {
		t.Error("spec is missing the StatementMapping schema")
	}
}
