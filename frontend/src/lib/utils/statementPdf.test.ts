import { describe, expect, it } from 'vitest';
import {
  detectColumns,
  detectDateFormats,
  mappingToSpec,
  parseDate,
  parseStatement,
  specToMapping,
  suggestMapping,
  type StatementLine
} from './statementPdf';

type Cell = [number, string];

const line = (...cells: Cell[]): StatementLine => ({
  text: cells
    .map(([, s]) => s)
    .join(' ')
    .replace(/\s+/g, ' ')
    .trim(),
  items: cells.map(([x, s]) => ({ x, s }))
});

/** HDFC: two amount columns and a running balance. */
const HDFC: StatementLine[] = [
  line(
    [40, 'Date'],
    [144, 'Narration'],
    [284, 'Chq./Ref.No.'],
    [362, 'Value Dt'],
    [405, 'Withdrawal Amt.'],
    [491, 'Deposit Amt.'],
    [564, 'Closing Balance']
  ),
  line(
    [34, '13/04/26'],
    [72, 'UPI-A'],
    [289, '0000316604154309'],
    [362, '13/04/26'],
    [438, '50,000.00'],
    [591, '232,229.71']
  ),
  line(
    [34, '13/04/26'],
    [72, 'UPI-B'],
    [289, '0000064559085757'],
    [362, '13/04/26'],
    [520, '1,591.00'],
    [591, '233,820.71']
  )
];

/** IDFC credit card: one amount column, its Dr/Cr welded to the number, no balance. */
const IDFC: StatementLine[] = [
  line([60, 'Date'], [194, 'Details'], [324, 'EMI Eligibility Forex Transactions'], [477, 'Total Amount (']),
  line([97, 'ING*REDBUS INDIA PVT L,']),
  line([47, '23/02/2026'], [496, '844.10 DR']),
  line([47, '24/02/2026'], [204, 'Swiggy Limited, Bangalore'], [496, '539.00 DR']),
  line([47, '19/03/2026'], [262, 'ORBGEN TECHNOLOGIES, GURGAON'], [496, '407.04 CR'])
];

describe('columns', () => {
  it('reads the header row left to right and drops fragments', () => {
    const columns = detectColumns(IDFC);
    expect(columns.map((c) => c.label)).toEqual([
      'Date',
      'Details',
      'EMI Eligibility Forex Transactions',
      'Total Amount ('
    ]);
    expect(columns.map((c) => c.key)).toEqual(['A', 'B', 'C', 'D']);
  });

  it('suggests roles from the labels alone', () => {
    expect(suggestMapping(detectColumns(IDFC))).toMatchObject({
      mode: 'one',
      date: 'A',
      name: 'B',
      amount: 'D',
      balance: ''
    });
    expect(suggestMapping(detectColumns(HDFC))).toMatchObject({
      mode: 'two',
      date: 'A',
      name: 'B',
      ref: 'C',
      debit: 'E',
      credit: 'F',
      balance: 'G'
    });
  });

  it('refuses a PDF with no header row', () => {
    const out = parseStatement([line([47, '23/02/2026'], [496, '844.10 DR'])]);
    expect(out.headerless).toBe(true);
    expect(out.valid).toBe(false);
    expect(out.rows).toHaveLength(0);
    expect(out.problem).toMatch(/no column headers/i);
    expect(out.problem).toMatch(/MCP/);
  });
});

describe('two amount columns (HDFC)', () => {
  it('takes the direction from which column carries the value', () => {
    const out = parseStatement(HDFC);
    expect(out.rows).toHaveLength(2);
    expect(out.rows[0]).toMatchObject({ amount: 50000, type: 'DEBIT', occurredAt: '2026-04-13' });
    expect(out.rows[1]).toMatchObject({ amount: 1591, type: 'CREDIT', balanceAfter: 233820.71 });
    expect(out.valid).toBe(true);
  });

  it('flags a balance that stops reconciling', () => {
    const broken = HDFC.map((l, i) =>
      i === 2 ? line([34, '13/04/26'], [72, 'UPI-B'], [520, '1,591.00'], [591, '999.00']) : l
    );
    const out = parseStatement(broken);
    expect(out.valid).toBe(false);
    expect(out.problem).toMatch(/Balance breaks/);
  });
});

