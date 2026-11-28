// Reads a statement PDF from its own header row: the printed columns are listed,
// regex only suggests a role for each, and the reader confirms. No bank is known
// here. `pdfLines` keeps each text item's x so columns are read by position.
import * as pdfjs from 'pdfjs-dist';
import workerUrl from 'pdfjs-dist/build/pdf.worker.min.mjs?url';

pdfjs.GlobalWorkerOptions.workerSrc = workerUrl;

export interface StatementLine {
  text: string;
  items: Array<{ x: number; s: string }>;
}

export interface StatementColumn {
  key: string;
  label: string;
  x: number;
}

export type ColumnRole = 'date' | 'name' | 'ref' | 'debit' | 'credit' | 'amount' | 'type' | 'balance' | 'ignore';

/** `two` reads a Debit and a Credit column; `one` reads an Amount column and takes
 *  the direction from Type, then a marker beside the amount, then the balance delta. */
export interface ColumnMapping {
  mode: 'one' | 'two';
  date: string;
  name: string;
  ref: string;
  balance: string;
  debit?: string;
  credit?: string;
  amount?: string;
  type?: string;
  /** Absent until a format is settled. */
  dateFormat?: string;
}

export interface MappingSpec {
  mode: 'one' | 'two';
  dateFormat: string | null;
  columns: Array<{ role: Exclude<ColumnRole, 'ignore'>; label: string }>;
}

export interface StatementDocument {
  lines: StatementLine[];
  pages: number;
}

export interface ParsedTxn {
  name: string;
  amount: number;
  type: 'DEBIT' | 'CREDIT';
  occurredAt: string;
  refNo?: string;
  balanceAfter?: number;
}

export interface StatementParse {
  rows: ParsedTxn[];
  columns: StatementColumn[];
  mapping: ColumnMapping | null;
  headerless: boolean;
  /** Formats that parse every date cell; more than one means a choice is needed. */
  dateFormats: string[];
  /** The first printed cell per column key, so the mapping UI can show what is in it. */
  samples: Record<string, string>;
  opening?: number;
  closing?: number;
  credits: number;
  debits: number;
  valid: boolean;
  problem?: string;
  pages: number;
  missingRefs: number;
}

// --- dates ---------------------------------------------------------------

const MONTHS: Record<string, number> = {
  jan: 1,
  feb: 2,
  mar: 3,
  apr: 4,
  may: 5,
  jun: 6,
  jul: 7,
  aug: 8,
  sep: 9,
  sept: 9,
  oct: 10,
  nov: 11,
  dec: 12
};

interface DatePattern {
  format: string;
  match: (value: string) => { d: number; m: number; y: number } | null;
}

const month = (word: string) => MONTHS[word.trim().toLowerCase().slice(0, 4)] ?? MONTHS[word.trim().toLowerCase()] ?? 0;

