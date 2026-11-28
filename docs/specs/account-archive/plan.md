# Account archive — plan

Each step is independently verifiable. Backend first, because the UI's rules are the server's
rules; a step is only done when its gate passes.

## 1. Schema

- `db/migrations/000011_account_archive.up.sql` / `.down.sql`.
- `archived_at TEXT NULL` + `idx_accounts_user_archived`.
- Gate: app boots against the existing `.tmp/data/financer.db` and the column is present;
  `down` reverses cleanly.

## 2. Repo

`internal/repo/repo.go` — `AccountRepo` gains:

```go
Archive(userID, id string) (*AccountRow, error)
Restore(userID, id string) (*AccountRow, error)
ListArchived(userID string) ([]*AccountRow, error)
```

`AccountRow` gains `ArchivedAt sql.NullString`-shaped `*string`.

`internal/repo/sqlite/account_category.go`:

- `List`, `ListPage`, `SumBalance`, `SumTotals` gain `AND archived_at IS NULL`.
- `scanAccount`/`scanAccountRow` read the new column; `GetByID` must **not** filter, so an
  archived account can still be opened read-only.
- `ListArchived` orders `archived_at DESC`.
- Gate: `go test ./internal/repo/...`.

## 3. Service

`internal/accountservice/service.go`:

- `Archive(userID, id)` — 409 `account_already_archived` when already set.
- `Restore(userID, id)` — 409 `account_not_archived` when already clear.
- `Delete(userID, id)` — loads the row first; 409 `account_not_archived` when
  `ArchivedAt == nil`, 404 when missing.
- `ListArchived(userID)`.
- Gate: unit tests for the three refusals.

## 4. Handlers + OpenAPI

`internal/server/router.go`:

- `api.POST("/accounts/:id/archive", a.archiveAccount)`
- `api.POST("/accounts/:id/restore", a.restoreAccount)`
- `listAccounts` reads `c.Query("archived") == "1"` and calls `ListArchived`.
- `deleteAccount` keeps returning 204; the 409 comes from the service.

`internal/model/types.go` — `AccountResponse.ArchivedAt *string \`json:"archivedAt,omitempty"\``;
`fromRow` maps it.

`internal/openapi/spec.go` — the two POSTs, the `archived` query param, the `archivedAt` field,
and the 409 response.

Gate: `go build ./...`, `go vet ./...`, `go test ./...`.

## 5. Frontend data layer

- `frontend/src/lib/api/client.ts` — `archiveAccount`, `restoreAccount`, `listArchivedAccounts`.
- Accounts store: keep `archived` alongside `list`, plus `archivedCount` for the sidebar row.
- Gate: `vue-tsc`.

## 6. Sidebar

`frontend/src/components/AppSidebar.vue`:

- Red rule: replace `isNegative(balance)` with `isDebt(type) && balance < 0`.
- `Archived · N` row under the account list, only when `N > 0`, routed to
  `/accounts/archived`, hidden when the sidebar is collapsed (icon only).
- The account list needs `type` in its fetch payload — it currently narrows to
  `{id, nickname, bankName, balance}`, so widen it.
- Gate: screenshot at 1440 and 375, both themes, with a red card, a red loan and a positive
  card.

## 7. Archived page

- `frontend/src/views/ArchivedAccountsView.vue`, route `accounts/archived` in
  `frontend/src/router/index.ts`.
- Rows: name, type, ending numbers, balance, archived date, `Open` / `Restore` / `Delete`.
- Empty state: "Nothing archived yet" + how to archive.
- Delete confirm names the account and warns the transactions go with it.
- Gate: after restoring, the account is back in the sidebar and in net worth.

## 8. Accounts page actions

`frontend/src/views/AccountsView.vue`:

- `Manage` button and the whole `AccountsManageView` page are **removed** (route deleted too).
- Header actions: `Edit`, `Archive`, `Import`, `Add`. Edit and Archive act on the selected
  account and are disabled while the book-wide view is selected.
- Archiving clears the selection, because the account leaves every total.
- `DashboardView`'s empty-state link points at `/accounts` instead of the deleted page.

## 9. Read-only detail

- The account detail surface shows the archived banner when `archivedAt` is set.
- New transaction, transfer-in, statement import and balance edit are disabled with a reason;
  the ledger still lists everything.
- Gate: DevTools check that an archived account shows its rows and no enabled write control.

## 10. Release

- `CHANGELOG.md` entry + version bump, in the same PR as the feature.

## Order of work in the PR

1–4 (backend), 5–9 (frontend), then the import work's gates, then 10.

## Risks

- **Every aggregation must gain the filter.** Missing one leaves an archived balance in a total
  and is invisible in the UI. The four queries above are the complete set today; the repo test
  for `SumBalance` is what keeps it honest.
- **`GetByID` must stay unfiltered.** Archiving the account you are looking at would otherwise
  404 the page you are on.
- **Widening the sidebar's account type** touches the props of the list rows; keep the change to
  the type annotation only.