describe('one amount column with a Dr/Cr marker (IDFC)', () => {
  it('reads the merchant from the line above and types each row', () => {
    const out = parseStatement(IDFC);
    expect(out.mapping).toMatchObject({ mode: 'one', date: 'A', name: 'B', amount: 'D', dateFormat: 'DD/MM/YYYY' });
    expect(out.rows).toHaveLength(3);
    expect(out.rows[0]).toMatchObject({ amount: 844.1, type: 'DEBIT', occurredAt: '2026-02-23' });
    expect(out.rows[0].name).toContain('REDBUS');
    expect(out.rows[1]).toMatchObject({ amount: 539, type: 'DEBIT', occurredAt: '2026-02-24' });
    expect(out.rows[2]).toMatchObject({ amount: 407.04, type: 'CREDIT', occurredAt: '2026-03-19' });
    expect(out.valid).toBe(true);
    expect(out.debits).toBe(1383.1);
    expect(out.credits).toBe(407.04);
  });

  it('takes the direction from a separate Type column when one is mapped', () => {
    const typed: StatementLine[] = [
      line([40, 'Date'], [120, 'Details'], [380, 'Amount'], [500, 'Type']),
      line([34, '13/04/26'], [120, 'UPI-A'], [400, '1,000.00'], [500, 'DR']),
      line([34, '14/04/26'], [120, 'UPI-B'], [400, '250.00'], [500, 'CR'])
    ];
    const columns = detectColumns(typed);
    const out = parseStatement(typed, { ...suggestMapping(columns)!, type: 'D' });
    expect(out.rows).toHaveLength(2);
    expect(out.rows[0]).toMatchObject({ amount: 1000, type: 'DEBIT' });
    expect(out.rows[1]).toMatchObject({ amount: 250, type: 'CREDIT' });
    expect(out.valid).toBe(true);
  });

  it('refuses to guess when nothing says the direction', () => {
    const bare: StatementLine[] = [
      line([40, 'Date'], [120, 'Details'], [380, 'Amount']),
      line([34, '13/04/26'], [120, 'UPI-A'], [400, '1,000.00'])
    ];
    const out = parseStatement(bare);
    expect(out.valid).toBe(false);
    expect(out.problem).toMatch(/no debit\/credit direction/i);
  });
});

