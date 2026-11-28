# Statement column mapping — todo

## Parser — done

- [x] Header-driven reader, no bank knowledge (`statementPdf.ts`)
- [x] Verified against the real IDFC credit-card statement — 42 rows, totals match its summary
- [x] Verified against the real HDFC bank statement — 997 rows, balance reconciles, 0 missing refs
- [x] Fixed: cells printed left of their header, narration above vs below a row, `STATEMENT SUMMARY` block
- [x] 21 parser tests in `statementPdf.test.ts`

## Templates — done

- [x] `000010_statement_mappings` + repo + service + handlers + OpenAPI
- [x] Stored by printed label; matching is case-insensitive per column
- [x] Written only when Import is pressed; empty name = not remembered

## Import UI — done

- [x] `/accounts/import` → `ImportStatementView.vue`
- [x] Fixed box, three-step bar (File / Mapping / Preview), pinned footer
- [x] File step: drop zone, header read on pick, refusal message when no header
- [x] Mapping step: saved templates as tiles with match meters; a template is selectable
      only when every column it names is printed, and says what is missing when not
- [x] Mapping step: New tile's label becomes the name field in place
- [x] Mapping step: column roles, amount mode, date format only when ambiguous
- [x] Preview step: rows, duplicate flags, totals, account select, Import
- [x] Duplicates checked in batches of 500; rows written in batches of 100
- [x] `StatementImportModal.vue` deleted; the Accounts page's Import button routes to the page
- [x] `vue-tsc`, `npm run build`, 64 tests passing

## Verification

- [x] Real IDFC PDF → 42 rows, totals match
- [x] Real HDFC PDF → 997 rows, balance chain reconciles
- [ ] DevTools: 375 + 1440, both themes, every step of the new page
- [ ] Ambiguous `DD/MM` vs `MM/DD` path in the browser
- [ ] No-header refusal message in the browser
