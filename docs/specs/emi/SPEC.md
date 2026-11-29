# EMI plans

## Objective

A credit-card statement prints an **Active EMI Details** table: a purchase split into instalments, with its
principal, interest, rate, total, first and last instalment dates, count, EMI amount, pending count and remaining
balance. Today those numbers die at import. This feature captures that table on import, keeps it, and gives it a page.

An EMI plan is **a lens over spending that already exists**, never a second expense. The instalment reaches the ledger
as two debits — interest and principal — and the plan only describes them. Nothing here adds money to a total.

## Lifecycle

```
imported --> open --(last EMI date passes)--> closed · completed
                \--(Close)------------------> closed · closed early
closed --(Reopen)--> open
closed --(Delete)--> gone
```

- **Open** — instalments remain and the last date has not passed.
- **Closed** — either every date has passed (`completed`) or the user closed it early (`closed early`). Both stay on
  the page, under a single folded `Closed · N` row, because history is the point.
- **Delete** is only allowed on a closed plan. The server refuses an open one with `409`, mirroring the account rule:
  a live plan is not erased in one click.

Status is **derived, never stored**: a plan is closed when `closed_at` is set _or_ `last_emi_on` is in the past. No
job, no cron, no nightly flag to go stale.

## Data

Migration `000012_emi_plans.up.sql`:

```sql
CREATE TABLE IF NOT EXISTS emi_plans (
  id                  TEXT PRIMARY KEY,
  user_id             TEXT NOT NULL,
  account_id          TEXT NOT NULL,
  name                TEXT NOT NULL,            -- the user's label
  statement_label     TEXT NOT NULL,            -- what the bank printed
  loan_amount         REAL NOT NULL DEFAULT 0,
  interest_amount     REAL NOT NULL DEFAULT 0,
  interest_rate       REAL NOT NULL DEFAULT 0,  -- stored, never used in a calculation
  total_amount        REAL NOT NULL DEFAULT 0,
  emi_amount          REAL NOT NULL DEFAULT 0,
  instalments_total   INTEGER NOT NULL DEFAULT 0,
  instalments_pending INTEGER NOT NULL DEFAULT 0,
  remaining_amount    REAL NOT NULL DEFAULT 0,
  first_emi_on        TEXT NOT NULL,            -- YYYY-MM-DD
  last_emi_on         TEXT NOT NULL,            -- YYYY-MM-DD
  source              TEXT NOT NULL DEFAULT 'import',
  transaction_id      TEXT NULL,               -- the purchase this plan came from
  closed_at           TEXT NULL,
  closed_reason       TEXT NULL,                -- 'completed' | 'closed early'
  created_at          TEXT NOT NULL,
  updated_at          TEXT NOT NULL
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_emi_plans_identity
  ON emi_plans (user_id, account_id, first_emi_on, total_amount);
CREATE INDEX IF NOT EXISTS idx_emi_plans_user ON emi_plans (user_id, account_id);
CREATE UNIQUE INDEX IF NOT EXISTS idx_emi_plans_txn
  ON emi_plans (user_id, transaction_id) WHERE transaction_id IS NOT NULL;
```

`transaction_id` is the optional link to the purchase the plan was made from. Imported plans leave it `NULL` —the
statement prints a description, not a reference, so a plan cannot be matched to its purchase without guessing. It
has the same shape as `linkedTransferId` on a transaction, and the same role: a plan that knows where it came from.

`down.sql` drops both indexes and the table. Timestamps are the same text stamps as every other table (`nowGoTS()`).

## Identity and re-import

The unique index is the whole re-import story. A plan is identified by **card + first EMI date + total amount** —
none of which the user can rename, and all of which the statement prints.

On import the row is upserted:

| Updated from the statement                                                                                     | Never touched after creation                                 |
| -------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------ |
| `instalments_pending`, `remaining_amount`, `emi_amount`, `instalments_total`, `last_emi_on`, `statement_label` | `name`, `source`, `created_at`, `closed_at`, `closed_reason` |

So next month's statement moves `2 pending` to `1 pending` without undoing your rename, and a plan you closed early
does not reappear as open. `first_emi_on` and `total_amount` are part of the key, so they cannot change.

**Known limit, accepted:** two plans on the same card with the same first date and the same total amount would merge
into one. The statement has no per-plan reference to disambiguate them.

## Parser