describe('the two statements this importer has to read', () => {
  // These two specs are what a reader saves from the real files: an IDFC FIRST
  // credit-card PDF and an HDFC-style bank account PDF. The fixtures above
  // reproduce their printed headers and rows.
  const specOf = (lines: StatementLine[]) => {
    const parsed = parseStatement(lines);
    if (!parsed.mapping) throw new Error('expected a suggested mapping');
    return mappingToSpec(parsed.mapping, detectColumns(lines));
  };
  const cardSpec = () => specOf(IDFC);
  const bankSpec = () => specOf(HDFC);

  it('saves the credit-card template and re-applies it byte for byte', () => {
    expect(cardSpec()).toEqual({
      mode: 'one',
      dateFormat: 'DD/MM/YYYY',
      columns: [
        { role: 'date', label: 'Date' },
        { role: 'name', label: 'Details' },
        { role: 'amount', label: 'Total Amount (' }
      ]
    });
    const applied = specToMapping(cardSpec(), detectColumns(IDFC));
    expect(applied.missing).toEqual([]);
    expect(applied.mapping).toMatchObject({
      mode: 'one',
      date: 'A',
      name: 'B',
      amount: 'D',
      dateFormat: 'DD/MM/YYYY'
    });
    expect(parseStatement(IDFC, applied.mapping).rows).toHaveLength(3);
  });

  it('saves the bank template with its ref, both amount columns and the balance', () => {
    expect(bankSpec()).toEqual({
      mode: 'two',
      dateFormat: 'DD/MM/YY',
      columns: [
        { role: 'date', label: 'Date' },
        { role: 'name', label: 'Narration' },
        { role: 'ref', label: 'Chq./Ref.No.' },
        { role: 'debit', label: 'Withdrawal Amt.' },
        { role: 'credit', label: 'Deposit Amt.' },
        { role: 'balance', label: 'Closing Balance' }
      ]
    });
    const applied = specToMapping(bankSpec(), detectColumns(HDFC));
    expect(applied.missing).toEqual([]);
    expect(applied.mapping).toMatchObject({ date: 'A', name: 'B', ref: 'C', debit: 'E', credit: 'F', balance: 'G' });
    expect(parseStatement(HDFC, applied.mapping).rows).toHaveLength(2);
  });

  it('never lets one template be picked for the other file', () => {
    const cardOnBank = specToMapping(cardSpec(), detectColumns(HDFC));
    const bankOnCard = specToMapping(bankSpec(), detectColumns(IDFC));
    // A template is selectable only when nothing it needs is missing; each of
    // these names exactly what the other statement does not print.
    expect(cardOnBank.missing).toEqual(['Details', 'Total Amount (']);
    expect(bankOnCard.missing).toEqual([
      'Narration',
      'Chq./Ref.No.',
      'Withdrawal Amt.',
      'Deposit Amt.',
      'Closing Balance'
    ]);
  });

  it('does not confuse the second date column for the posting date', () => {
    // "Value Dt" is printed by this bank next to Date; the row date must come
    // from the Date column, not from the value date.
    const valueDates = HDFC.map((l, i) =>
      i === 1 ? line([34, '13/04/26'], [72, 'UPI-A'], [362, '01/01/26'], [438, '50,000.00'], [591, '232,229.71']) : l
    );
    const out = parseStatement(valueDates);
    expect(out.rows[0].occurredAt).toBe('2026-04-13');
  });
});

/** HDFC as the file actually prints it: cells left of where the header sits,
 *  narration continuing below the row, and a summary block at the end. */
const BANK_SHIFTED: StatementLine[] = [
  line(
    [40, 'Date'],
    [144, 'Narration'],
    [284, 'Chq./Ref.No.'],
    [362, 'Value Dt'],
    [405, 'Withdrawal Amt.'],
    [491, 'Deposit Amt.'],
    [564, 'Closing Balance']
  ),
  line(
    [34, '13/04/25'],
    [72, 'UPI-MAHENDRA'],
    [289, '0000654106866180'],
    [362, '13/04/25'],
    [448, '251.00'],
    [595, '50,781.18']
  ),
  line([68, 'V-MAHENDRA0808199@AXL-KARB0']),
  line([72, '000962-654106866180-PAYMENT FROM PHONE']),
  line(
    [34, '14/04/25'],
    [72, 'UPI-SHAIK KHADAR'],
    [289, '0000896283944039'],
    [362, '13/04/25'],
    [448, '271.00'],
    [595, '50,510.18']
  ),
  line([68, 'BASHA-BHARATPE9Q0Q7G2X9']),
  line([40, 'STATEMENT SUMMARY : 51,032 18 848 149 5,361,501 37'])
];

