<script setup lang="ts">
import { computed, onMounted, ref } from 'vue';
import { useRouter } from 'vue-router';
import AppButton from '@/components/ui/AppButton.vue';
import AppSteps from '@/components/ui/AppSteps.vue';
import { accounts, statementMappings, transactions, type StatementMappingDto } from '@/lib/api/client';
import { formatAmount } from '@/lib/utils/format';
import {
  readStatementDocument,
  parseDocument,
  suggestMapping,
  mappingToSpec,
  specToMapping,
  type StatementParse,
  type StatementDocument,
  type StatementColumn,
  type ColumnMapping,
  type ColumnRole,
  type MappingSpec
} from '@/lib/utils/statementPdf';
import { Check, FileText, Plus, Upload } from '@lucide/vue';

const router = useRouter();

const STEPS = ['File', 'Mapping', 'Preview'];
const step = ref(0);

const accountList = ref<any[]>([]);
const accountId = ref('');
const pickedFile = ref<File | null>(null);
const fileName = ref('');
const parsing = ref(false);
const importing = ref(false);
const checking = ref(false);
const progress = ref(0);
const error = ref('');

const doc = ref<StatementDocument | null>(null);
const parsed = ref<StatementParse | null>(null);
const mapping = ref<ColumnMapping | null>(null);
const saved = ref<StatementMappingDto[]>([]);
const route = ref<'saved' | 'new' | ''>('');
const savedId = ref('');
const newName = ref('');
const missingColumns = ref<string[]>([]);
const duplicates = ref<boolean[]>([]);
const importAll = ref(false);
const done = ref<{ rows: number; kept: string } | null>(null);

const columns = computed<StatementColumn[]>(() => parsed.value?.columns ?? []);
const dateFormats = computed(() => parsed.value?.dateFormats ?? []);
const needsDateFormat = computed(() => dateFormats.value.length > 1 && !mapping.value?.dateFormat);

const ROLE_LABELS: Record<ColumnRole, string> = {
  date: 'Date',
  name: 'Name',
  ref: 'Reference',
  debit: 'Debit',
  credit: 'Credit',
  amount: 'Amount',
  type: 'Type',
  balance: 'Balance',
  ignore: 'Not used'
};

const roleOptions = computed<Array<{ value: ColumnRole; label: string }>>(() => {
  const base: ColumnRole[] = ['date', 'name', 'ref'];
  if (mapping.value?.mode === 'one') base.push('amount', 'type');
  else base.push('debit', 'credit');
  base.push('balance', 'ignore');
  return base.map((value) => ({ value, label: ROLE_LABELS[value] }));
});

function roleOf(key: string): ColumnRole {
  const m = mapping.value;
  if (!m) return 'ignore';
  if (m.date === key) return 'date';
  if (m.name === key) return 'name';
  if (m.ref === key) return 'ref';
  if (m.balance === key) return 'balance';
  if (m.debit === key) return 'debit';
  if (m.credit === key) return 'credit';
  if (m.amount === key) return 'amount';
  if (m.type === key) return 'type';
  return 'ignore';
}

/** A saved template as the tile shows it: what it needs, and what this file lacks. */
const tiles = computed(() =>
  saved.value.map((record) => {
    const spec = record.spec as MappingSpec;
    const { missing } = specToMapping(spec, columns.value);
    const total = spec.columns?.length ?? 0;
    return {
      record,
      spec,
      missing,
      selectable: missing.length === 0 && total > 0,
      bars: Array.from({ length: total }, (_v, i) => i < total - missing.length),
      subtitle: [
        spec.mode === 'two' ? 'two amounts' : 'one amount',
        spec.dateFormat || 'date format detected on read'
      ].join(' · ')
    };
  })
);

const mappedCount = computed(() => {
  const m = mapping.value;
  if (!m) return 0;
  const keys = [m.date, m.name, m.ref, m.balance, m.debit, m.credit, m.amount, m.type];
  return keys.filter(Boolean).length;
});

const duplicateCount = computed(() => duplicates.value.filter(Boolean).length);
const rowsToImport = computed(() => {
  const rows = parsed.value?.rows.length ?? 0;
  return importAll.value ? rows : rows - duplicateCount.value;
});

const readyForPreview = computed(
  () => !!parsed.value?.valid && !!mapping.value?.date && !!mapping.value?.name && !needsDateFormat.value
);

