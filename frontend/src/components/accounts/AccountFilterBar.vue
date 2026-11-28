<script setup lang="ts">
import HScroll from '@/components/HScroll.vue';
import { formatCurrency } from '@/lib/utils/format';
import { isCredit } from '@/lib/utils/accountType';

// The account strip: one chip per account, each opening that account's own page.
withDefaults(defineProps<{ accounts: any[]; bordered?: boolean; justify?: 'center' | 'start' }>(), {
  bordered: true,
  justify: 'center'
});

const emit = defineEmits<{ (e: 'open', id: string): void }>();

function accountLabel(a: any) {
  return a.nickname || a.bankName;
}
</script>

<template>
  <HScroll
    :gap="6"
    :justify="justify"
    class="flex min-h-[44px] items-center pb-1"
    :class="bordered ? 'border-b border-rule' : ''"
  >
    <slot />
    <button
      v-for="acc in accounts"
      :key="acc.id"
      type="button"
      class="flex shrink-0 items-center gap-2 rounded-control px-2.5 py-1.5 text-[12.5px] font-medium text-ink-soft transition-colors hover:bg-page-sunk/70 hover:text-ink"
      @click="emit('open', acc.id)"
    >
      <span class="h-[7px] w-[7px] rounded-full" :class="isCredit(acc.type) ? 'bg-debit' : 'bg-credit'"></span>
      {{ accountLabel(acc) }}
      <span class="num text-ink-mute">{{ formatCurrency(acc.balance ?? 0) }}</span>
    </button>
  </HScroll>
</template>
