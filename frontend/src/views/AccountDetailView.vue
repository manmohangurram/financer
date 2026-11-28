<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import AppButton from '@/components/ui/AppButton.vue';
import AppMoneyBand from '@/components/ui/AppMoneyBand.vue';
import AccountFormModal from '@/components/accounts/AccountFormModal.vue';
import ConfirmDialog from '@/components/ConfirmDialog.vue';
import TransactionsPanel from '@/components/workspace/TransactionsPanel.vue';
import { accounts } from '@/lib/api/client';
import { useAccountsStore } from '@/lib/stores/accounts';
import { formatAmount, formatCurrency } from '@/lib/utils/format';
import { accountTypeIcon, accountTypeLabel, isCredit } from '@/lib/utils/accountType';
import { Archive, ArrowLeft, Pencil, Plus, RotateCcw, Trash2, Upload } from '@lucide/vue';

const route = useRoute();
const router = useRouter();
const store = useAccountsStore();
const panel = ref<InstanceType<typeof TransactionsPanel> | null>(null);

const account = ref<any>(null);
const loading = ref(true);
const error = ref('');
const showEdit = ref(false);
const confirmArchive = ref(false);
const confirmRestore = ref(false);
const confirmDelete = ref(false);

const id = computed(() => String(route.params.id ?? ''));
const isArchived = computed(() => !!account.value?.archivedAt);
const title = computed(() => account.value?.nickname || account.value?.bankName || 'Account');
const subtitle = computed(() => {
  const a = account.value;
  if (!a) return '';
  return [a.bankName, accountTypeLabel(a.type)].filter(Boolean).join(' · ');
});
const ending = computed(() => account.value?.endingNumbers || '');

function shortDate(value?: string): string {
  if (!value) return '—';
  const d = new Date(value);
  if (Number.isNaN(d.getTime())) return '—';
  return d.toLocaleDateString(undefined, { day: '2-digit', month: 'short', year: 'numeric' });
}

// One figure leads, four facts explain it: what came in, what went out, when the
// account was opened and — once retired — when it was archived.
const bandFacts = computed(() => {
  const a = account.value;
  if (!a) return [];
  const facts = [
    { label: 'In', value: formatAmount(a.totalCredit ?? 0) },
    { label: 'Out', value: formatAmount(a.totalDebit ?? 0) },
    { label: 'Opened', value: shortDate(a.createdAt) }
  ];
  if (a.archivedAt) facts.push({ label: 'Archived on', value: shortDate(a.archivedAt) });
  return facts;
});

const bandLabel = computed(() => (isCredit(account.value?.type ?? '') ? 'Owed' : 'Balance'));

async function load() {
  loading.value = true;
  error.value = '';
  try {
    account.value = await accounts().getAccount({ id: id.value });
    // The ledger below reads the selection, so point it at this account.
    store.select(id.value);
  } catch (e: any) {
    account.value = null;
    error.value = e?.message || 'Could not open this account';
  }
  loading.value = false;
}

async function archiveAccount() {
  confirmArchive.value = false;
  if (!account.value) return;
  try {
    account.value = await accounts().archiveAccount({ id: id.value });
    window.dispatchEvent(new CustomEvent('financer:accounts-changed'));
  } catch (e: any) {
    error.value = e?.message || 'Could not archive this account';
  }
}

async function restoreAccount() {
  confirmRestore.value = false;
  try {
    account.value = await accounts().restoreAccount({ id: id.value });
    window.dispatchEvent(new CustomEvent('financer:accounts-changed'));
  } catch (e: any) {
    error.value = e?.message || 'Could not restore this account';
  }
}

async function deleteAccount() {
  confirmDelete.value = false;
  try {
    await accounts().deleteAccount({ id: id.value });
    store.select(null);
    router.replace('/accounts');
  } catch (e: any) {
    error.value = e?.message || 'Could not delete this account';
  }
}

function afterSave() {
  showEdit.value = false;
  void load();
}

onMounted(load);
watch(id, load);
</script>