`frontend/src/lib/utils/statementPdf.ts` gains `parseEmiTable(lines: StatementLine[]): ParsedEmiPlan[]`, and
`StatementParse` gains `emiPlans`.

The table is found and read **from the printed header row**, like the transaction parser — no bank names:

- The header band may wrap over two lines (`Loan / Amount`, `Interest / Amount`, …). Header cells are joined by their
  x position: a header item on the line below belongs to the column whose x range is nearest.
- The plan's description (`TRANSACTION EMI`) prints above its numbers, on its own line. It is attached to the following
  numeric line when their x ranges overlap.
- Values are placed by x against the header columns, not by order, so an empty cell does not shift a row.
- `remaining_amount` falls back to `emi_amount × instalments_pending` when the column is absent.
- A row that cannot yield both an EMI amount and a first date is skipped and counted; it never aborts the import.

The EMI table is **not** part of the transaction column mapping: it has its own header and its own shape, so the
Mapping step is untouched.

## Converting a transaction (the manual path)

A purchase already in the ledger can become a plan without a statement. This is the fallback for a card that prints no
EMI table, and the way to record a conversion you made at the bank after the statement was written.

**It is shaped like a transfer and it is not one.** A transfer links two transactions and _moves money_ — the link
creates a second row and changes both balances. A conversion links one transaction and **moves nothing**: the purchase
is already the expense, the instalments are already debits in the ledger, and the plan is a description of them.
Nothing is credited back, no adjustment row is invented, no total changes.

- Offered from a transaction's own actions, only when it is a `DEBIT` on a `CREDIT_CARD` account and no plan already
  points at it. One plan per transaction, enforced by the partial unique index.
- The dialog asks only what a statement would print and the app cannot infer: **EMI amount**, **instalments**,
  **first EMI date**, and an optional interest rate. It prefills `amount ÷ instalments` and the same day next month.
- A manual plan has no printed pending count, so **pending is derived from its dates**: an instalment counts as paid
  once its date has passed. `remaining = emi_amount × pending`, and `last_emi_on = first + (n − 1) months`.
- The plan shows where it came from (`from Tripstacc, 5 May`), and the transaction carries an **EMI** chip in the
  ledger that opens the plan. `WireTxn` gains `linkedEmiPlanId` beside `linkedTransferId`.
- `PATCH /api/emis/{id}` may attach, change or clear `transactionId` later; the purchase itself is never modified.

**Never auto-matched.** An imported plan is not tied to a purchase by amount or date: two plans can share a total and
an EMI date, and a wrong guess is worse than no link.

## API

| Method   | Path                    | Behaviour                                                                                                                                        |
| -------- | ----------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------ |
| `GET`    | `/api/emis`             | `?status=open\|closed\|all` (default `open`) and `?account={id}`. Any other status is a `400`. Returns plans plus `totals` for the filtered set. |
| `GET`    | `/api/emis/{id}`        | One plan.                                                                                                                                        |
| `POST`   | `/api/emis`             | Manual plan. Optional `transactionId` — the purchase it came from.                                                                               |
| `PATCH`  | `/api/emis/{id}`        | `name`; `transactionId` to attach, change or clear the purchase. Amounts are statement facts, not user facts.                                    |
| `POST`   | `/api/emis/{id}/close`  | Sets `closed_at` + reason. `409` when already closed.                                                                                            |
| `POST`   | `/api/emis/{id}/reopen` | Clears `closed_at`. `409` when no manual close.                                                                                                  |
| `DELETE` | `/api/emis/{id}`        | `204` when closed, `409` when open.                                                                                                              |
| `POST`   | `/api/emis/import`      | `{ accountId, plans[] }`, upserted by identity. Returns `{ created, updated, planIds }`.                                                         |

`GET /api/emis` returns a `totals` object — `openCount`, `closedCount`, `remaining`, `perMonth`, `freeFrom` — so the
page's three headline numbers are the server's arithmetic, not the client's. Ids stay plain strings; everything stays
scoped by `user_id`.

A transaction that a plan points at answers with `linkedEmiPlanId`, so the ledger can mark it without a second call.

## Page — `/emis`

Layout **A**: plans as cards, closed plans folded into one row.

