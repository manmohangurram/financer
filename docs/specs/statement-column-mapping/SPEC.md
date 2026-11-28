# Statement column mapping

## Objective

Make a statement PDF's own header row the only thing the importer trusts. The code stops
carrying per-bank knowledge: it extracts the printed columns, uses regex only to _suggest_ a
role for each, and lets the reader say what everything is. A mapping that works is saved under
a name the reader chooses and offered the next time they import.

## Flow

Three steps in one fixed-size dialog on `/accounts/import`. The frame is 520 px on desktop and
full-height on the phone, and **does not resize between steps** — header, step bar and footer are
pinned, only the middle scrolls, and inside the Mapping step only the saved-template list
scrolls.

1. **File** — drop or pick a PDF. The header row is read immediately and the column count is
   shown, so the next step is never a surprise.
2. **Mapping** — the saved templates as tiles (name left, one match bar per field the template
   needs on the right), then the columns of _this_ statement with their roles. The New-mapping
   tile's label becomes a name field when tapped; the name is stored **only when Import is pressed**
   on the Preview step. There is no Review step — Preview owns the rows.
3. **Preview** — the parsed rows, duplicates flagged, totals, and the Import button. Importing is
   what writes the rows and, if a name was typed, the template.

A saved template whose fields are all printed in this statement is **selectable and auto-selected**
(most-used wins if several fit). One that needs a field this statement does not print is
disabled and says which field is missing. Mapping never shows row values — those are Preview's job.

## Behaviour

### Column detection

- The header row is the first line that names a merchant column (`details`, `description`,
  `narration`, `particulars`) **and** a money column (`amount`, `total`, `withdrawal`,
  `deposit`, `debit`, `credit`, `balance`).
- Its text items are listed left to right as columns `A`, `B`, … Header fragments that carry
  no word — `(`, `)`, `₹` printed as `r` — are dropped.
- **A statement with no header row is refused.** The Map step says so and names the MCP server
  as the route for scripted imports. There is no positional fallback and no preset layout.

### Roles

One role per printed column: **Date, Name, Reference, Debit, Credit, Amount, Type, Balance,
Not used**. Any role may be re-assigned from the column list; the document is re-read on every
change.

- `Date` and `Balance` are the only columns that can be _unmapped_ by choice; `Date` is required
  for a valid parse. `Balance` is optional — a credit card prints no running balance.
- `Type` is the column that says `DEBIT`/`CREDIT` or `DR`/`CR` on each row.

### Amount modes

A two-way toggle in the Mapping step:

| Mode          | Reader picks                           | Direction comes from                                                                 |
| ------------- | -------------------------------------- | ------------------------------------------------------------------------------------ |
| **2 columns** | a Debit column and a Credit column     | which of the two carries the value                                                   |
| **1 column**  | an Amount column, plus the Type column | the Type column, else a `DR`/`CR` printed in the amount cell, else the balance delta |

`Type` only exists in one-column mode; the Debit/Credit roles only exist in two-column mode.

### Date format

- Every date cell in the mapped column is matched against a fixed candidate set:
  `DD/MM/YYYY`, `DD/MM/YY`, `DD-MM-YYYY`, `DD-MM-YY`, `DD.MM.YYYY`, `YYYY-MM-DD`,
  `YYYY/MM/DD`, `DD/Mon/YYYY`, `DD-Mon-YYYY`, `DD Mon YYYY`, `Mon DD, YYYY`.
- A candidate survives only if it parses **every** cell in the column as a real calendar date.
- One survivor → used silently. Two or more (in practice `DD/MM` and `MM/DD` when every day
  part is ≤ 12) → the Mapping step shows a **format select containing only the survivors**, and a
  choice is required before Preview. A cell that fits no candidate makes the parse invalid and
  names the offending row.

### Saved mappings

- Stored server-side, per user, listed in the Mapping step as tiles as soon as a PDF is chosen.
- A saved mapping records the role of each column **by its printed label**, plus the mode and the
  date format. Applying it to a new statement matches labels case-insensitively; a field the
  statement no longer prints is what makes that template unselectable, and the tile names it.
- **A template is written only when Import is pressed.** The name lives in the New-mapping tile;
  an empty name means the mapping is used for that import and not kept. There is no Save button
  and no saved record before the import happens.
- Saving under a name that already exists replaces that mapping.
- The API supports deleting a mapping; a Manage sheet for rename/delete is **deferred** and is not
  part of this change.

### Validation (unchanged where it still applies)

- Rows are read with the mapping exactly as chosen — never silently re-detected.
- When a Balance column is mapped, the running balance must reconcile; a break blocks Continue
  and names the row. Without a balance column the parse is valid as long as rows were read.
- Reference numbers come from the mapped Reference column, then from the narration fallback.
- Re-imports are still checked for duplicates by reference, then by date + type + amount.

## API

```
GET    /api/statement-mappings        → { mappings: StatementMapping[] }   newest first
POST   /api/statement-mappings        body { name, spec }  → 201 (created) / 200 (replaced)
DELETE /api/statement-mappings/:id    → 204
```

`StatementMapping` = `{ id, name, spec, createdAt, updatedAt }`; `spec` is opaque JSON owned by
the frontend (roles by label, mode, date format). `name` is 1–80 characters, trimmed, unique per
user; `spec` must be a JSON object under 8 KB. All routes are per-user scoped.

## Boundaries

- The parser keeps no bank-specific knowledge: no preset layouts, no fixed column names, no
  "the balance is the last amount" fallbacks. The legacy `StatementLayout` presets and the
  "Column layout" dropdown are deleted.
- Scanned/image PDFs, non-₹ currencies and in-app AI import are out of scope; the MCP server is
  the documented route for a PDF this importer cannot read.