describe('cells printed left of their header', () => {
  it('keeps the narration that sits beside the date, not under an empty cell', () => {
    const out = parseStatement(BANK_SHIFTED);
    expect(out.rows).toHaveLength(2);
    expect(out.rows[0].name).toContain('MAHENDRA');
    expect(out.rows[1].name).toContain('SHAIK');
    expect(out.rows[0].refNo).toBe('0000654106866180');
  });

  it('attaches a line under the row to that row, not to the next one', () => {
    const out = parseStatement(BANK_SHIFTED);
    // "V" only exists on the line under the row, so it proves the tail attached.
    expect(out.rows[0].name).toContain('MAHENDRA V');
    expect(out.rows[1].name).toContain('BASHA');
    // …and the next row's merchant is never glued onto the previous one.
    expect(out.rows[0].name).not.toContain('SHAIK');
  });

  it('drops the statement summary instead of importing it as a merchant', () => {
    const out = parseStatement(BANK_SHIFTED);
    expect(out.rows.some((r) => /STATEMENT SUMMARY/i.test(r.name))).toBe(false);
  });
});

describe('date formats', () => {
  it('reads the formats banks actually print', () => {
    expect(parseDate('23/02/2026', 'DD/MM/YYYY')).toBe('2026-02-23');
    expect(parseDate('23/02/26', 'DD/MM/YY')).toBe('2026-02-23');
    expect(parseDate('23-Feb-2026', 'DD-Mon-YYYY')).toBe('2026-02-23');
    expect(parseDate('23 Feb 2026', 'DD Mon YYYY')).toBe('2026-02-23');
    expect(parseDate('Feb 23, 2026', 'Mon DD, YYYY')).toBe('2026-02-23');
    expect(parseDate('2026-02-23', 'YYYY-MM-DD')).toBe('2026-02-23');
    expect(parseDate('31/02/2026', 'DD/MM/YYYY')).toBeNull();
  });

  it('lets a day above 12 settle the column', () => {
    expect(detectDateFormats(['23/02/2026', '24/02/2026'])).toEqual(['DD/MM/YYYY']);
  });

  it('asks when dd/mm and mm/dd both fit', () => {
    const ambiguous: StatementLine[] = [
      line([40, 'Date'], [120, 'Details'], [380, 'Amount']),
      line([34, '03/04/2026'], [120, 'UPI-A'], [400, '1,000.00 DR']),
      line([34, '05/04/2026'], [120, 'UPI-B'], [400, '250.00 DR'])
    ];
    const asked = parseStatement(ambiguous);
    expect(asked.valid).toBe(false);
    expect(asked.rows).toHaveLength(0);
    expect(asked.dateFormats).toEqual(['DD/MM/YYYY', 'MM/DD/YYYY']);
    expect(asked.problem).toMatch(/choose one/i);

    const chosen = parseStatement(ambiguous, {
      ...suggestMapping(detectColumns(ambiguous))!,
      dateFormat: 'MM/DD/YYYY'
    });
    expect(chosen.valid).toBe(true);
    expect(chosen.rows[0].occurredAt).toBe('2026-03-04');
    expect(chosen.rows[1].occurredAt).toBe('2026-05-04');
  });
});

describe('saved mappings', () => {
  const columns = detectColumns(IDFC);
  const mapping = parseStatement(IDFC).mapping!;

  it('stores roles by label so the next file matches', () => {
    const spec = mappingToSpec(mapping, columns);
    expect(spec.mode).toBe('one');
    expect(spec.dateFormat).toBe('DD/MM/YYYY');
    expect(spec.columns).toContainEqual({ role: 'date', label: 'Date' });
    expect(spec.columns).toContainEqual({ role: 'amount', label: 'Total Amount (' });

    const { mapping: reapplied, missing } = specToMapping(spec, columns);
    expect(missing).toEqual([]);
    expect(reapplied).toMatchObject({ mode: 'one', date: 'A', name: 'B', amount: 'D', balance: '' });
  });

  it('reports labels the new statement no longer prints', () => {
    const spec = mappingToSpec(mapping, columns);
    spec.columns.push({ role: 'balance', label: 'Closing Balance' });
    const { missing } = specToMapping(spec, columns);
    expect(missing).toEqual(['Closing Balance']);
  });
});
