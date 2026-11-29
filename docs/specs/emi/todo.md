# EMI plans — tasks

Ordered. Tick as they land; each stage ends with its own gate run and commit on `feat/emi-plans`.

## 1 · Parser

- [ ] `ParsedEmiPlan` type + `parseEmiTable(lines)` in `frontend/src/lib/utils/statementPdf.ts`
- [ ] Header band assembled across one or two printed lines (join by x)
- [ ] Description line above the numbers attached to its numeric row
- [ ] Values placed by x, blanks do not shift a row
- [ ] `remaining_amount` falls back to `emi × pending` when the column is absent
- [ ] Unparseable row skipped and counted, never fatal
- [ ] `StatementParse.emiPlans` populated through `parseStatement`
- [ ] Test fixture built from the real IDFC extraction (wrapped header + description line)
- [ ] Tests: ten figures exact · wrapped header · description-below · no-remaining column · bad row · absent table · two plans

## 2 · Data

- [ ] `db/migrations/000012_emi_plans.up.sql` (table + identity unique index + user index)
- [ ] `db/migrations/000012_emi_plans.down.sql`
- [ ] `internal/model/emi_plan.go` — plan, request, response, totals, status constants
- [ ] `transaction_id` column + partial unique index in `000012`
- [ ] `idx_emi_plans_txn` free on delete (deleting a plan clears the transaction's chip)
- [ ] `internal/repo/emi_plan.go` interface
- [ ] `internal/repo/sqlite/emi_plan.go` — create, get, list(status, account), rename, close, reopen, delete, `UpsertMany`
- [ ] `AttachTransaction` / `DetachTransaction` / `ByTransaction`
- [ ] `internal/repo/sqlite/transaction.go` — plan id for a page of transactions in one query
- [ ] Repo tests: identity upsert (insert then update), list filters, user scoping, unique conversion

## 3 · Service

- [ ] `internal/emiservice/service.go`
- [ ] Status derived from `closed_at` or `last_emi_on < today`
- [ ] Totals: `openCount`, `closedCount`, `remaining`, `perMonth`, `freeFrom`
- [ ] Close/reopen/delete guards
- [ ] Upsert preserves `name`, `closed_at`, `closed_reason`, `created_at`
- [ ] Tests: delete-open 409 · close-closed 409 · completed derivation · rename survives re-import
- [ ] Manual-plan derivation: pending = instalments whose date has passed, `last_emi_on = first + (n − 1) months`
- [ ] Conversion guards: same transaction twice 409; deleting the plan frees the transaction
- [ ] Test: account and ledger totals identical before/after a conversion

## 4 · API

- [ ] `internal/server/emis.go` — eight handlers
- [ ] `?status=open|closed|all` validated, `400` on anything else
- [ ] Router wiring + auth
- [ ] `internal/openapi/spec.go` — paths, schemas, `409`/`400` responses, `transactionId`, `linkedEmiPlanId`
- [ ] Handler tests: 400 status · 409 delete-open · import returns `{created, updated}` · conversion returns the plan id

## 5 · Frontend page

- [ ] `frontend/src/lib/api/client.ts` — types + eight calls
- [ ] `frontend/src/views/EmisView.vue` + route `/emis`
- [ ] `frontend/src/components/emi/EmiPlanCard.vue`
- [ ] Stats strip (still owed · per month · free from)
- [ ] Card grid two-up, one-up on a phone
- [ ] Closed fold row → `?status=closed`
- [ ] `?account` chip, clearable
- [ ] Inline rename (Enter saves, Esc cancels, focus returns to the pencil)
- [ ] Close / Reopen / Delete with confirm dialogs; Delete only offered when closed
- [ ] Empty state with no invented numbers

## 6 · Convert from a transaction

- [ ] `ConvertToEmiDialog.vue`: EMI amount, instalments, first EMI date, optional rate
- [ ] Prefill `amount ÷ instalments` and the same day next month
- [ ] Live preview in the dialog: total, last date, “₹x a month for n months”
- [ ] Transaction actions menu: `Make it an EMI`, only for a debit on a credit-card account without a plan
- [ ] `EMI` chip on a transaction row that has one, opening the plan
- [ ] Plan card shows “from <purchase>, <date>” with a link back to the transaction
- [ ] `PATCH` attaches / changes / clears the purchase from the plan
- [ ] Dialog states plainly that nothing moves and no total changes

## 7 · Import integration

- [ ] Preview step: "EMI plans found — N" with the printed figures
- [ ] `Save these plans` toggle, on by default
- [ ] Written by one `POST /api/emis/import` after transactions succeed
- [ ] Partial failure reported as its own line, transactions not rolled back
- [ ] Real PDF: 42 rows **and** 1 plan in the same import

## 8 · Card page + sidebar

- [ ] `AccountDetailView.vue` EMI block (credit card, ≥1 open plan)
- [ ] Rows static, one `View all →` to `/emis?account={id}`
- [ ] No block at all when the card has no open plan
- [ ] Archived card: block renders read-only
- [ ] `AppSidebar.vue` + `sidebar.ts`: `EMIs` row, open-count badge, always present

## 9 · Verification

- [ ] `gofmt -l cmd internal migrate.go` prints nothing
- [ ] `go vet ./...` · `go build ./...` · `go test ./...` · `govulncheck ./...`
- [ ] `prettier --check "src/**/*.{vue,ts,css}"` clean
- [ ] `vue-tsc --noEmit` · `vitest run` · `vite build`
- [ ] Screenshots 1440 + 390, both themes: `/emis` open, `/emis` closed, `/emis` empty, card-page block, import preview
- [ ] Live contract: import twice → one plan with the name kept; `DELETE` open → 409; close → delete → 204
- [ ] Live contract: convert a transaction → plan created, ledger sum unchanged, second convert → 409
- [ ] Import a statement with no EMI table → nothing created
- [ ] Spec updated wherever a decision changed during the build
