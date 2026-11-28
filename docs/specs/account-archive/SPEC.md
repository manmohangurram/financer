# Account archive

## Objective

Let an account be retired without losing its history. **Archive replaces Delete**: an active
account can only be archived; an archived account can be restored or deleted. Archived accounts
leave the current picture — balances, net worth, the sidebar — but every transaction they hold
stays and stays reachable.

## Lifecycle

```
active --archive--> archived --restore--> active
                      |
                      +--delete--> gone
```

- `Archive` is offered wherever an account is managed. `Delete` is **only** offered on the
  Archived page, per account.
- Deleting an account that was never archived is refused by the server, not merely hidden in
  the UI.
- A mistyped account therefore takes two steps to remove. This is accepted.

## Data

Migration `000011_account_archive.up.sql`:

```sql
ALTER TABLE accounts ADD COLUMN archived_at TEXT NULL;
CREATE INDEX IF NOT EXISTS idx_accounts_user_archived ON accounts (user_id, archived_at);
```

`archived_at` holds the same text timestamp as `created_at` (`nowGoTS()`), so `NULL` means
active and a value means archived. `down.sql` drops the index and the column.

## API

| Method   | Path                         | Behaviour                                                                                                                                              |
| -------- | ---------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `GET`    | `/api/accounts`              | Scoped by `?status=active\|archived`. Default `active`. `archived` returns retired accounts, most recently archived first. Any other value is a `400`. |
| `POST`   | `/api/accounts/{id}/archive` | Sets `archived_at`. `409` if already archived.                                                                                                         |
| `POST`   | `/api/accounts/{id}/restore` | Clears `archived_at`. `409` if not archived.                                                                                                           |
| `DELETE` | `/api/accounts/{id}`         | `204` when archived. `409` when active — archive first.                                                                                                |

`AccountResponse` gains `archivedAt` (`omitempty`), so a client can tell the two kinds apart
without a second call. All ids stay plain strings on the wire; everything stays scoped by
`user_id`.

**Filtering is the server's job.** No screen filters a list it fetched: it asks for the set it
wants with a query parameter and the server returns exactly that set. `status` is the pattern —
an enum, defaulted, and rejected with a `400` when it is not one of the documented values, so a
typo surfaces immediately instead of silently returning the wrong list. The same rule applies to
every list endpoint in the API.

## What leaves the current picture

Every existing account query gains `archived_at IS NULL`:

- `AccountRepo.List` — the sidebar and the accounts page.
- `AccountRepo.ListPage` — the paginated accounts list.
- `AccountRepo.SumBalance` — net worth.
- `AccountRepo.SumTotals` — credit/debit roll-ups.

`internal/server/analytics.go` reads `accountSvc.List`, so it inherits the filter.

**Deliberate decision — spending history is not rewritten.** A transaction on an archived
account still appears in the ledger and still counts in spending analysis for the month it
happened. Archiving removes an account from _what you have now_, not from _what you spent_;
retroactively changing past months would make every historical report disagree with the
statement it came from. If the opposite is wanted, it is a filter on the spending query, not a
change to this model.

## Sidebar

- Lists active accounts only (already true once `List` filters).
- A debt account — `isDebt(type)`, i.e. `LOAN` or `CREDIT_CARD` — with `balance < 0` renders in
  red. At `balance >= 0` it renders normally. Non-debt accounts never go red for being negative.
- Below the account list, one `Archived · N` row (archive icon) opening `/accounts/archived`.
  It is always shown, so the page never becomes unreachable.

## Archived page — `/accounts/archived`

- Its own route, reached from the `Archived` row in the sidebar, which is always present.
- One row per archived account: name, type, ending numbers, **balance it was left at** and
  archived date. The row opens that account's own page — the list itself has no actions.

## Every account's own page — `/accounts/{id}`

- `GET /api/accounts/{id}` reads one account, archived or not, so the page works for both.
- The page holds the account's own ledger and its own actions:
  - **active:** `Import`, `Add`, `Edit`, `Archive`;
  - **archived:** `Restore`, `Delete`, plus an `archived` stamp and a note that it is out of the
    totals. The ledger still lists every transaction, read-only.
- `Delete` asks for confirmation naming the account and warns that the transactions go with it.
- Archiving on this page leaves you on the page: the actions swap to Restore/Delete in place.

## Where accounts are managed

There is no separate Manage page and no toolbar acting on a selection. The Accounts page is the
book — net worth, the account strip, every entry — and each chip opens that account's page.
Creating an account is the one action that stays on `/accounts`.

## Read-only account detail

An archived account opens with a banner — _"Archived — not part of your totals. Its
transactions are kept."_ — and refuses anything that would write: no new transaction, no
transfer in or out, no statement import, no balance edit. Reading, filtering and exporting the
ledger still work.

## Out of scope

Auto-archiving, bulk archive, an audit log of who archived what, archiving categories, new MCP
tools (the existing account tools simply return active accounts), and any scheduled archive.

## Success

1. An archived account appears in no balance, no net worth, no sidebar entry, no accounts list.
2. Opening it from `/accounts/archived` lists every transaction it ever held.
3. `DELETE` on an active account returns `409` — proven by a test, not by a missing button.
4. Restoring an account puts it back in every total it left.
5. The sidebar shows a credit card and a loan in red while owed, and neither once cleared.
