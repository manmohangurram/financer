<script setup lang="ts">
import { ref, onMounted } from 'vue';
import { useRouter } from 'vue-router';
import SectionHeader from '@/components/accounts/SectionHeader.vue';
import AppFolio from '@/components/ui/AppFolio.vue';
import AppButton from '@/components/ui/AppButton.vue';
import AppEmpty from '@/components/ui/AppEmpty.vue';
import AppStamp from '@/components/ui/AppStamp.vue';
import { accounts } from '@/lib/api/client';
import { formatAmount } from '@/lib/utils/format';
import { isCredit, accountTypeIcon } from '@/lib/utils/accountType';

const router = useRouter();

const accountList = ref<any[]>([]);
const loading = ref(true);
const error = ref('');

async function loadAll() {
  loading.value = true;
  error.value = '';
  try {
    // The server owns the filter: ask for the archived set, never sift it here.
    const resp = await accounts().listAccounts({ status: 'archived' });
    accountList.value = resp.accounts || [];
  } catch (e: any) {
    error.value = e?.message || 'Failed to load archived accounts';
  }
  loading.value = false;
}

const TYPE_LABELS: Record<string, string> = {
  CURRENT: 'current',
  SAVINGS: 'savings',
  LOAN: 'loan',
  CREDIT_CARD: 'card'
};
function typeLabel(type: string): string {
  return (
    TYPE_LABELS[type] ??
    String(type || '')
      .replace(/_/g, ' ')
      .toLowerCase()
  );
}

function archivedOn(value?: string): string {
  if (!value) return '—';
  const d = new Date(value);
  if (Number.isNaN(d.getTime())) return '—';
  return d.toLocaleDateString(undefined, { day: '2-digit', month: 'short', year: 'numeric' });
}

function openAccount(accountId: string) {
  router.push(`/accounts/${accountId}`);
}

onMounted(loadAll);
</script>

<template>
  <div class="flex w-full flex-col gap-4">
    <SectionHeader
      title="Archived Accounts"
      subtitle="Retired accounts. Out of your totals and net worth, but every transaction is kept. Open one to restore or delete it."
    />

    <div v-if="error" class="rounded-card border border-debit/40 px-4 py-2.5 text-[13px] text-debit">
      {{ error }}
    </div>

    <AppFolio v-if="!loading && accountList.length" flush>
      <div
        class="flex items-center gap-3 border-b border-rule px-4 py-2.5 text-label font-medium uppercase tracking-[0.1em] text-ink-mute"
      >
        <span class="w-7"></span>
        <span class="flex-1">Account</span>
        <span class="w-[96px]">Type</span>
        <span class="w-[110px] text-right">Left at</span>
        <span class="w-[112px] text-right">Archived</span>
      </div>
      <button
        v-for="acc in accountList"
        :key="acc.id"
        type="button"
        class="flex w-full items-center gap-3 border-b border-rule-soft px-4 py-[9px] text-left transition-colors last:border-0 hover:bg-page-sunk/60"
        @click="openAccount(acc.id)"
      >
        <span
          class="flex h-7 w-7 shrink-0 items-center justify-center rounded-[8px] border border-rule bg-page-sunk text-ink-soft"
        >
          <component :is="accountTypeIcon(acc.type)" class="h-[15px] w-[15px]" stroke-width="1.7" />
        </span>
        <span class="min-w-0 flex-1">
          <span class="block truncate text-[13px] text-ink">{{ acc.nickname || acc.bankName }}</span>
          <span class="block truncate text-[11px] text-ink-mute">{{ acc.bankName }}</span>
        </span>
        <span class="w-[96px]"
          ><AppStamp :tone="isCredit(acc.type) ? 'debit' : 'neutral'">{{ typeLabel(acc.type) }}</AppStamp></span
        >
        <span class="num w-[110px] text-right text-[13px] text-ink">
          {{ isCredit(acc.type) ? '−' : '' }}{{ formatAmount(Math.abs(acc.balance ?? 0)) }}
        </span>
        <span class="num w-[112px] text-right text-[11.5px] text-ink-mute">{{ archivedOn(acc.archivedAt) }}</span>
      </button>
    </AppFolio>

    <AppFolio v-else-if="loading" flush>
      <div class="flex flex-col gap-2 p-4">
        <span v-for="i in 3" :key="i" class="block h-9 animate-pulse rounded-control bg-page-sunk" />
      </div>
    </AppFolio>

    <AppFolio v-else flush>
      <div class="px-4 py-8">
        <AppEmpty
          title="Nothing archived yet."
          hint="Open an account from the Accounts page and archive it there — its transactions stay here for good."
        >
          <template #action>
            <AppButton size="sm" @click="router.push('/accounts')">Go to Accounts</AppButton>
          </template>
        </AppEmpty>
      </div>
    </AppFolio>
  </div>
</template>
