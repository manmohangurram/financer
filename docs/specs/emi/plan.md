# EMI plans — implementation plan

Spec: [SPEC.md](SPEC.md). Layout A, auto-capture at import, closed plans stay, loans deferred.

## Stages

Each stage ends green and is its own commit on `feat/emi-plans`.

### 1 · Parser

- `frontend/src/lib/utils/statementPdf.ts`: add `ParsedEmiPlan`, `parseEmiTable(lines)`, and `emiPlans` on
  `StatementParse` (populated by `parseStatement`, so `parseDocument` inherits it).
- x-based column assembly: header band joined across one or two lines, description line above the numbers, values
  placed by x.
- Fixtures shaped from the real IDFC extraction (header wrap + description line included), plus one table with no
  remaining-balance column and one malformed row.

Tests (`statementPdf.test.ts`): ten figures exact, wrapped header, description-below, missing remaining column,
skipped bad row counted, table-absent → `[]`, two plans in one table.

### 2 · Data

- `db/migrations/000012_emi_plans.{up,down}.sql` exactly as specified.
- `internal/model/emi_plan.go`: `EmiPlan`, `ReqEmiPlan`, `EmiPlanResponse`, `EmiTotals`, status constants.
- `internal/repo/emi_plan.go` + `internal/repo/sqlite/emi_plan.go`: create, update-name, list (status/account),
  get, close, reopen, delete, and `UpsertMany` for import.

### 3 · Service

- `internal/emiservice/service.go`: status derivation (`closed_at` or `last_emi_on < today`), totals arithmetic,
  upsert-preserves-name, close/reopen/delete guards.
- Tests: 409 on delete-open, 409 on close-closed, derived completed status, upsert keeps `name`/`closed_at`.

### 4 · API

- `internal/server/emis.go`: the eight endpoints; `?status` validated like `?status=active|archived`.
- `internal/server/router.go` wiring behind auth.
- `internal/openapi/spec.go`: paths, schemas, 409s.
- Handler tests: status 400, 409 delete-open, import upsert returns `{created, updated}`.

### 5 · Frontend page

- `frontend/src/views/EmisView.vue` (route `/emis`), `frontend/src/components/emi/EmiPlanCard.vue`.
- Stats strip, card grid, closed fold row, `?status`, `?account` chip, empty state.
- Inline rename (Enter/Esc), close/reopen/delete with `ConfirmDialog`.
- `frontend/src/lib/api/client.ts`: the eight calls + types.

### 6 · Import integration

- `ImportStatementView.vue` Preview step: "EMI plans found — N" list with the same numbers, a `Save these plans`
  toggle (on by default), written by one `POST /api/emis/import` after the transactions succeed.
- A failed plan write does not roll back the transactions: the step reports both outcomes separately.

### 7 · Card page + sidebar

- `AccountDetailView.vue`: the EMI block (credit card, ≥1 open plan, static rows, one `View all →`).
- `AppSidebar.vue` + `lib/utils/sidebar.ts`: `EMIs` row with open count.

### 8 · Verification

- `gofmt -l cmd internal migrate.go` · `go vet ./...` · `go build ./...` · `go test ./...` · `govulncheck ./...`.
- `prettier --check`, `vue-tsc --noEmit`, `vitest run`, `vite build`.
- Screenshots 1440 + 390, both themes, of `/emis` (open, closed, empty), the card page block, and the import preview.
- Live contract script against a built binary: import twice → one plan, name kept; delete-open 409; close then delete 204.

## Decisions

| Decision | Why |
| --- | --- |
| Status derived, not stored | `last_emi_on` passing needs no job; a stored flag would need cron and could go stale. |
| Identity = card + first date + total | All printed, none renameable — re-import can never fork or clobber a plan. |
| Name is user-owned, never overwritten by import | The statement's `TRANSACTION EMI` is a receipt label, not a name. |
| Totals computed server-side | One arithmetic, one place to be wrong, and the three headline numbers stay consistent with the list. |
| Delete only when closed | Same shape as the account rule: a live record takes two steps to remove. |
| No `interest_rate` arithmetic | The bank's policy is not in the data; computing it would be confidently wrong. |
| Folded `Closed · N` row instead of a filter | Loans have no closed state (stage 2), so a segmented Open/Closed control would not survive the page growing. |
| No mapping UI for the EMI table | It carries its own header; adding it to the transaction mapping would invent a coupling. |

## Risks

- **Two-line header + description-above-values** is the real shape of the IDFC table; naive line-order parsing will
  silently attach `TRANSACTION EMI` to the wrong row. Mitigation: x-based assembly and a fixture taken from the real
  extraction rather than invented.
- **Identity collision**: two plans with the same first date and total merge. Accepted and documented; the statement
  carries nothing to tell them apart.
- **Timezone**: `last_emi_on < today` must use the server's local date (`internal/time`), not UTC, or a plan closes a
  day early for anyone east of GMT.
- **Card-page duplication**: the block can drift into a second editor. Guard: rows are static, one link out, tested by
  review of the rendered page.
- **Import ordering**: plans are written after transactions; a partial failure must be reported, not swallowed.

## Checkpoints

1. Parser tests green with the real fixture — no backend yet.
2. Migration applies on a fresh DB and on the dev DB; `go test ./internal/repo/sqlite` green.
3. Service guards green (409s, derived status, upsert preservation).
4. `/emis` renders with seeded data; screenshots approved before styling polish.
5. Import of the real PDF twice produces one plan; live contract script output pasted in the PR.
6. Full gates + screenshots, then the PR.