```
EMIs                            3 open · ₹1,64,144 still owed · clear from May 2027          [Add EMI]
────────────────────────────────────────────────────────────────────────────────────────────────────
STILL OWED ₹1,64,144        PER MONTH ₹39,561            FREE FROM May 2027
across 3 plans              8 instalments left           last instalment 22 Apr
────────────────────────────────────────────────────────────────────────────────────────────────────
CARD PLANS   3 open · 1 closed                                                    ₹39,561 a month
┌──────────────────────────────┐ ┌──────────────────────────────┐
│ Tripstacc           [ OPEN ] │ │ Sofa — the 15,406 one [ OPEN]│
│ IDFC FIRST ··2483 →          │ │ IDFC FIRST ··2483 →          │
│ ₹1,50,520   of ₹1,80,624     │ │ ₹5,290      of ₹16,009       │
│ ▓░░░░░░░░░░░░░░░░░░░░░░░░    │ │ ▓▓▓▓▓▓▓▓▓▓▓▓▓░░░░░░░░░      │
│ 1 of 6 paid     5 months left│ │ 2 of 3 paid     1 month left │
│ ₹30,104 /month ends 22 Apr 27│ │ ₹5,290 /month ends 22 Dec 26 │
└──────────────────────────────┘ └──────────────────────────────┘
CLOSED · 1  Apple Store — AirPods  ICICI Platinum ··7713  ₹7,497  finished 12 Sep 2026  ›
```

- Cards are two-up on desktop, one-up on a phone.
- `x of y paid` and `n months left` come from the printed counts; the bar is
  `(instalments_total − instalments_pending) / instalments_total`.
- The card name under each plan is the only link back to that card: `/accounts/{id}`.
- A pencil turns the name into an input in place: Enter saves, Esc cancels. Renaming never touches an amount.
- `Closed · N` is shown when N > 0 and opens `/emis?status=closed`, which renders the same cards, read-only apart from
  Rename, Reopen and Delete.
- Empty state: no plans at all — one line pointing at import or `Add EMI`. No invented stats.
- `?account={id}` narrows the page and shows a clearable chip naming the card.

## Card page — `/accounts/{id}`

A credit card with at least one open plan gains one block between the balance strip and the ledger:

```
EMIs     2 open · ₹35,394 a month · next 22 Dec 2026                    View all →
─────────────────────────────────────────────────────────────────────────────────
Tripstacc          ▓░░░░░░░  1 of 6   ends 22 Apr 2027       ₹30,104   ›
Sofa — the 15,406  ▓▓▓▓▓▓░░  2 of 3   ends 22 Dec 2026        ₹5,290   ›
```

- Rows are static; **`View all →` is the only link** (`/emis?account={id}`). Nothing on this page edits a plan or moves
  money, so there is exactly one place a plan can be renamed.
- A card with no open plan shows **nothing** — not a "0 EMIs" panel. Closed plans are not counted here; they live on
  `/emis`.
- Archived cards keep their block, read-only, and the link still resolves.

## Sidebar

One `EMIs` row under the account list, badge = open count, quiet at zero, always present so `/emis` stays reachable.

## Boundaries

- **No amortisation.** `interest_rate` is stored and displayed exactly as printed. Nothing computes an interest split,
  a schedule, or "what you save by paying early".
- **Nothing is posted twice.** A plan adds no expense and no balance movement; the two debits per instalment are
  already in the ledger and stay the only money.
- **Spending history is not rewritten** — the same rule as the account archive.

## Out of scope

Loan accounts and their EMIs (stage 2), prepayment, per-instalment links from a plan to its two ledger rows, EMI
conversion from inside the app, interest-saved calculators, MCP tools, editing amounts after import, auto-matching an
imported plan to the purchase that produced it, and generating transactions from a plan.

## Success

1. Importing the IDFC statement yields one plan whose ten printed figures match the statement exactly:
   `15,406 · 603 · 18% · 16,009 · 22 Apr 2026 · 22 Jun 2026 · 3 · 5,290 · 2 · 10,580`.
2. Importing the same statement again leaves **one** plan, `pending` updated, and the name preserved.
3. A statement with no EMI table changes nothing and adds nothing.
4. `/emis` totals equal the sum of the open plans; open and closed counts are both stated.
5. A plan whose last date has passed shows under `Closed` with no job running.
6. `DELETE` on an open plan returns `409`; on a closed plan `204` — proven by a test.
7. The card page shows the block only when the card has an open plan, and never duplicates what `/emis` owns.
8. Converting a transaction creates one plan, sets `linkedEmiPlanId` on that transaction, and changes **no** total and
   **no** balance — proven by a test that compares the ledger sum before and after.
9. Converting the same transaction twice returns `409`; deleting the plan frees the transaction to be converted again.
