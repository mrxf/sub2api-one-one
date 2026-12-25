<template>
  <AppLayout>
    <div class="space-y-5">
      <!-- Transparent Surface Toolbar with Pill Day Switcher -->
      <div class="flex items-center justify-end gap-2.5">
        <div class="inline-flex items-center rounded-full bg-[var(--s2-fill)] p-0.5">
          <button
            v-for="d in DAYS_OPTIONS"
            :key="d"
            type="button"
            class="rounded-full px-3.5 py-1 text-xs font-medium transition-all"
            :class="days === d
              ? 'bg-[var(--s2-panel)] text-[var(--s2-ink)] shadow-[var(--s2-float)]'
              : 'text-[var(--s2-ink-2)] hover:text-[var(--s2-ink)]'"
            @click="days = d"
          >
            {{ d }}{{ t('payment.admin.daySuffix') }}
          </button>
        </div>
        <button @click="loadDashboard" :disabled="loading" class="btn btn-secondary btn-sm" :title="t('common.refresh')">
          <Icon name="refresh" size="sm" :class="loading ? 'animate-spin' : ''" />
        </button>
      </div>

      <!-- Dashboard Content -->
      <div v-if="loading" class="flex items-center justify-center py-12">
        <LoadingSpinner />
      </div>
      <template v-else-if="stats">
        <OrderStatsCards :stats="stats" />
        <DailyRevenueChart :data="stats.daily_series || []" :loading="loading" />
        <div class="grid grid-cols-1 gap-5 lg:grid-cols-2">
          <!-- Payment Method Distribution -->
          <div class="card p-5">
            <h3 class="mb-4 text-[15px] font-semibold tracking-tight text-[var(--s2-ink)]">
              {{ t('payment.admin.paymentDistribution') }}
            </h3>
            <div v-if="!stats.payment_methods?.length" class="flex h-36 items-center justify-center text-sm text-[var(--s2-ink-3)]">
              {{ t('payment.admin.noData') }}
            </div>
            <div v-else class="divide-y divide-[var(--s2-hair)]">
              <div
                v-for="method in stats.payment_methods"
                :key="method.type"
                class="flex items-center justify-between gap-4 py-3 first:pt-0 last:pb-0"
              >
                <div class="flex items-center gap-2.5">
                  <span :class="['h-2 w-2 shrink-0 rounded-full', methodColor(method.type)]"></span>
                  <span class="text-sm font-medium text-[var(--s2-ink)]">{{ t('payment.methods.' + method.type, method.type) }}</span>
                </div>
                <div class="text-right">
                  <span
                    v-for="[currency, amount] in sortedAmounts(method.amount)"
                    :key="currency"
                    class="block font-mono text-sm font-semibold tabular-nums text-[var(--s2-ink)]"
                  >
                    {{ formatMoney(currency, amount) }}
                  </span>
                  <span class="font-mono text-[11px] tabular-nums text-[var(--s2-ink-3)]">
                    {{ method.count }} {{ t('payment.admin.orders') }}
                  </span>
                </div>
              </div>
            </div>
          </div>

          <!-- Top Users Leaderboard -->
          <div class="card p-5">
            <h3 class="mb-4 text-[15px] font-semibold tracking-tight text-[var(--s2-ink)]">
              {{ t('payment.admin.topUsers') }}
            </h3>
            <div v-if="!hasTopUsers(stats.top_users)" class="flex h-36 items-center justify-center text-sm text-[var(--s2-ink-3)]">
              {{ t('payment.admin.noData') }}
            </div>
            <div v-else class="space-y-4">
              <div v-for="[currency, users] in sortedTopUsers(stats.top_users)" :key="currency" class="space-y-1.5">
                <p class="font-mono text-[11px] font-semibold uppercase tracking-wider text-[var(--s2-ink-3)]">{{ currency }}</p>
                <div class="divide-y divide-[var(--s2-hair)]">
                  <div
                    v-for="(user, idx) in users"
                    :key="user.user_id"
                    class="flex items-center justify-between gap-3 py-2.5 transition-colors hover:bg-[var(--s2-fill)]/50"
                  >
                    <div class="flex min-w-0 items-center gap-3">
                      <span :class="['flex h-6 w-6 shrink-0 items-center justify-center rounded-full font-mono text-[11px] font-semibold', rankClass(idx)]">{{ idx + 1 }}</span>
                      <span class="truncate text-sm text-[var(--s2-ink)]">{{ user.email }}</span>
                    </div>
                    <span class="shrink-0 font-mono text-sm font-semibold tabular-nums text-[var(--s2-ink)]">{{ formatMoney(currency, user.amount) }}</span>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>
      </template>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { ref, watch, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'
import { adminPaymentAPI } from '@/api/admin/payment'
import { extractI18nErrorMessage } from '@/utils/apiError'
import type { CurrencyAmounts, DashboardStats, TopUserPaymentStats } from '@/types/payment'
import AppLayout from '@/components/layout/AppLayout.vue'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import Icon from '@/components/icons/Icon.vue'
import OrderStatsCards from '@/components/admin/payment/OrderStatsCards.vue'
import DailyRevenueChart from '@/components/admin/payment/DailyRevenueChart.vue'

const { t } = useI18n()
const appStore = useAppStore()

const DAYS_OPTIONS = [7, 30, 90] as const
const days = ref<number>(30)
const loading = ref(false)
const stats = ref<DashboardStats | null>(null)

function methodColor(type: string): string {
  const c: Record<string, string> = {
    alipay: 'bg-[#375EE7]', wxpay: 'bg-[#1F9B6E]',
    alipay_direct: 'bg-[#087BB4]', wxpay_direct: 'bg-[#1F9B6E]',
    stripe: 'bg-[#7363B9]',
  }
  return c[type] || 'bg-[var(--s2-ink-3)]'
}

function rankClass(idx: number): string {
  if (idx === 0) return 'bg-[var(--s2-accent-soft)] text-[var(--s2-accent)]'
  return 'bg-[var(--s2-surface)] text-[var(--s2-ink-2)]'
}

function sortedAmounts(amounts: CurrencyAmounts): [string, number][] {
  return Object.entries(amounts).sort(([left], [right]) => left.localeCompare(right))
}

function sortedTopUsers(usersByCurrency: Record<string, TopUserPaymentStats[]>): [string, TopUserPaymentStats[]][] {
  return Object.entries(usersByCurrency).sort(([left], [right]) => left.localeCompare(right))
}

function hasTopUsers(usersByCurrency: Record<string, TopUserPaymentStats[]>): boolean {
  return Object.values(usersByCurrency).some(users => users.length > 0)
}

function formatMoney(currency: string, amount: number): string {
  return new Intl.NumberFormat(undefined, { style: 'currency', currency }).format(amount)
}

async function loadDashboard() {
  loading.value = true
  try {
    const res = await adminPaymentAPI.getDashboard(days.value)
    stats.value = res.data
  } catch (err: unknown) {
    appStore.showError(extractI18nErrorMessage(err, t, 'payment.errors', t('common.error')))
  } finally {
    loading.value = false
  }
}

watch(days, () => loadDashboard())
onMounted(() => loadDashboard())
</script>