const DATE_PATTERNS: DatePattern[] = [
  {
    format: 'DD/MM/YYYY',
    match: (v) => {
      const m = v.match(/^(\d{1,2})\/(\d{1,2})\/(\d{4})$/);
      return m ? { d: +m[1], m: +m[2], y: +m[3] } : null;
    }
  },
  {
    format: 'MM/DD/YYYY',
    match: (v) => {
      const m = v.match(/^(\d{1,2})\/(\d{1,2})\/(\d{4})$/);
      return m ? { d: +m[2], m: +m[1], y: +m[3] } : null;
    }
  },
  {
    format: 'DD/MM/YY',
    match: (v) => {
      const m = v.match(/^(\d{1,2})\/(\d{1,2})\/(\d{2})$/);
      return m ? { d: +m[1], m: +m[2], y: 2000 + +m[3] } : null;
    }
  },
  {
    format: 'MM/DD/YY',
    match: (v) => {
      const m = v.match(/^(\d{1,2})\/(\d{1,2})\/(\d{2})$/);
      return m ? { d: +m[2], m: +m[1], y: 2000 + +m[3] } : null;
    }
  },
  {
    format: 'DD-MM-YYYY',
    match: (v) => {
      const m = v.match(/^(\d{1,2})-(\d{1,2})-(\d{4})$/);
      return m ? { d: +m[1], m: +m[2], y: +m[3] } : null;
    }
  },
  {
    format: 'DD-MM-YY',
    match: (v) => {
      const m = v.match(/^(\d{1,2})-(\d{1,2})-(\d{2})$/);
      return m ? { d: +m[1], m: +m[2], y: 2000 + +m[3] } : null;
    }
  },
  {
    format: 'DD.MM.YYYY',
    match: (v) => {
      const m = v.match(/^(\d{1,2})\.(\d{1,2})\.(\d{4})$/);
      return m ? { d: +m[1], m: +m[2], y: +m[3] } : null;
    }
  },
  {
    format: 'YYYY-MM-DD',
    match: (v) => {
      const m = v.match(/^(\d{4})-(\d{1,2})-(\d{1,2})$/);
      return m ? { d: +m[3], m: +m[2], y: +m[1] } : null;
    }
  },
  {
    format: 'YYYY/MM/DD',
    match: (v) => {
      const m = v.match(/^(\d{4})\/(\d{1,2})\/(\d{1,2})$/);
      return m ? { d: +m[3], m: +m[2], y: +m[1] } : null;
    }
  },
  {
    format: 'DD/Mon/YYYY',
    match: (v) => {
      const m = v.match(/^(\d{1,2})\/([A-Za-z]{3,})\/(\d{4})$/);
      return m ? { d: +m[1], m: month(m[2]), y: +m[3] } : null;
    }
  },
  {
    format: 'DD-Mon-YYYY',
    match: (v) => {
      const m = v.match(/^(\d{1,2})-([A-Za-z]{3,})-(\d{4})$/);
      return m ? { d: +m[1], m: month(m[2]), y: +m[3] } : null;
    }
  },
  {
    format: 'DD Mon YYYY',
    match: (v) => {
      const m = v.match(/^(\d{1,2})\s+([A-Za-z]{3,})\s+(\d{4})$/);
      return m ? { d: +m[1], m: month(m[2]), y: +m[3] } : null;
    }
  },
  {
    format: 'Mon DD, YYYY',
    match: (v) => {
      const m = v.match(/^([A-Za-z]{3,})\s+(\d{1,2}),?\s+(\d{4})$/);
      return m ? { d: +m[2], m: month(m[1]), y: +m[3] } : null;
    }
  }
];

export const DATE_FORMATS = DATE_PATTERNS.map((p) => p.format);

const iso = (d: number, m: number, y: number): string | null => {
  if (!m || m < 1 || m > 12 || d < 1 || d > 31) return null;
  const date = new Date(y, m - 1, d);
  // Rejects 31/02 and friends: the calendar must round-trip.
  if (date.getFullYear() !== y || date.getMonth() !== m - 1 || date.getDate() !== d) return null;
  return `${y}-${String(m).padStart(2, '0')}-${String(d).padStart(2, '0')}`;
};

export function parseDate(value: string, format: string): string | null {
  const pattern = DATE_PATTERNS.find((p) => p.format === format);
  const parts = pattern?.match(value.trim());
  return parts ? iso(parts.d, parts.m, parts.y) : null;
}

export function detectDateFormats(values: string[]): string[] {
  const cells = values.map((v) => v.trim()).filter(Boolean);
  if (cells.length === 0) return [];
  return DATE_PATTERNS.filter((p) => cells.every((c) => parseDate(c, p.format) !== null)).map((p) => p.format);
}

const DATE_LIKE =
  /^(\d{1,4}[\/.\-]\d{1,2}[\/.\-]\d{2,4}|\d{1,2}[\/\-][A-Za-z]{3,}[\/\-]\d{2,4}|\d{1,2}\s+[A-Za-z]{3,}\s+\d{4}|[A-Za-z]{3,}\s+\d{1,2},?\s+\d{4})$/;

