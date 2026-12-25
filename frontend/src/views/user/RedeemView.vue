<template>
  <AppLayout>
    <div class="grid grid-cols-1 gap-5 lg:grid-cols-12">
      <!-- Left Column: Balance + Redeem Action + Code Rules -->
      <div class="space-y-5 lg:col-span-5">
        <!-- Integrated Balance & Redeem Studio Card -->
        <div class="card p-6">
          <!-- Balance Hero -->
          <div class="flex items-start justify-between gap-3">
            <div>
              <p class="text-xs font-medium text-[var(--s2-ink-2)]">{{ t('redeem.currentBalance') }}</p>
              <p class="mt-2 font-mono text-[32px] font-semibold leading-tight tracking-tight tabular-nums text-[var(--s2-ink)]">
                ${{ user?.balance?.toFixed(2) || '0.00' }}
              </p>
            </div>
            <span class="inline-flex items-center gap-1.5 rounded-full bg-[var(--s2-surface)] px-3 py-1 text-xs font-medium text-[var(--s2-ink-2)]">
              <span class="h-1.5 w-1.5 rounded-full bg-emerald-500"></span>
              <span class="font-mono tabular-nums">{{ t('redeem.concurrency') }}: {{ user?.concurrency || 0 }} {{ t('redeem.requests') }}</span>
            </span>
          </div>

          <!-- Hairline Divider -->
          <div class="my-5 border-t border-[var(--s2-hair)]"></div>

          <!-- Redeem Form -->
          <form @submit.prevent="handleRedeem" class="space-y-4">
            <div>
              <label for="code" class="mb-1.5 block text-xs font-medium text-[var(--s2-ink-2)]">
                {{ t('redeem.redeemCodeLabel') }}
              </label>
              <div class="relative">
                <div class="pointer-events-none absolute inset-y-0 left-0 flex items-center pl-3.5">
                  <Icon name="gift" size="sm" class="text-[var(--s2-ink-3)]" />
                </div>
                <input
                  id="code"
                  v-model="redeemCode"
                  type="text"
                  required
                  :placeholder="t('redeem.redeemCodePlaceholder')"
                  :disabled="submitting"
                  class="input h-11 w-full pl-10 font-mono text-sm tracking-wider"
                />
              </div>
              <p class="mt-1.5 text-xs text-[var(--s2-ink-3)]">
                {{ t('redeem.redeemCodeHint') }}
              </p>
            </div>

            <button
              type="submit"
              :disabled="!redeemCode || submitting"
              class="btn btn-primary h-11 w-full"
            >
              <svg
                v-if="submitting"
                class="-ml-1 mr-2 h-4 w-4 animate-spin"
                fill="none"
                viewBox="0 0 24 24"
              >
                <circle
                  class="opacity-25"
                  cx="12"
                  cy="12"
                  r="10"
                  stroke="currentColor"
                  stroke-width="4"
                ></circle>
                <path
                  class="opacity-75"
                  fill="currentColor"
                  d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"
                ></path>
              </svg>
              <Icon v-else name="checkCircle" size="sm" class="mr-1.5" />
              {{ submitting ? t('redeem.redeeming') : t('redeem.redeemButton') }}
            </button>
          </form>
        </div>

        <!-- Success Message -->
        <transition name="fade">
          <div v-if="redeemResult" class="card p-5">
            <div class="flex items-start gap-3.5">
              <div class="flex h-9 w-9 shrink-0 items-center justify-center rounded-xl bg-emerald-500/10 text-emerald-600 dark:text-emerald-400">
                <Icon name="checkCircle" size="sm" />
              </div>
              <div class="min-w-0 flex-1">
                <h3 class="text-sm font-semibold text-[var(--s2-ink)]">
                  {{ t('redeem.redeemSuccess') }}
                </h3>
                <p class="mt-1 text-xs text-[var(--s2-ink-2)]">{{ redeemResult.message }}</p>
                <div class="mt-3 space-y-1 rounded-xl bg-[var(--s2-surface)] px-3.5 py-2.5 text-xs text-[var(--s2-ink-2)]">
                  <p v-if="redeemResult.type === 'balance'" class="font-medium text-emerald-600 dark:text-emerald-400">
                    {{ t('redeem.added') }}: <span class="font-mono tabular-nums">${{ redeemResult.value.toFixed(2) }}</span>
                  </p>
                  <p v-else-if="redeemResult.type === 'concurrency'" class="font-medium text-[var(--s2-accent)]">
                    {{ t('redeem.added') }}: <span class="font-mono tabular-nums">{{ redeemResult.value }}</span>
                    {{ t('redeem.concurrentRequests') }}
                  </p>
                  <p v-else-if="redeemResult.type === 'subscription'" class="font-medium text-[var(--s2-accent)]">
                    {{ t('redeem.subscriptionAssigned') }}
                    <span v-if="redeemResult.group_name"> - {{ redeemResult.group_name }}</span>
                    <span v-if="redeemResult.validity_days">
                      ({{ t('redeem.subscriptionDays', { days: redeemResult.validity_days }) }})
                    </span>
                  </p>
                  <p v-if="redeemResult.new_balance !== undefined">
                    {{ t('redeem.newBalance') }}:
                    <span class="font-mono font-semibold tabular-nums text-[var(--s2-ink)]">${{ redeemResult.new_balance.toFixed(2) }}</span>
                  </p>
                  <p v-if="redeemResult.new_concurrency !== undefined">
                    {{ t('redeem.newConcurrency') }}:
                    <span class="font-mono font-semibold tabular-nums text-[var(--s2-ink)]">{{ redeemResult.new_concurrency }} {{ t('redeem.requests') }}</span>
                  </p>
                </div>
              </div>
            </div>
          </div>
        </transition>

        <!-- Error Message -->
        <transition name="fade">
          <div v-if="errorMessage" class="card p-5">
            <div class="flex items-start gap-3.5">
              <div class="flex h-9 w-9 shrink-0 items-center justify-center rounded-xl bg-rose-500/10 text-rose-600 dark:text-rose-400">
                <Icon name="exclamationCircle" size="sm" />
              </div>
              <div class="min-w-0 flex-1">
                <h3 class="text-sm font-semibold text-rose-600 dark:text-rose-400">
                  {{ t('redeem.redeemFailed') }}
                </h3>
                <p class="mt-1 text-xs leading-relaxed text-[var(--s2-ink-2)]">
                  {{ errorMessage }}
                </p>
              </div>
            </div>
          </div>
        </transition>

        <!-- Code Guide Card (Neutral Studio Surface) -->
        <div class="card p-5">
          <div class="mb-3 flex items-center gap-2 text-xs font-semibold text-[var(--s2-ink)]">
            <Icon name="infoCircle" size="sm" class="text-[var(--s2-ink-3)]" />
            <span>{{ t('redeem.aboutCodes') }}</span>
          </div>
          <ul class="space-y-2 text-xs leading-relaxed text-[var(--s2-ink-2)]">
            <li class="flex items-start gap-2">
              <span class="mt-1.5 h-1 w-1 shrink-0 rounded-full bg-[var(--s2-ink-3)]"></span>
              <span>{{ t('redeem.codeRule1') }}</span>
            </li>
            <li class="flex items-start gap-2">
              <span class="mt-1.5 h-1 w-1 shrink-0 rounded-full bg-[var(--s2-ink-3)]"></span>
              <span>{{ t('redeem.codeRule2') }}</span>
            </li>
            <li class="flex items-start gap-2">
              <span class="mt-1.5 h-1 w-1 shrink-0 rounded-full bg-[var(--s2-ink-3)]"></span>
              <span>
                {{ t('redeem.codeRule3') }}
                <span
                  v-if="contactInfo"
                  class="ml-1.5 inline-flex items-center rounded-full bg-[var(--s2-surface)] px-2.5 py-0.5 font-medium text-[var(--s2-ink)]"
                >
                  {{ contactInfo }}
                </span>
              </span>
            </li>
            <li class="flex items-start gap-2">
              <span class="mt-1.5 h-1 w-1 shrink-0 rounded-full bg-[var(--s2-ink-3)]"></span>
              <span>{{ t('redeem.codeRule4') }}</span>
            </li>
          </ul>
        </div>
      </div>

      <!-- Right Column: Recent Activity Ledger -->
      <div class="lg:col-span-7">
        <div class="card flex h-full flex-col">
          <div class="flex items-center justify-between border-b border-[var(--s2-hair)] px-6 py-4">
            <h2 class="text-[15px] font-semibold tracking-tight text-[var(--s2-ink)]">
              {{ t('redeem.recentActivity') }}
            </h2>
            <span class="rounded-full bg-[var(--s2-surface)] px-2.5 py-0.5 font-mono text-xs tabular-nums text-[var(--s2-ink-2)]">
              {{ historyTotal }}
            </span>
          </div>

          <div class="flex-1 px-6">
            <!-- Loading State -->
            <div v-if="loadingHistory" class="flex items-center justify-center py-14">
              <svg class="h-6 w-6 animate-spin text-[var(--s2-accent)]" fill="none" viewBox="0 0 24 24">
                <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
              </svg>
            </div>

            <!-- History Ledger Rows -->
            <div v-else-if="history.length > 0" class="divide-y divide-[var(--s2-hair)]">
              <div
                v-for="item in history"
                :key="item.id"
                class="flex items-center justify-between gap-4 py-3.5"
              >
                <div class="flex min-w-0 items-center gap-3.5">
                  <div class="flex h-9 w-9 shrink-0 items-center justify-center rounded-xl bg-[var(--s2-surface)] text-[var(--s2-ink-2)]">
                    <Icon v-if="isBalanceType(item.type)" name="dollar" size="sm" />
                    <Icon v-else-if="isSubscriptionType(item.type)" name="badge" size="sm" />
                    <Icon v-else name="bolt" size="sm" />
                  </div>
                  <div class="min-w-0">
                    <p class="truncate text-sm font-medium text-[var(--s2-ink)]">
                      {{ getHistoryItemTitle(item) }}
                    </p>
                    <p class="mt-0.5 font-mono text-[11px] tabular-nums text-[var(--s2-ink-3)]">
                      {{ formatDateTime(item.used_at) }}
                    </p>
                  </div>
                </div>
                <div class="shrink-0 text-right">
                  <p
                    :class="[
                      'font-mono text-sm font-semibold tabular-nums',
                      isBalanceType(item.type)
                        ? item.value >= 0
                          ? 'text-emerald-600 dark:text-emerald-400'
                          : 'text-rose-600 dark:text-rose-400'
                        : isSubscriptionType(item.type)
                          ? 'text-[var(--s2-accent)]'
                          : item.value >= 0
                            ? 'text-[var(--s2-accent)]'
                            : 'text-amber-600 dark:text-amber-400'
                    ]"
                  >
                    {{ formatHistoryValue(item) }}
                  </p>
                  <p
                    v-if="!isAdminAdjustment(item.type)"
                    class="mt-0.5 inline-block rounded-md bg-[var(--s2-fill)] px-1.5 py-0.5 font-mono text-[11px] text-[var(--s2-ink-3)]"
                  >
                    {{ item.code.slice(0, 8) }}...
                  </p>
                  <p v-else class="mt-0.5 text-[11px] text-[var(--s2-ink-3)]">
                    {{ t('redeem.adminAdjustment') }}
                  </p>
                  <p
                    v-if="item.notes"
                    class="mt-1 max-w-[200px] truncate text-[11px] italic text-[var(--s2-ink-3)]"
                    :title="item.notes"
                  >
                    {{ item.notes }}
                  </p>
                </div>
              </div>
            </div>

            <!-- Empty State -->
            <div v-else class="flex flex-col items-center justify-center py-16 text-center">
              <div class="mb-3.5 flex h-12 w-12 items-center justify-center rounded-2xl bg-[var(--s2-surface)] text-[var(--s2-ink-3)]">
                <Icon name="clock" size="md" />
              </div>
              <p class="text-xs text-[var(--s2-ink-3)]">
                {{ t('redeem.historyWillAppear') }}
              </p>
            </div>
          </div>

          <!-- Compact Ledger Footer -->
          <div class="flex flex-wrap items-center justify-between gap-3 border-t border-[var(--s2-hair)] px-6 py-3.5 text-xs text-[var(--s2-ink-2)]">
            <span class="tabular-nums">{{ t('common.total') }}: {{ historyTotal }} {{ t('pagination.results') }}</span>
            <div class="flex flex-wrap items-center gap-2.5">
              <label class="inline-flex items-center gap-1.5">
                <span>{{ t('pagination.perPage') }}</span>
                <select
                  v-model="historyPageSize"
                  class="input h-8 w-16 px-2 py-1 text-xs"
                  :disabled="loadingHistory || submitting"
                  @change="fetchHistory(1)"
                >
                  <option v-for="size in [20, 50, 100]" :key="size" :value="size">{{ size }}</option>
                </select>
              </label>
              <div class="flex items-center gap-1.5">
                <button
                  type="button"
                  class="btn btn-secondary btn-sm"
                  :disabled="loadingHistory || submitting || historyPage <= 1"
                  @click="fetchHistory(historyPage - 1)"
                >{{ t('pagination.previous') }}</button>
                <button
                  type="button"
                  class="btn btn-secondary btn-sm"
                  :disabled="loadingHistory || submitting || historyPage * historyPageSize >= historyTotal"
                  @click="fetchHistory(historyPage + 1)"
                >{{ t('pagination.next') }}</button>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAuthStore } from '@/stores/auth'
