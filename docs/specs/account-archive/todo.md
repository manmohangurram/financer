# Account archive — todo

## Backend — done

- [x] `000011_account_archive.up.sql` / `.down.sql`
- [x] `AccountRow.ArchivedAt` + scan in both scan helpers
- [x] `List` / `ListPage` scoped by `model.AccountStatus`
- [x] `GetByID` stays unfiltered
- [x] `Archive` / `Restore` on repo interface + SQLite impl
- [x] Service: `Archive`, `Restore`, `Delete` 409 guard
- [x] Handlers: archive, restore, `?status=active|archived` (400 otherwise)
- [x] `AccountResponse.archivedAt`
- [x] OpenAPI: routes, `status` param, field, 409
- [x] Tests: delete-unarchived 409, double archive 409, double restore 409,
      net worth ignores archived, archived readable by id, cross-user 404
- [x] Live smoke (`http` against a real server): 409 → archive 200 → archive 409 →
      `status=bogus` 400 → delete 204; active/archived lists disjoint; restore returns it

## Frontend — done

- [x] API client: `archiveAccount`, `restoreAccount`; list takes `status`
- [x] Sidebar: red for a debt account carrying a balance; neutral at zero
- [x] Sidebar: `Archived · N` row, only when `N > 0`, collapsed variant too
- [x] `ArchivedAccountsView.vue` + `/accounts/archived`
- [x] Archived page: row select, header `Open` / `Restore` / `Delete`, empty state, delete confirm
- [x] Accounts page: `Edit` + `Archive` on the selected account; Manage page and route deleted
- [x] Sidebar `Archived` row always present
- [x] Account detail: archived banner, Add/Import disabled, transactions still listed
- [x] `vue-tsc`, `vite build`, 64 tests passing

## Still to do

- [x] DevTools pass: sidebar red/neutral, archived page round-trip, archived detail
- [x] Screenshots captured at 1440 and 390, light and dark, console errors none
- [x] Real PDF driven through File → Mapping → Preview in the browser (42 rows, totals match)
- [ ] Note the pre-existing `format:check` drift (cleared: all of `src/` now passes)