// --- columns -------------------------------------------------------------

// Two letters or more: a header fragment like "(" or "₹" is not a column.
const hasWord = (s: string) => /[A-Za-z]{2,}/.test(s);

const MERCHANT_WORD = /details|description|narration|particular/i;
const MONEY_WORD = /amount|total|withdraw|deposit|debit|credit|balance/i;

function headerLineIndex(lines: StatementLine[]): number {
  for (let i = 0; i < lines.length; i++) {
    const text = lines[i].text;
    if (!MERCHANT_WORD.test(text) || !MONEY_WORD.test(text)) continue;
    if (lines[i].items.some((it) => hasWord(it.s))) return i;
  }
  return -1;
}

const isHeaderText = (text: string) => MERCHANT_WORD.test(text) && MONEY_WORD.test(text);

/** A cell can be just the date, or the date welded to the merchant in one text item. */
function splitDate(cell: string): { date: string; rest: string } | null {
  const text = cell.trim();
  if (DATE_LIKE.test(text)) return { date: text, rest: '' };
  const token = text.split(/\s+/)[0];
  if (!token || !DATE_LIKE.test(token)) return null;
  return { date: token, rest: text.slice(token.length).trim() };
}

const NOISE =
  /^(page\s*(no)?\.?\s*:?\s*\d|date\s+(narration|details|description)|from\s*:|statement\s+(date|period)\b|card\s+number\b|your\s+transactions\b|for\s+the\s+period\b|account\s+(number|no)\b|branch\b)/i;

export function detectColumns(lines: StatementLine[]): StatementColumn[] {
  const index = headerLineIndex(lines);
  if (index < 0) return [];
  return lines[index].items
    .filter((i) => hasWord(i.s))
    .sort((a, b) => a.x - b.x)
    .map((i, n) => ({ key: String.fromCharCode(65 + n), label: i.s.trim(), x: i.x }));
}

// A hint only: every role is editable.
export function suggestMapping(columns: StatementColumn[]): ColumnMapping | null {
  if (columns.length === 0) return null;
  const pick = (re: RegExp) => columns.find((c) => re.test(c.label));
  const date = pick(/^date\b|txn\s*date|value\s*date|post\s*date/i) ?? columns[0];
  const name = pick(MERCHANT_WORD);
  const ref = pick(/chq|cheque|ref/i);
  const debit = pick(/withdraw|debit/i);
  const credit = pick(/deposit|credit/i);
  const amount = pick(/amount|total/i);
  const type = pick(/^(type|dr\s*\/?\s*cr|debit\s*\/\s*credit|cr\s*\/\s*dr)$/i);
  const balance = pick(/balance/i);
  const base = {
    date: date?.key ?? '',
    name: name?.key ?? '',
    ref: ref?.key ?? '',
    balance: balance?.key ?? ''
  };
  if (debit && credit) {
    return { ...base, mode: 'two', debit: debit.key, credit: credit.key };
  }
  const amountCol = amount ?? debit ?? credit;
  if (!amountCol) return null;
  return { ...base, mode: 'one', amount: amountCol.key, ...(type ? { type: type.key } : {}) };
}

// --- saved mappings ------------------------------------------------------

const normLabel = (s: string) =>
  s
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, ' ')
    .replace(/\s+/g, ' ')
    .trim();

const MAPPED_ROLES: Array<Exclude<ColumnRole, 'ignore'>> = [
  'date',
  'name',
  'ref',
  'debit',
  'credit',
  'amount',
  'type',
  'balance'
];

export function mappingToSpec(mapping: ColumnMapping, columns: StatementColumn[]): MappingSpec {
  const byKey = new Map(columns.map((c) => [c.key, c]));
  const out: MappingSpec['columns'] = [];
  for (const role of MAPPED_ROLES) {
    const key = mapping[role];
    const column = key ? byKey.get(key) : undefined;
    if (column) out.push({ role, label: column.label });
  }
  return { mode: mapping.mode, dateFormat: mapping.dateFormat ?? null, columns: out };
}