import { useAppStore } from '@/stores/app'
import { useSubscriptionStore } from '@/stores/subscriptions'
import { redeemAPI, authAPI, type RedeemHistoryItem } from '@/api'
import AppLayout from '@/components/layout/AppLayout.vue'
import Icon from '@/components/icons/Icon.vue'
import { formatDateTime } from '@/utils/format'

const { t } = useI18n()
const authStore = useAuthStore()
const appStore = useAppStore()
const subscriptionStore = useSubscriptionStore()

const user = computed(() => authStore.user)

const redeemCode = ref('')
const submitting = ref(false)
const redeemResult = ref<{
  message: string
  type: string
  value: number
  new_balance?: number
  new_concurrency?: number
  group_name?: string
  validity_days?: number
} | null>(null)
const errorMessage = ref('')

// History data
const history = ref<RedeemHistoryItem[]>([])
const loadingHistory = ref(false)
const historyPage = ref(1)
const historyPageSize = ref(20)
const historyTotal = ref(0)
let historyRequest = 0
let loadedHistoryPageSize = 20
const contactInfo = ref('')

// Helper functions for history display
const isBalanceType = (type: string) => {
  return type === 'balance' || type === 'admin_balance'
}

const isSubscriptionType = (type: string) => {
  return type === 'subscription'
}