function reparse() {
  if (!doc.value) return;
  const result = parseDocument(doc.value, mapping.value ?? undefined);
  parsed.value = result;
  duplicates.value = [];
  importAll.value = false;
  error.value = result.valid ? '' : result.problem || 'Could not read this statement.';
}

async function loadSaved() {
  try {
    const resp = await statementMappings().listStatementMappings({});
    saved.value = resp.mappings ?? [];
  } catch {
    saved.value = [];
  }
}

async function loadAccounts() {
  try {
    const resp = await accounts().listAccounts({});
    accountList.value = resp.accounts ?? [];
    if (!accountId.value) accountId.value = accountList.value[0]?.id ?? '';
  } catch (e: any) {
    error.value = e?.message || 'Could not load accounts.';
  }
}

/** A template is only ever chosen for a file it fully fits; otherwise the guess. */
function autoPick() {
  const fit = tiles.value.find((t) => t.selectable);
  if (fit) pickSaved(fit.record);
  else chooseNew();
}

function pickSaved(record: StatementMappingDto) {
  const { mapping: next, missing } = specToMapping(record.spec as MappingSpec, columns.value);
  if (missing.length) return;
  savedId.value = record.id;
  newName.value = '';
  missingColumns.value = [];
  route.value = 'saved';
  mapping.value = next;
  reparse();
}

function chooseNew() {
  savedId.value = '';
  route.value = 'new';
  missingColumns.value = [];
  const detected = suggestMapping(columns.value);
  if (detected) mapping.value = { ...detected, ...(mapping.value?.dateFormat ? {} : {}) };
  reparse();
}

async function parsePicked() {
  if (!pickedFile.value) return;
  error.value = '';
  parsing.value = true;
  done.value = null;
  try {
    doc.value = await readStatementDocument(pickedFile.value);
    const result = parseDocument(doc.value);
    parsed.value = result;
    mapping.value = result.mapping;
    missingColumns.value = [];
    await loadSaved();
    if (!result.valid) {
      error.value = result.problem || 'Could not read this statement.';
      step.value = 0;
    } else {
      autoPick();
      step.value = 1;
    }
  } catch (e: any) {
    error.value = e?.message || 'Could not read this PDF.';
    parsed.value = null;
    doc.value = null;
    mapping.value = null;
  }
  parsing.value = false;
}

async function onFile(event: Event) {
  const input = event.target as HTMLInputElement;
  const next = input.files?.[0];
  input.value = '';
  if (!next) return;
  pickedFile.value = next;
  fileName.value = next.name;
  parsed.value = null;
  doc.value = null;
  mapping.value = null;
  savedId.value = '';
  route.value = '';
  await parsePicked();
}

function onDrop(event: DragEvent) {
  const file = event.dataTransfer?.files?.[0];
  if (!file) return;
  pickedFile.value = file;
  fileName.value = file.name;
  parsed.value = null;
  doc.value = null;
  mapping.value = null;
  savedId.value = '';
  route.value = '';
  void parsePicked();
}

function setRole(key: string, value: string) {
  const m = mapping.value;
  if (!m) return;
  const role = value as ColumnRole;
  const next: ColumnMapping = { ...m };
  if (role === 'ignore') {
    if (next.date === key && next.name !== key) {
      // the date column is the one thing that cannot be switched off
      return;
    }
    if (next.name === key) next.name = '';
    if (next.ref === key) next.ref = '';
    if (next.debit === key) next.debit = undefined;
    if (next.credit === key) next.credit = undefined;
    if (next.amount === key) next.amount = undefined;
    if (next.type === key) next.type = undefined;
    if (next.balance === key) next.balance = '';
  } else if (role === 'debit' || role === 'credit') {
    next.mode = 'two';
    next[role] = key;
    next.amount = undefined;
    next.type = undefined;
  } else if (role === 'amount') {
    next.mode = 'one';
    next.amount = key;
    next.debit = undefined;
    next.credit = undefined;
  } else if (role === 'type') {
    next.mode = 'one';
    next.type = key;
    next.debit = undefined;
    next.credit = undefined;
  } else {
    next[role] = key;
  }
  mapping.value = next;
  reparse();
}