export function specToMapping(
  spec: MappingSpec,
  columns: StatementColumn[]
): { mapping: ColumnMapping; missing: string[] } {
  const remaining = [...columns];
  const keys: Partial<Record<Exclude<ColumnRole, 'ignore'>, string>> = {};
  const missing: string[] = [];
  for (const entry of spec.columns) {
    const wanted = normLabel(entry.label);
    const at = remaining.findIndex((c) => normLabel(c.label) === wanted);
    if (at < 0) {
      missing.push(entry.label);
      continue;
    }
    keys[entry.role] = remaining[at].key;
    remaining.splice(at, 1);
  }
  const mapping: ColumnMapping = {
    mode: spec.mode,
    date: keys.date ?? '',
    name: keys.name ?? '',
    ref: keys.ref ?? '',
    balance: keys.balance ?? '',
    ...(keys.debit ? { debit: keys.debit } : {}),
    ...(keys.credit ? { credit: keys.credit } : {}),
    ...(keys.amount ? { amount: keys.amount } : {}),
    ...(keys.type ? { type: keys.type } : {}),
    ...(spec.dateFormat ? { dateFormat: spec.dateFormat } : {})
  };
  return { mapping, missing };
}

// --- reading rows --------------------------------------------------------

const NUM_ITEM = /^(-?\d[\d,]*\.\d{2})\s*(dr|cr)?$/i;
const MARKER = /\b(dr|cr)\b/i;
const num = (v: string) => Number(v.replace(/,/g, ''));
const round = (v: number) => Math.round(v * 100) / 100;

/** The role an item at `x` belongs to: the rightmost mapped column that starts at or before it. */
function roleAt(x: number, starts: Array<[number, ColumnRole]>): ColumnRole | null {
  let hit: ColumnRole | null = null;
  for (const [start, role] of starts) {
    if (x >= start - 8) hit = role;
  }
  return hit;
}

function markerOf(text: string): 'DEBIT' | 'CREDIT' | null {
  const m = text.match(MARKER);
  if (!m) return null;
  return m[1].toLowerCase() === 'cr' ? 'CREDIT' : 'DEBIT';
}

/**
 * A line under a row is that row's narration tail when it carries no prose: a
 * UPI handle, a reference, a code. Footer sentences must never attach to a row.
 */
function isContinuation(text: string): boolean {
  const t = text.trim();
  if (!t) return false;
  if (/^-/.test(t)) return true;
  if (/^[A-Z0-9]{4,}-/.test(t)) return true;
  return !/[a-z]/.test(t) || !/\s/.test(t);
}

/**
 * Many statements close with a "STATEMENT SUMMARY" block printed on the same
 * line as the last row. Everything from that marker on is furniture, not that
 * row's narration.
 */
const SUMMARY_TAIL = /\s*\bstatement\s+summary\b[\s\S]*$/i;

function cleanName(narration: string): string {
  const n = narration.replace(/\s+/g, ' ').trim();
  const marker = n.search(/\b(UPI-|NPS-|NEFT CR-|FT-|POS\s|IMPS-|ATM|MB-|VSI|ACH|SI-|BILL|TXN)/i);
  const base = marker > 0 ? n.slice(marker) : n;
  let name = base;
  let m: RegExpMatchArray | null;
  if ((m = base.match(/^UPI-([^-]+)/))) name = m[1];
  else if ((m = base.match(/^NPS-([^-]+)/))) name = m[1];
  else if ((m = base.match(/^POS\s+\S+\s+(.+?)\s+\d{6,}/))) name = m[1];
  else if ((m = base.match(/^NEFT CR-[^-]+-(.+?)(?:-[A-Z0-9]{4,})?$/))) name = m[1];
  else if ((m = base.match(/^FT-\s*([^-]+)/))) name = m[1];
  else if ((m = base.match(/^IMPS-[^-]*-([^-]+)/))) name = m[1];
  else if ((m = base.match(/^ATM[^-]*-([^-]+)/))) name = m[1];
  name = name
    .replace(/[.@]/g, ' ')
    .replace(/\b\d{6,}\b/g, ' ')
    .replace(/\bOID[A-Z0-9]*\b/gi, ' ')
    .replace(/\s*-\s*/g, ' ')
    .replace(/\s+/g, ' ')
    .trim();
  return (name || base.slice(0, 60)).slice(0, 80);
}