const isAdminAdjustment = (type: string) => {
  return type === 'admin_balance' || type === 'admin_concurrency'
}

const getHistoryItemTitle = (item: RedeemHistoryItem) => {
  if (item.type === 'balance') {
    return t('redeem.balanceAddedRedeem')
  } else if (item.type === 'admin_balance') {
    return item.value >= 0 ? t('redeem.balanceAddedAdmin') : t('redeem.balanceDeductedAdmin')
  } else if (item.type === 'concurrency') {
    return t('redeem.concurrencyAddedRedeem')
  } else if (item.type === 'admin_concurrency') {
    return item.value >= 0 ? t('redeem.concurrencyAddedAdmin') : t('redeem.concurrencyReducedAdmin')
  } else if (item.type === 'subscription') {
    return t('redeem.subscriptionAssigned')
  }
  return t('common.unknown')
}

const formatHistoryValue = (item: RedeemHistoryItem) => {
  if (isBalanceType(item.type)) {
    const sign = item.value >= 0 ? '+' : ''
    return `${sign}$${item.value.toFixed(2)}`
  } else if (isSubscriptionType(item.type)) {
    // 订阅类型显示有效天数和分组名称
    const days = item.validity_days || Math.round(item.value)
    const groupName = item.group?.name || ''
    return groupName ? `${days}${t('redeem.days')} - ${groupName}` : `${days}${t('redeem.days')}`
  } else {
    const sign = item.value >= 0 ? '+' : ''
    return `${sign}${item.value} ${t('redeem.requests')}`
  }
}