function setMode(mode: 'one' | 'two') {
  const m = mapping.value;
  if (!m || m.mode === mode) return;
  const next: ColumnMapping = { ...m };
  if (mode === 'two') {
    const used = new Set([next.date, next.name, next.ref, next.balance].filter(Boolean));
    const free = columns.value.find((c) => !used.has(c.key) && !/balance/i.test(c.label));
    next.mode = 'two';
    next.debit = next.amount ?? next.debit;
    next.credit = next.credit ?? free?.key ?? next.amount;
    next.amount = undefined;
    next.type = undefined;
  } else {
    next.mode = 'one';
    next.amount = next.debit ?? next.amount ?? next.credit;
    next.debit = undefined;
    next.credit = undefined;
  }
  mapping.value = next;
  reparse();
}

function setDateFormat(value: string) {
  if (!mapping.value) return;
  mapping.value = { ...mapping.value, dateFormat: value };
  reparse();
}

async function checkDuplicates() {
  if (!parsed.value?.rows.length) return;
  checking.value = true;
  error.value = '';
  try {
    const flags: boolean[] = [];
    const rows = parsed.value.rows;
    for (let i = 0; i < rows.length; i += 500) {
      const slice = rows.slice(i, i + 500).map((r) => ({
        name: r.name,
        amount: r.amount,
        type: r.type,
        occurredAt: r.occurredAt,
        refNo: r.refNo || undefined,
        accountId: accountId.value
      }));
      const out = await transactions().findDuplicates({ transactions: slice });
      flags.push(...(out.duplicates || []));
    }
    duplicates.value = flags;
  } catch (e: any) {
    duplicates.value = [];
    error.value = e?.message || 'Could not check for duplicates.';
  }
  checking.value = false;
}

function goToMapping() {
  if (!parsed.value?.valid) return;
  error.value = '';
  step.value = 1;
}

/** The step bar goes back through what has been read; forward is the footer's job. */
function onStepSelect(index: number) {
  if (index < step.value) step.value = index;
}

async function goToPreview() {
  if (!readyForPreview.value) return;
  error.value = '';
  step.value = 2;
  await checkDuplicates();
}

async function importRows() {
  if (!parsed.value?.valid || !canImport.value) return;
  importing.value = true;
  error.value = '';
  progress.value = 0;
  const rows = importAll.value ? parsed.value.rows : parsed.value.rows.filter((_r, i) => !duplicates.value[i]);
  try {
    for (let i = 0; i < rows.length; i += 100) {
      const slice = rows.slice(i, i + 100).map((r) => ({
        id: crypto.randomUUID(),
        name: r.name,
        amount: r.amount,
        type: r.type,
        occurredAt: r.occurredAt,
        refNo: r.refNo || undefined,
        accountId: accountId.value
      }));
      await transactions().createTransactions({ transactions: slice });
      progress.value = Math.min(rows.length, i + slice.length);
    }

    // The template is written here, on import — never before.
    let kept = '';
    const name = newName.value.trim();
    if (route.value === 'new' && name && mapping.value) {
      await statementMappings().saveStatementMapping({
        name,
        spec: mappingToSpec(mapping.value, columns.value)
      });
      kept = name;
    }

    window.dispatchEvent(new CustomEvent('financer:accounts-changed'));
    done.value = { rows: rows.length, kept };
  } catch (e: any) {
    error.value = e?.message || 'Import failed part-way; check the account and retry.';
  }
  importing.value = false;
}

const canImport = computed(() => !!accountId.value && !importing.value && !checking.value && rowsToImport.value > 0);

function reset() {
  step.value = 0;
  pickedFile.value = null;
  fileName.value = '';
  doc.value = null;
  parsed.value = null;
  mapping.value = null;
  savedId.value = '';
  newName.value = '';
  route.value = '';
  duplicates.value = [];
  importAll.value = false;
  error.value = '';
  done.value = null;
  progress.value = 0;
}

onMounted(async () => {
  await Promise.all([loadAccounts(), loadSaved()]);
});
</script>