<template>
  <div class="flex w-full flex-col gap-4">
    <div class="flex flex-wrap items-center gap-x-3 gap-y-2">
      <div class="flex min-w-0 flex-1 items-center gap-2">
        <AppButton
          variant="icon"
          label="Back to accounts"
          class="-ml-3.5 shrink-0 md:-ml-2.5"
          @click="router.push('/accounts')"
        >
          <ArrowLeft class="h-[16px] w-[16px]" stroke-width="1.8" aria-hidden="true" />
        </AppButton>

        <span
          v-if="account"
          class="flex h-10 w-10 shrink-0 items-center justify-center rounded-[10px] border border-rule bg-page-sunk text-ink-soft"
        >
          <component
            :is="accountTypeIcon(account.type)"
            class="h-[18px] w-[18px]"
            stroke-width="1.7"
            aria-hidden="true"
          />
        </span>

        <div class="min-w-0 flex-1">
          <h1 class="m-0 truncate text-[20px] font-semibold leading-tight tracking-[-0.01em] text-ink">{{ title }}</h1>
          <p class="m-0 truncate text-[11.5px] text-ink-mute">
            {{ subtitle }}<span v-if="ending" class="hidden sm:inline"> · ····{{ ending }}</span>
          </p>
        </div>
      </div>

      <div v-if="account" class="ml-auto flex shrink-0 flex-wrap items-center justify-end gap-2">
        <template v-if="!isArchived">
          <AppButton variant="outline" @click="panel?.openImport()">
            <Upload class="h-[15px] w-[15px]" stroke-width="1.8" aria-hidden="true" />
            Import
          </AppButton>
          <AppButton variant="solid" @click="panel?.openAdd()">
            <Plus class="h-[15px] w-[15px]" stroke-width="1.8" aria-hidden="true" />
            Add
          </AppButton>
          <span class="mx-1 h-5 w-px bg-rule" aria-hidden="true"></span>
          <AppButton variant="quiet" @click="showEdit = true">
            <Pencil class="h-[15px] w-[15px]" stroke-width="1.8" aria-hidden="true" />
            Edit
          </AppButton>
          <AppButton variant="caution" @click="confirmArchive = true">
            <Archive class="h-[15px] w-[15px]" stroke-width="1.8" aria-hidden="true" />
            Archive
          </AppButton>
        </template>
        <template v-else>
          <AppButton
            variant="positive"
            size="sm"
            class="px-2.5"
            aria-label="Restore this account"
            @click="confirmRestore = true"
          >
            <RotateCcw class="h-[14px] w-[14px]" stroke-width="1.8" aria-hidden="true" />
            <span class="hidden sm:inline">Restore</span>
          </AppButton>
          <AppButton
            variant="danger"
            size="sm"
            class="px-2.5"
            aria-label="Delete this account"
            @click="confirmDelete = true"
          >
            <Trash2 class="h-[14px] w-[14px]" stroke-width="1.8" aria-hidden="true" />
            <span class="hidden sm:inline">Delete</span>
          </AppButton>
        </template>
      </div>
    </div>

    <div v-if="error" class="rounded-card border border-debit/40 px-4 py-2.5 text-[13px] text-debit">
      {{ error }}
    </div>

    <AppMoneyBand
      v-if="account"
      :label="bandLabel"
      :value="formatCurrency(account.balance ?? 0)"
      :value-tone="isCredit(account.type) && (account.balance ?? 0) !== 0 ? 'debit' : 'ink'"
      :facts="bandFacts"
    >
      <template #under>
        <p v-if="isArchived" class="mt-2 text-[12px] text-ink-mute">
          Archived — out of your totals and net worth. Its transactions are kept.
        </p>
      </template>
    </AppMoneyBand>

    <div v-if="loading" class="rounded-card border border-rule bg-page p-4">
      <div class="flex flex-col gap-2">
        <span v-for="i in 4" :key="i" class="block h-9 animate-pulse rounded-control bg-page-sunk" />
      </div>
    </div>

    <TransactionsPanel v-else-if="account" ref="panel" :readonly="isArchived" @updated="load" />

    <AccountFormModal v-if="showEdit" :account="account" @close="showEdit = false" @saved="afterSave" />

    <ConfirmDialog
      v-if="confirmArchive"
      title="Archive account"
      confirm-text="Archive"
      :message="`Archive ${title}? It leaves your totals and net worth. Its transactions stay, and you can restore or delete it from its own page at any time.`"
      @confirm="archiveAccount"
      @cancel="confirmArchive = false"
    />

    <ConfirmDialog
      v-if="confirmRestore"
      title="Restore account"
      confirm-text="Restore"
      :message="`Restore ${title}? It goes back into your totals, net worth and the sidebar.`"
      @confirm="restoreAccount"
      @cancel="confirmRestore = false"
    />

    <ConfirmDialog
      v-if="confirmDelete"
      title="Delete account"
      :message="`Delete ${title} and every transaction it holds? This can't be undone.`"
      @confirm="deleteAccount"
      @cancel="confirmDelete = false"
    />
  </div>
</template>
