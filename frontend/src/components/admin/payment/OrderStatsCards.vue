<template>
  <div class="card p-5">
    <div class="grid grid-cols-1 gap-5 sm:grid-cols-2 lg:grid-cols-4 lg:gap-0 lg:divide-x lg:divide-[var(--s2-hair)]">
      <!-- Today Revenue -->
      <div class="min-w-0 lg:pr-6">
        <div class="flex items-center gap-1.5 text-xs font-medium text-[var(--s2-ink-2)]">
          <Icon name="dollar" size="xs" class="text-[var(--s2-ink-3)]" />
          <span class="truncate">{{ t('payment.admin.todayRevenue') }}</span>
        </div>
        <div class="mt-2 space-y-0.5">
          <p
            v-for="[currency, amount] in sortedAmounts(stats.today_amount)"
            :key="currency"
            class="font-mono text-2xl font-semibold tracking-tight tabular-nums text-[var(--s2-accent)]"
          >
            {{ formatMoney(currency, amount) }}
          </p>
        </div>
        <p class="mt-1 text-xs tabular-nums text-[var(--s2-ink-3)]">
          {{ stats.today_count }} {{ t('payment.admin.orders') }}
        </p>
      </div>

      <!-- Total Revenue -->
      <div class="min-w-0 lg:px-6">
        <div class="flex items-center gap-1.5 text-xs font-medium text-[var(--s2-ink-2)]">
          <Icon name="creditCard" size="xs" class="text-[var(--s2-ink-3)]" />
          <span class="truncate">{{ t('payment.admin.totalRevenue') }}</span>
        </div>
        <div class="mt-2 space-y-0.5">
          <p
            v-for="[currency, amount] in sortedAmounts(stats.total_amount)"
            :key="currency"
            class="font-mono text-2xl font-semibold tracking-tight tabular-nums text-[var(--s2-ink)]"
          >
            {{ formatMoney(currency, amount) }}
          </p>
        </div>
        <p class="mt-1 text-xs tabular-nums text-[var(--s2-ink-3)]">
          {{ stats.total_count }} {{ t('payment.admin.orders') }}
        </p>
      </div>

      <!-- Today Orders -->
      <div class="min-w-0 lg:px-6">
        <div class="flex items-center gap-1.5 text-xs font-medium text-[var(--s2-ink-2)]">
          <Icon name="chart" size="xs" class="text-[var(--s2-ink-3)]" />
          <span class="truncate">{{ t('payment.admin.todayOrders') }}</span>
        </div>
        <p class="mt-2 font-mono text-2xl font-semibold tracking-tight tabular-nums text-[var(--s2-ink)]">
          {{ stats.today_count }}
        </p>
        <p class="mt-1 text-xs text-[var(--s2-ink-3)]">
          {{ t('payment.admin.orders') }}
        </p>
      </div>

      <!-- Average Amount -->
      <div class="min-w-0 lg:pl-6">
        <div class="flex items-center gap-1.5 text-xs font-medium text-[var(--s2-ink-2)]">
          <Icon name="chart" size="xs" class="text-[var(--s2-ink-3)]" />
          <span class="truncate">{{ t('payment.admin.avgAmount') }}</span>
        </div>
        <div class="mt-2 space-y-0.5">
          <p
            v-for="[currency, amount] in sortedAmounts(stats.avg_amount)"
            :key="currency"
            class="font-mono text-2xl font-semibold tracking-tight tabular-nums text-[var(--s2-ink)]"
          >
            {{ formatMoney(currency, amount) }}
          </p>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import type { CurrencyAmounts, DashboardStats } from '@/types/payment'

const { t } = useI18n()

defineProps<{
  stats: DashboardStats
}>()

function sortedAmounts(amounts: CurrencyAmounts): [string, number][] {
  return Object.entries(amounts).sort(([left], [right]) => left.localeCompare(right))
}

function formatMoney(currency: string, amount: number): string {
  return new Intl.NumberFormat(undefined, { style: 'currency', currency }).format(amount)
}
</script>