<template>
  <div class="mx-auto flex w-full max-w-[560px] flex-col">
    <div
      class="flex h-[min(560px,calc(100dvh-190px))] min-h-[440px] flex-col overflow-hidden rounded-card border border-rule bg-page"
    >
      <div class="flex items-center gap-3 border-b border-rule px-4 py-3">
        <h1 class="m-0 text-[14px] font-semibold text-ink">Import a statement</h1>
        <span v-if="parsed" class="text-[11.5px] text-ink-mute">
          {{ columns.length }} columns · {{ parsed.rows.length }} rows
        </span>
        <AppButton variant="quiet" size="sm" class="ml-auto" @click="router.push('/accounts')">Close</AppButton>
      </div>

      <div class="px-4 pt-3">
        <AppSteps :steps="STEPS" :current="step" @select="onStepSelect" />
      </div>

      <div class="flex min-h-0 flex-1 flex-col gap-3 overflow-y-auto px-4 py-3">
        <p
          v-if="error"
          role="alert"
          class="m-0 shrink-0 rounded-control border border-debit/30 bg-debit/5 px-3 py-2 text-[12.5px] text-debit"
        >
          {{ error }}
        </p>

        <!-- ── File ─────────────────────────────────────────────── -->
        <template v-if="step === 0">
          <label
            class="flex cursor-pointer flex-col items-center justify-center gap-2 rounded-card border border-dashed border-rule-strong bg-page-sunk/40 px-4 py-8 text-center transition-colors hover:border-accent/50 hover:bg-accent/5"
            @dragover.prevent
            @drop.prevent="onDrop"
          >
            <Upload class="h-5 w-5 text-ink-mute" stroke-width="1.6" aria-hidden="true" />
            <span class="text-[13px] text-ink">{{ fileName || 'Choose a statement PDF' }}</span>
            <span class="text-[11.5px] text-ink-mute">
              {{ parsing ? 'Reading the header…' : 'PDF only · drop it here or click' }}
            </span>
            <input type="file" accept="application/pdf" class="sr-only" @change="onFile" />
          </label>

          <div v-if="parsed?.valid" class="flex flex-col gap-2">
            <div class="text-label font-medium uppercase tracking-[0.1em] text-ink-mute">Columns printed</div>
            <div class="flex flex-wrap gap-1.5">
              <span
                v-for="c in columns"
                :key="c.key"
                class="rounded-control border border-rule bg-page-sunk px-2 py-0.5 text-[11.5px] text-ink-soft"
              >
                <span class="font-mono text-[10px] text-ink-faint">{{ c.key }}</span> {{ c.label }}
              </span>
            </div>
            <div class="text-[11.5px] text-ink-mute">
              {{ parsed.rows.length }} rows read · {{ dateFormats.join(' or ') || 'no dates' }}
            </div>
          </div>
        </template>

        <!-- ── Mapping ──────────────────────────────────────────── -->
        <template v-else-if="step === 1">
          <div class="text-label font-medium uppercase tracking-[0.1em] text-ink-mute">Read with</div>

          <div class="flex flex-col gap-1.5">
            <button
              v-for="t in tiles"
              :key="t.record.id"
              type="button"
              :disabled="!t.selectable"
              class="flex w-full items-center gap-3 rounded-control border px-3 py-2 text-left transition-colors"
              :class="[
                route === 'saved' && savedId === t.record.id
                  ? 'border-accent/50 bg-accent/10'
                  : 'border-rule bg-page hover:bg-page-sunk/70',
                t.selectable ? '' : 'cursor-not-allowed border-dashed opacity-50'
              ]"
              @click="pickSaved(t.record)"
            >
              <span class="min-w-0 flex-1">
                <span
                  class="block truncate text-[13px]"
                  :class="route === 'saved' && savedId === t.record.id ? 'text-accent' : 'text-ink'"
                >
                  {{ t.record.name }}
                </span>
                <span class="block truncate text-[11px] text-ink-mute">
                  {{ t.selectable ? t.subtitle : `needs ${t.missing.join(', ')}` }}
                </span>
              </span>
              <span class="flex shrink-0 items-center gap-0.5" aria-hidden="true">
                <span
                  v-for="(filled, i) in t.bars"
                  :key="i"
                  class="h-1 w-2.5 rounded-full"
                  :class="filled ? 'bg-accent' : 'bg-debit/60'"
                ></span>
              </span>
            </button>

            <div
              v-if="route !== 'new'"
              class="flex items-center gap-2.5 rounded-control border border-dashed border-rule-strong px-3 py-2"
            >
              <button type="button" class="flex min-w-0 flex-1 items-center gap-2 text-left" @click="chooseNew">
                <Plus class="h-3.5 w-3.5 shrink-0 text-ink-mute" aria-hidden="true" />
                <span class="text-[13px] text-ink-soft">New mapping</span>
              </button>
              <span class="shrink-0 text-[11px] text-ink-mute">from the detected guess</span>
            </div>
            <div
              v-else
              class="flex items-center gap-2.5 rounded-control border border-accent/50 bg-accent/10 px-3 py-2"
            >
              <Plus class="h-3.5 w-3.5 shrink-0 text-accent" aria-hidden="true" />
              <input
                v-model="newName"
                type="text"
                maxlength="80"
                aria-label="Name for this mapping"
                placeholder="Name this mapping"
                class="h-8 min-w-0 flex-1 rounded-control border border-rule bg-page px-2 text-[12.5px] text-ink placeholder:text-ink-faint focus:border-accent focus:outline-none"
              />
              <span class="shrink-0 text-[11px] text-ink-mute">saved on import</span>
            </div>
          </div>

          <div class="flex items-center gap-2 border-t border-rule pt-2.5">
            <span class="text-label font-medium uppercase tracking-[0.1em] text-ink-mute">Columns</span>
            <span class="ml-auto text-label font-medium uppercase tracking-[0.1em] text-ink-mute">
              {{ mappedCount }} of {{ columns.length }} mapped
            </span>
          </div>
          <div class="flex flex-col">
            <div
              v-for="c in columns"
              :key="c.key"
              class="flex items-center gap-3 border-b border-rule-soft py-1.5 last:border-0"
            >
              <span class="w-3 shrink-0 font-mono text-[10px] text-ink-faint">{{ c.key }}</span>
              <span class="min-w-0 flex-1 truncate text-[12.5px] text-ink">{{ c.label }}</span>
              <select
                :value="roleOf(c.key)"
                :aria-label="`Role for column ${c.label}`"
                class="h-7 shrink-0 rounded-control border px-1.5 text-[11.5px] focus:outline-none"
                :class="
                  roleOf(c.key) === 'ignore'
                    ? 'border-dashed border-rule-strong bg-transparent text-ink-mute'
                    : 'border-accent/40 bg-accent/10 text-accent'
                "
                @change="setRole(c.key, ($event.target as HTMLSelectElement).value)"
              >
                <option v-for="o in roleOptions" :key="o.value" :value="o.value">{{ o.label }}</option>
              </select>
            </div>
          </div>

          <div class="flex flex-wrap items-center gap-2 border-t border-rule pt-2.5">
            <span class="text-label font-medium uppercase tracking-[0.1em] text-ink-mute">Amount</span>
            <div class="flex overflow-hidden rounded-control border border-rule bg-page-sunk p-0.5">
              <button
                type="button"
                class="rounded-[4px] px-2 py-0.5 text-[11px] transition-colors"
                :class="mapping?.mode === 'two' ? 'bg-page text-ink' : 'text-ink-mute'"
                @click="setMode('two')"
              >
                2 columns
              </button>
              <button
                type="button"
                class="rounded-[4px] px-2 py-0.5 text-[11px] transition-colors"
                :class="mapping?.mode === 'one' ? 'bg-page text-ink' : 'text-ink-mute'"
                @click="setMode('one')"
              >
                1 column + type
              </button>
            </div>

            <span class="text-label font-medium uppercase tracking-[0.1em] text-ink-mute">Dates</span>
            <select
              v-if="needsDateFormat"
              :value="mapping?.dateFormat ?? ''"
              aria-label="Date format"
              class="h-7 rounded-control border border-debit/40 bg-debit/5 px-1.5 text-[11.5px] text-debit focus:outline-none"
              @change="setDateFormat(($event.target as HTMLSelectElement).value)"
            >
              <option value="">Choose a format…</option>
              <option v-for="f in dateFormats" :key="f" :value="f">{{ f }}</option>
            </select>
            <span
              v-else
              class="rounded-control border border-rule bg-page-sunk px-2 py-0.5 text-[11.5px] text-ink-soft"
            >
              {{ mapping?.dateFormat || dateFormats[0] || '—' }}
            </span>
          </div>
        </template>

        <!-- ── Preview ──────────────────────────────────────────── -->
        <template v-else>
          <div v-if="done" class="flex flex-col items-center gap-3 py-8 text-center">
            <Check class="h-6 w-6 text-credit" stroke-width="2" aria-hidden="true" />
            <p class="m-0 text-[14px] text-ink">{{ done.rows }} entries imported</p>
            <p v-if="done.kept" class="m-0 text-[12px] text-ink-mute">“{{ done.kept }}” saved for next time.</p>
            <div class="flex gap-2">
              <AppButton size="sm" @click="reset">Import another</AppButton>
              <AppButton variant="outline" size="sm" @click="router.push('/accounts')">Go to accounts</AppButton>
            </div>
          </div>

          <template v-else>
            <div class="flex items-center gap-2">
              <span class="text-label font-medium uppercase tracking-[0.1em] text-ink-mute">Import into</span>
              <select
                v-model="accountId"
                aria-label="Account to import into"
                class="h-7 min-w-0 flex-1 rounded-control border border-rule bg-page-sunk px-2 text-[12px] text-ink focus:border-accent focus:outline-none"
              >
                <option v-for="acc in accountList" :key="acc.id" :value="acc.id">
                  {{ acc.nickname || acc.bankName }}
                </option>
              </select>
            </div>

            <div class="flex items-center gap-2 border-b border-rule pb-1">
              <span class="flex-1 text-label font-medium uppercase tracking-[0.1em] text-ink-mute">Date</span>
              <span class="flex-1 text-label font-medium uppercase tracking-[0.1em] text-ink-mute">Name</span>
              <span class="w-20 text-right text-label font-medium uppercase tracking-[0.1em] text-ink-mute"
                >Amount</span
              >
            </div>
            <div class="flex min-h-0 flex-1 flex-col overflow-y-auto">
              <div
                v-for="(r, i) in parsed?.rows ?? []"
                :key="i"
                class="flex items-center gap-2 border-b border-rule-soft py-1 text-[11.5px] last:border-0"
                :class="duplicates[i] ? 'opacity-50' : ''"
              >
                <span class="num w-[74px] shrink-0 text-ink-mute">{{ r.occurredAt }}</span>
                <span class="min-w-0 flex-1 truncate" :class="duplicates[i] ? 'line-through' : 'text-ink'">
                  {{ r.name || '—' }}
                </span>
                <span class="w-20 shrink-0 text-right">
                  <span class="num" :class="r.type === 'CREDIT' ? 'text-credit' : 'text-debit'">
                    {{ r.type === 'CREDIT' ? '+' : '−' }}{{ formatAmount(r.amount) }}
                  </span>
                  <span v-if="duplicates[i]" class="ml-1 text-[10px] text-ink-faint">dup</span>
                </span>
              </div>
            </div>

            <div class="flex shrink-0 flex-wrap items-center gap-x-3 gap-y-1 border-t border-rule pt-2 text-[11.5px]">
              <span class="num text-ink-soft">{{ parsed?.rows.length ?? 0 }} rows</span>
              <span class="num text-ink-mute">debits {{ formatAmount(parsed?.debits ?? 0) }}</span>
              <span class="num text-ink-mute">credits {{ formatAmount(parsed?.credits ?? 0) }}</span>
              <label v-if="duplicateCount" class="ml-auto flex items-center gap-1.5 text-ink-mute">
                <input v-model="importAll" type="checkbox" class="checkbox checkbox-xs" />
                include {{ duplicateCount }} duplicate{{ duplicateCount === 1 ? '' : 's' }}
              </label>
            </div>

            <p v-if="importing" class="m-0 text-[11.5px] text-ink-mute">
              Importing {{ progress }} of {{ rowsToImport }}…
            </p>
            <p v-else-if="checking" class="m-0 text-[11.5px] text-ink-mute">Checking for duplicates…</p>
          </template>
        </template>
      </div>

      <div class="flex shrink-0 items-center gap-2 border-t border-rule bg-page-sunk px-4 py-2.5">
        <AppButton v-if="step > 0 && !done" variant="outline" size="sm" @click="step -= 1">Back</AppButton>
        <template v-if="!done">
          <AppButton
            v-if="step === 0"
            id="import-next"
            class="ml-auto"
            size="sm"
            :disabled="!parsed?.valid"
            @click="goToMapping"
          >
            Continue
          </AppButton>
          <AppButton
            v-else-if="step === 1"
            id="import-next"
            class="ml-auto"
            size="sm"
            :disabled="!readyForPreview"
            @click="goToPreview"
          >
            Preview {{ parsed?.rows.length ?? 0 }} rows
          </AppButton>
          <AppButton v-else id="import-next" class="ml-auto" size="sm" :disabled="!canImport" @click="importRows">
            {{ importing ? 'Importing…' : `Import ${rowsToImport} rows` }}
          </AppButton>
        </template>
        <span v-if="step === 0 && !parsed?.valid" class="ml-auto flex items-center gap-1.5 text-[11px] text-ink-mute">
          <FileText class="h-3.5 w-3.5" aria-hidden="true" /> A header row is required
        </span>
      </div>
    </div>
  </div>
</template>