function emptyParse(pages: number, problem: string, headerless = false): StatementParse {
  return {
    rows: [],
    columns: [],
    mapping: null,
    headerless,
    dateFormats: [],
    credits: 0,
    debits: 0,
    valid: false,
    problem,
    pages,
    missingRefs: 0,
    samples: {}
  };
}

export function parseStatement(lines: StatementLine[], mapping?: ColumnMapping): StatementParse {
  const headerAt = headerLineIndex(lines);
  if (headerAt < 0) {
    return emptyParse(
      1,
      'This PDF prints no column headers, so its columns cannot be mapped. Import it through the MCP server instead.',
      true
    );
  }

  const columns = detectColumns(lines);
  const active = mapping ?? suggestMapping(columns);
  const byKey = new Map(columns.map((c) => [c.key, c]));
  const at = (key?: string) => (key ? byKey.get(key) : undefined);

  if (!active || !active.date || !at(active.date)) {
    return { ...emptyParse(1, 'Choose which column holds the date.'), columns, mapping: active ?? null };
  }

  const dateCol = at(active.date)!;
  const specs: Array<[ColumnRole, number | undefined]> = [
    ['date', dateCol.x],
    ['name', at(active.name)?.x],
    ['ref', at(active.ref)?.x],
    ['balance', at(active.balance)?.x],
    ['debit', active.mode === 'two' ? at(active.debit)?.x : undefined],
    ['credit', active.mode === 'two' ? at(active.credit)?.x : undefined],
    ['amount', active.mode === 'one' ? at(active.amount)?.x : undefined],
    ['type', active.mode === 'one' ? at(active.type)?.x : undefined]
  ];
  const starts: Array<[number, ColumnRole]> = specs
    .flatMap(([role, x]) => (x === undefined ? [] : [[x, role] as [number, ColumnRole]]))
    .sort((a, b) => a[0] - b[0]);
  const columnAt = (x: number) => {
    let hit: StatementColumn | null = null;
    for (const c of columns) if (x >= c.x - 8) hit = c;
    return hit;
  };
  const samples: Record<string, string> = {};

  // Pass 1 — row starts: the item nearest the date column that reads like a date.
  const dateCells: string[] = [];
  const rowStarts: number[] = [];
  for (let i = headerAt + 1; i < lines.length; i++) {
    const line = lines[i];
    if (!line.text.trim() || line.text.startsWith('--- PAGE')) continue;
    if (NOISE.test(line.text.trim()) || isHeaderText(line.text)) continue;
    const near = nearest(line.items, dateCol.x);
    const cell = near ? splitDate(near.s) : null;
    if (cell) {
      dateCells.push(cell.date);
      rowStarts.push(i);
    }
  }

  const survivors = detectDateFormats(dateCells);
  const dateFormat =
    active.dateFormat && survivors.includes(active.dateFormat)
      ? active.dateFormat
      : survivors.length === 1
        ? survivors[0]
        : undefined;

  if (survivors.length === 0) {
    const firstBad =
      dateCells.find((c) => DATE_PATTERNS.every((p) => parseDate(c, p.format) === null)) ?? dateCells[0] ?? '';
    return {
      ...emptyParse(1, `No date format matches this column (first unread value: “${firstBad}”).`),
      columns,
      mapping: active,
      dateFormats: []
    };
  }
  if (!dateFormat) {
    return {
      ...emptyParse(1, `This column could be read as ${survivors.slice(0, 3).join(' or ')} — choose one.`),
      columns,
      mapping: active,
      dateFormats: survivors
    };
  }

  // Pass 2 — one forward walk, so the lines between rows are read as narration.
  const parsed: Array<{
    date: string;
    narration: string;
    debit: number;
    credit: number;
    balance?: number;
    amountHint?: number;
    marked?: 'DEBIT' | 'CREDIT';
    refNo: string;
  }> = [];
  const rowSet = new Set(rowStarts);
  const consumed = new Set<number>();
  let pending: string[] = [];
  let summarySeen = false;

  // Lines sitting between two rows belong either to the row above (an address, a
  // UPI handle) or to the row below (a merchant printed above its date). Only a
  // line that carries no prose can be a tail; the last line above a row is that
  // row's merchant.
  const appendTail = (candidates: string[]) => {
    const tail = candidates.filter(isContinuation).join(' ').replace(/\s+/g, ' ').trim();
    if (!tail || !parsed.length) return;
    const prevRow = parsed[parsed.length - 1];
    prevRow.narration = `${prevRow.narration} ${tail}`.replace(/\s+/g, ' ').trim();
  };

  for (let i = headerAt + 1; i < lines.length; i++) {
    if (consumed.has(i)) continue;
    const line = lines[i];
    const raw = line.text.trim();
    const hadSummary = /\bstatement\s+summary\b/i.test(raw);
    const text = raw.replace(SUMMARY_TAIL, '');
    if (hadSummary) summarySeen = true;
    if (!text || text.startsWith('--- PAGE') || NOISE.test(text) || isHeaderText(text)) {
      pending = [];
      continue;
    }
    if (!rowSet.has(i)) {
      // Everything after a statement summary is totals and disclaimers.
      if (!summarySeen) pending.push(text);
      continue;
    }

    const dateItem = nearest(line.items, dateCol.x);
    const cell = dateItem ? splitDate(dateItem.s) : null;
    const date = cell ? parseDate(cell.date, dateFormat) : null;
    if (!dateItem || !cell || !date) {
      pending = [];
      continue;
    }
    const rest = line.items.filter((it) => it !== dateItem);
    if (cell.rest) rest.push({ x: dateItem.x, s: cell.rest });
    if (!samples[dateCol.key]) samples[dateCol.key] = cell.rest || cell.date;
    for (const it of rest) {
      const column = columnAt(it.x);
      if (column && !samples[column.key] && it.s.trim()) samples[column.key] = it.s.trim();
    }

    const inline = rest
      .filter((it) => {
        const text = it.s.trim();
        if (!text || NUM_ITEM.test(text)) return false;
        const role = roleAt(it.x, starts);
        // Everything that is not a money, reference or type cell is narration —
        // including text sitting in the date column's zone, because a bank may
        // print its cells left of where the header label sits.
        if (role === 'ref' || role === 'type' || role === 'balance') return false;
        if (role === 'debit' || role === 'credit' || role === 'amount') return false;
        return true;
      })
      .map((it) => it.s.trim());
    const pendingLines = pending;
    pending = [];

    let pre = '';
    if (inline.length) {
      // The row names itself, so everything above it trails the row before.
      appendTail(pendingLines);
    } else if (pendingLines.length) {
      pre = pendingLines[pendingLines.length - 1];
      appendTail(pendingLines.slice(0, -1));
    }

    // A narration that spills onto the line under the row, e.g. `-G MANMOHAN-…`.
    const post: string[] = [];
    for (let cursor = i + 1; cursor < lines.length && !rowSet.has(cursor); cursor++) {
      const next = lines[cursor].text.trim();
      if (!next || next.startsWith('--- PAGE') || NOISE.test(next) || isHeaderText(next)) break;
      if (!next.startsWith('-') && !/^[A-Z0-9]{4,}-/.test(next)) break;
      post.push(next);
      consumed.add(cursor);
    }

    let debit = 0;
    let credit = 0;
    let balance: number | undefined;
    let amountHint: number | undefined;
    let marked: 'DEBIT' | 'CREDIT' | null = null;
    let refNo = '';

    for (const it of rest) {
      const role = roleAt(it.x, starts);
      if (role === 'ref') {
        const token = it.s.trim();
        if (/^[A-Za-z0-9]{6,}$/.test(token)) refNo = token;
        continue;
      }
      if (role === 'type') {
        marked = markerOf(it.s) ?? marked;
        continue;
      }
      const m = it.s.trim().match(NUM_ITEM);
      if (!m) continue;
      const value = num(m[1]);
      const cellMarker = m[2] ? (m[2].toLowerCase() === 'cr' ? 'CREDIT' : 'DEBIT') : markerOf(it.s);
      if (role === 'balance') balance = value;
      else if (role === 'debit') debit += Math.abs(value);
      else if (role === 'credit') credit += Math.abs(value);
      else if (role === 'amount') {
        amountHint = Math.abs(value);
        marked = cellMarker ?? marked;
      }
    }

    // A row that carries its own narration keeps it; the lines above it are then the
    // tail of the previous row (an address, a URL), not this one's merchant.
    const parts = inline.length ? [...inline, ...post] : [pre, ...post];
    const narration = parts.join(' ').replace(/\s+/g, ' ').trim();
    // No Reference column, or an empty cell: the longest digit-bearing token in the
    // narration is the reference this statement prints.
    if (!refNo) {
      const tokens = (narration.match(/\b[A-Za-z0-9]{6,}\b/g) || []).filter((t) => /\d/.test(t));
      tokens.sort((a, b) => b.length - a.length);
      refNo = tokens[0] ?? '';
    }

    parsed.push({
      date,
      narration,
      debit,
      credit,
      balance,
      amountHint,
      ...(marked ? { marked } : {}),
      refNo
    });
  }

  // Lines under the last row of a statement are its tail, not the next row's head.
  if (pending.length) appendTail(pending);

  // Pass 3 — direction and the running-balance check.
  const rows: ParsedTxn[] = [];
  let prev: number | null = null;
  let undirected = 0;

  for (const p of parsed) {
    let type: 'DEBIT' | 'CREDIT' | null = null;
    let amount = 0;

    if (p.debit > 0 && p.credit === 0) {
      type = 'DEBIT';
      amount = p.debit;
    } else if (p.credit > 0 && p.debit === 0) {
      type = 'CREDIT';
      amount = p.credit;
    } else if (p.debit > 0 || p.credit > 0) {
      type = p.credit >= p.debit ? 'CREDIT' : 'DEBIT';
      amount = Math.max(p.debit, p.credit);
    } else if (p.amountHint !== undefined) {
      amount = p.amountHint;
      if (p.marked) {
        type = p.marked;
      } else if (p.balance !== undefined && prev !== null) {
        type = p.balance >= prev ? 'CREDIT' : 'DEBIT';
        amount = Math.abs(p.balance - prev);
      } else if (p.balance !== undefined) {
        type = p.balance >= amount ? 'CREDIT' : 'DEBIT';
      }
    }

    if (!type || !amount) {
      // A dated line carrying no money is page furniture, not a failed row; only an
      // amount we could not type is worth failing the parse for.
      if (p.amountHint !== undefined) undirected++;
      continue;
    }
    rows.push({
      name: cleanName(p.narration),
      amount: round(amount),
      type,
      occurredAt: p.date,
      ...(p.refNo ? { refNo: p.refNo } : {}),
      ...(p.balance === undefined ? {} : { balanceAfter: round(p.balance) })
    });
    if (p.balance !== undefined) prev = p.balance;
  }

  const credits = round(rows.filter((r) => r.type === 'CREDIT').reduce((sum, r) => sum + r.amount, 0));
  const debits = round(rows.filter((r) => r.type === 'DEBIT').reduce((sum, r) => sum + r.amount, 0));
  const withBalance = rows.filter((r) => r.balanceAfter !== undefined);

  let problem: string | undefined;
  if (undirected > 0) {
    problem = `${undirected} ${undirected === 1 ? 'row has' : 'rows have'} no debit/credit direction: map the Type column or a Balance column.`;
  } else if (rows.length === 0) {
    problem = 'No transactions found in this PDF.';
  } else if (withBalance.length > 1) {
    let running = withBalance[0].balanceAfter as number;
    for (const t of withBalance.slice(1)) {
      const expected = round(running + (t.type === 'CREDIT' ? t.amount : -t.amount));
      if (Math.abs(expected - (t.balanceAfter as number)) > 0.01) {
        problem = `Balance breaks at ${t.occurredAt}: expected ${expected}, statement says ${t.balanceAfter}.`;
        break;
      }
      running = t.balanceAfter as number;
    }
  }

  const first = rows[0];
  const opening =
    first && first.balanceAfter !== undefined
      ? round(first.balanceAfter - (first.type === 'CREDIT' ? first.amount : -first.amount))
      : undefined;
  const closing = withBalance.length ? withBalance[withBalance.length - 1].balanceAfter : undefined;

  if (!problem && opening !== undefined && closing !== undefined) {
    if (Math.abs(round(opening + credits - debits) - closing) > 0.01) {
      problem = `Rows do not add up: opening ${opening} + credits ${credits} − debits ${debits} ≠ closing ${closing}.`;
    }
  }

  return {
    rows,
    columns,
    mapping: { ...active, dateFormat },
    headerless: false,
    dateFormats: survivors,
    opening,
    closing,
    credits,
    debits,
    valid: !problem,
    problem,
    pages: 1,
    missingRefs: rows.filter((r) => !r.refNo).length,
    samples
  };
}

