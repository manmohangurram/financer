# Statement column mapping — plan

Status: parser and template API are **done and verified**; the UI is being rebuilt to the
approved three-step design.

## Done

- `frontend/src/lib/utils/statementPdf.ts` — header-driven reader, no bank knowledge.
  Verified against two real files:
  - **IDFC FIRST credit card** (`IDFC FIRST Bank_Credit Card_Statement_22032026.pdf`):
    4 columns, one amount column with a welded `DR`/`CR`, no balance. **42 rows, debits
    ₹27,451.59, credit ₹407.04** — matching the statement's own summary. `DD/MM/YYYY`.
  - **HDFC bank account** (`Acct Statement_7713_17112026_23.16.00.pdf`): 7 printed columns,
    two amount columns, `Chq./Ref.No.` and a running `Closing Balance`. **997 rows, debits
    ₹53,61,501.37, credits ₹55,92,698.90**, balance chain reconciles, `DD/MM/YY`, every row
    carries its reference.
- `statementPdf.test.ts` — 21 cases, including both real layouts and the three parser bugs
  those files exposed:
  - cells printed **left of their header label** (the bank prints narration at x≈72 while the
    header sits at x≈144) were being classified as the date column and dropped;
  - a line **under** a row belongs to that row — while the last line **above** a row is that
    row's merchant; the old rule conflated the two and glued merchants onto the wrong row;
  - a trailing `STATEMENT SUMMARY` block was being imported as a merchant.
- Backend templates: `000010_statement_mappings`, `internal/model/statement_mapping.go`,
  `internal/repo/statement_mapping.go`, `internal/repo/sqlite/statement_mapping.go`,
  `internal/statementmappingservice`, `internal/server/statement_mappings.go`, OpenAPI.

## 1. Route + shell

- `frontend/src/router/index.ts` — `/accounts/import` → `ImportStatementView.vue`.
- Shell: one fixed-size box (520 px desktop, full height phone), header with file name and
  column count, three-step bar (File / Mapping / Preview), scrolling middle, pinned footer.
- The old 4-step `StatementImportModal.vue` and every call site are removed.

## 2. File step

- Drop zone + file picker, `application/pdf` only.
- On pick: read the header, build the columns, run `suggestMapping` + `detectDateFormats`.
- Refusal path: no header row → the message that names the MCP server, with the file still
  chosen so the reader can retry.
- Auto-advance to Mapping when the read succeeds.

## 3. Mapping step

- Tiles: one per saved template, `name` + `one amount · DD/MM/YYYY · used N×`, and a match meter
  on the right (one bar per field; filled = printed here).
- Selectable = every field the template needs is printed. Auto-select: exact match, else the
  most-used that fits, else the New tile.
- New tile: label swaps for a name field in place; fixed height; never moves the layout.
- Columns of this statement: letter, printed label, role select. Amount mode toggle. Date
  format select only when ambiguous.
- No row values on this step.

## 4. Preview step

- Table of parsed rows, duplicate rows flagged with the reason, footer totals (count, debits,
  credits).
- Import button: writes rows, then writes the template if a name was typed; reports
  imported / skipped duplicates.
- Failure keeps the dialog open with the reason.

## 5. Gates

- `vue-tsc`, `npm test`, `npm run build`, `format:check`.
- Chrome DevTools at 375 and 1440, both themes: every step, the ambiguous-date path, the
  no-header refusal, a saved template that fits, one that does not.
- Re-import the real IDFC PDF and confirm 42 rows before the PR.

## Risks

- The box must not resize between steps; measure, don't eyeball.
- Template matching is by printed label — a statement that renames a column makes its template
  unselectable, which is correct but must be explained on the tile.