const fetchHistory = async (page = 1) => {
  const request = ++historyRequest
  const pageSize = historyPageSize.value
  loadingHistory.value = true
  try {
    const result = await redeemAPI.getHistory(page, pageSize)
    if (request !== historyRequest) return
    history.value = result.items
    historyTotal.value = result.total
    historyPage.value = page
    historyPageSize.value = pageSize
    loadedHistoryPageSize = pageSize
  } catch (error) {
    if (request !== historyRequest) return
    historyPageSize.value = loadedHistoryPageSize
    appStore.showError(t('redeem.historyLoadFailed'))
    console.error('Failed to fetch history:', error)
  } finally {
    if (request === historyRequest) loadingHistory.value = false
  }
}

const handleRedeem = async () => {
  if (!redeemCode.value.trim()) {
    appStore.showError(t('redeem.pleaseEnterCode'))
    return
  }

  submitting.value = true
  errorMessage.value = ''
  redeemResult.value = null

  try {
    const result = await redeemAPI.redeem(redeemCode.value.trim())

    redeemResult.value = result

    // Refresh user data to get updated balance/concurrency
    try {
      await authStore.refreshUser()
    } catch (error) {
      console.error('Failed to refresh user after redeem:', error)
      appStore.showWarning(t('redeem.userRefreshFailed'))
    }

    // If subscription type, immediately refresh subscription status
    if (result.type === 'subscription') {
      try {
        await subscriptionStore.fetchActiveSubscriptions(true) // force refresh
      } catch (error) {
        console.error('Failed to refresh subscriptions after redeem:', error)
        appStore.showWarning(t('redeem.subscriptionRefreshFailed'))
      }
    }

    // Clear the input
    redeemCode.value = ''

    // Refresh history
    await fetchHistory()

    // Show success toast
    appStore.showSuccess(t('redeem.codeRedeemSuccess'))
  } catch (error: any) {
    errorMessage.value = error.response?.data?.detail || t('redeem.failedToRedeem')

    appStore.showError(t('redeem.redeemFailed'))
  } finally {
    submitting.value = false
  }
}

onMounted(async () => {
  fetchHistory()
  try {
    const settings = await authAPI.getPublicSettings()
    contactInfo.value = settings.contact_info || ''
  } catch (error) {
    console.error('Failed to load contact info:', error)
  }
})
</script>

<style scoped>
.fade-enter-active,
.fade-leave-active {
  transition: all 0.3s ease;
}

.fade-enter-from,
.fade-leave-to {
  opacity: 0;
  transform: translateY(-8px);
}
</style>