function nearest(items: StatementLine['items'], x: number) {
  let best: StatementLine['items'][number] | null = null;
  let bestGap = Number.POSITIVE_INFINITY;
  for (const item of items) {
    if (!item.s.trim()) continue;
    const gap = Math.abs(item.x - x);
    if (gap < bestGap) {
      bestGap = gap;
      best = item;
    }
  }
  return best && bestGap <= 60 ? best : null;
}

// --- PDF extraction ------------------------------------------------------

async function pdfLines(file: File): Promise<{ lines: StatementLine[]; pages: number }> {
  const data = new Uint8Array(await file.arrayBuffer());
  const doc = await pdfjs.getDocument({ data, useSystemFonts: true, disableFontFace: true }).promise;
  const lines: StatementLine[] = [];

  for (let p = 1; p <= doc.numPages; p++) {
    const page = await doc.getPage(p);
    const content = await page.getTextContent();
    const byY = new Map<number, Array<{ x: number; s: string }>>();
    for (const item of content.items) {
      if (!('str' in item) || !item.str) continue;
      const y = Math.round(item.transform[5] * 2) / 2;
      const x = item.transform[4];
      if (!byY.has(y)) byY.set(y, []);
      byY.get(y)!.push({ x, s: item.str });
    }
    lines.push({ text: `--- PAGE ${p} ---`, items: [] });
    for (const [, items] of [...byY.entries()].sort((a, b) => b[0] - a[0])) {
      const sorted = items.sort((a, b) => a.x - b.x);
      const text = sorted
        .map((i) => i.s)
        .join(' ')
        .replace(/\s+/g, ' ')
        .trim();
      if (text) lines.push({ text, items: sorted });
    }
  }
  return { lines, pages: doc.numPages };
}

/** Extracts a PDF once so later column changes can re-read without reparsing the file. */
export async function readStatementDocument(file: File): Promise<StatementDocument> {
  return pdfLines(file);
}

export function parseDocument(doc: StatementDocument, mapping?: ColumnMapping): StatementParse {
  return { ...parseStatement(doc.lines, mapping), pages: doc.pages };
}

export async function readStatement(file: File, mapping?: ColumnMapping): Promise<StatementParse> {
  const doc = await readStatementDocument(file);
  return parseDocument(doc, mapping);
}
