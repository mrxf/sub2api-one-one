<template>
  <AppLayout>
    <div class="space-y-6">
      <!-- Loading State -->
      <div v-if="loading" class="flex justify-center py-12">
        <div
          class="h-8 w-8 animate-spin rounded-full border-2 border-primary-500 border-t-transparent"
        ></div>
      </div>

      <!-- Empty State -->
      <div v-else-if="subscriptions.length === 0" class="card p-12 text-center">
        <div
          class="mx-auto mb-4 flex h-16 w-16 items-center justify-center rounded-full bg-gray-100 dark:bg-dark-700"
        >
          <Icon name="creditCard" size="xl" class="text-gray-400" />
        </div>
        <h3 class="mb-2 text-lg font-semibold text-gray-900 dark:text-white">
          {{ t('userSubscriptions.noActiveSubscriptions') }}
        </h3>
        <p class="text-gray-500 dark:text-dark-400">
          {{ t('userSubscriptions.noActiveSubscriptionsDesc') }}
        </p>
      </div>

      <!-- Subscriptions Grid -->
      <div v-else class="grid gap-6 lg:grid-cols-2">
        <div
          v-for="subscription in subscriptions"
          :key="subscription.id"
          class="overflow-hidden rounded-2xl border bg-white dark:bg-dark-800"
          :class="platformBorderClass(subscription.group?.platform || '')"
        >
          <!-- Header -->
          <div
            class="flex items-center justify-between border-b border-gray-100 p-4 dark:border-dark-700"
          >
            <div class="flex items-center gap-3">
              <div :class="['h-1.5 w-1.5 shrink-0 rounded-full', platformAccentDotClass(subscription.group?.platform || '')]" />
              <div>
                <div class="flex flex-wrap items-center gap-2">
                  <h3 class="font-semibold text-gray-900 dark:text-white">
                    {{ subscription.group?.name || `Group #${subscription.group_id}` }}
                  </h3>
                  <span :class="['rounded-md border px-2 py-0.5 text-[11px] font-medium', platformBadgeClass(subscription.group?.platform || '')]">
                    {{ subscription.group?.platform === 'composite' ? t('payment.planCard.allInOnePass') : platformLabel(subscription.group?.platform || '') }}
                  </span>
                  <span
                    v-if="subscription.group?.hide_usd_quota"
                    class="rounded-md border border-primary-200 bg-primary-50 px-2 py-0.5 text-[11px] font-medium text-primary-700 dark:border-primary-800/60 dark:bg-primary-900/30 dark:text-primary-300"
                  >
                    {{ t('userSubscriptions.managedBadge') }}
                  </span>
                </div>
                <div
                  v-if="subscription.group?.platform === 'composite'"
                  class="mt-1.5 flex flex-wrap items-center gap-1"
                >
                  <span
                    v-for="fam in (subscription.included_platforms?.length ? subscription.included_platforms : ['anthropic', 'openai', 'gemini'])"
                    :key="fam"
                    class="inline-flex items-center gap-1 rounded-md px-1.5 py-0.5 text-[10px] font-semibold"
                    :class="subPlatformPillClass(fam)"
                  >
                    <span class="h-1.5 w-1.5 rounded-full" :class="platformAccentDotClass(fam)"></span>
                    {{ subPlatformDisplayLabel(fam) }}
                  </span>
                </div>
                <p v-if="subscription.group?.description" class="mt-0.5 text-xs text-gray-500 dark:text-dark-400">
                  {{ subscription.group.description }}
                </p>
                <div
                  v-if="!subscription.group?.hide_usd_quota"
                  class="mt-1 flex flex-wrap gap-x-3 gap-y-1 text-[11px] text-gray-400 dark:text-gray-500"
                >
                  <span>{{ t('payment.planCard.rate') }}: ×{{ subscription.group?.rate_multiplier ?? 1 }}</span>
                  <span v-if="subscriptionHasPeakRate(subscription)" class="text-amber-700 dark:text-amber-300">
                    {{ t('payment.planCard.peakRate') }}: {{ subscriptionPeakRateLabel(subscription) }}
                  </span>
                </div>
              </div>
            </div>
            <div class="flex items-center gap-2">
              <span
                :class="[
                  'rounded-full px-2 py-0.5 text-xs font-medium',
                  subscription.status === 'active'
                    ? 'bg-emerald-100 text-emerald-700 dark:bg-emerald-900/40 dark:text-emerald-300'
                    : subscription.status === 'expired'
                      ? 'bg-gray-100 text-gray-600 dark:bg-dark-700 dark:text-gray-400'
                      : 'bg-red-100 text-red-700 dark:bg-red-900/40 dark:text-red-300'
                ]"
              >
                {{ t(`userSubscriptions.status.${subscription.status}`) }}
              </span>
              <button
                v-if="subscription.status === 'active'"
                :class="['rounded-lg px-3 py-1.5 text-xs font-semibold text-white transition-colors', platformButtonClass(subscription.group?.platform || '')]"
                @click="router.push({ path: '/purchase', query: { tab: 'subscription', group: String(subscription.group_id) } })"
              >
                {{ t('payment.renewNow') }}
              </button>
            </div>
          </div>

          <!-- Usage Progress -->
          <div class="space-y-4 p-4">
            <!-- Expiration Info -->
            <div v-if="subscription.expires_at" class="flex items-center justify-between text-sm">
              <span class="text-gray-500 dark:text-dark-400">{{
                t('userSubscriptions.expires')
              }}</span>
              <span :class="getExpirationClass(subscription.expires_at)">
                {{ formatExpirationDate(subscription.expires_at) }}
              </span>
            </div>
            <div v-else class="flex items-center justify-between text-sm">
              <span class="text-gray-500 dark:text-dark-400">{{
                t('userSubscriptions.expires')
              }}</span>
              <span class="text-gray-700 dark:text-gray-300">{{
                t('userSubscriptions.noExpiration')
              }}</span>
            </div>

            <!-- 5-Hour Usage -->
            <div v-if="hasWindowLimit(subscription, 'five_hour')" class="space-y-2">
              <div class="flex items-center justify-between">
                <span class="text-sm font-medium text-gray-700 dark:text-gray-300">
                  {{ t('userSubscriptions.fiveHour') }}
                </span>
                <span class="text-sm tabular-nums text-gray-500 dark:text-dark-400">
                  {{ formatWindowLabel(subscription, 'five_hour') }}
                </span>
              </div>
              <div class="relative h-2 overflow-hidden rounded-full bg-gray-200 dark:bg-dark-600">
                <div
                  class="absolute inset-y-0 left-0 rounded-full transition-all duration-300"
                  :class="getWindowBarClass(subscription, 'five_hour')"
                  :style="{ width: getWindowWidth(subscription, 'five_hour') }"
                ></div>
              </div>
              <p class="text-xs text-gray-500 dark:text-dark-400">
                <template v-if="subscription.five_hour_window_start">
                  {{
                    t('userSubscriptions.resetIn', {
                      time: formatResetTime(subscription.five_hour_window_start, 5)
                    })
                  }}
                </template>
                <template v-else>
                  {{ t('userSubscriptions.fiveHourNotActive') }}
                </template>
              </p>
            </div>

            <!-- Daily Usage -->
            <div v-if="hasWindowLimit(subscription, 'daily')" class="space-y-2">
              <div class="flex items-center justify-between">
                <span class="text-sm font-medium text-gray-700 dark:text-gray-300">
                  {{ t('userSubscriptions.daily') }}
                </span>
                <span class="text-sm tabular-nums text-gray-500 dark:text-dark-400">
                  {{ formatWindowLabel(subscription, 'daily') }}
                </span>
              </div>
              <div class="relative h-2 overflow-hidden rounded-full bg-gray-200 dark:bg-dark-600">
                <div
                  class="absolute inset-y-0 left-0 rounded-full transition-all duration-300"
                  :class="getWindowBarClass(subscription, 'daily')"
                  :style="{ width: getWindowWidth(subscription, 'daily') }"
                ></div>
              </div>
              <p
                v-if="subscription.daily_window_start"
                class="text-xs text-gray-500 dark:text-dark-400"
              >
                {{ formatDailyUsageWindow(subscription) }}
              </p>
            </div>

            <!-- Weekly Usage -->
            <div v-if="hasWindowLimit(subscription, 'weekly')" class="space-y-2">
              <div class="flex items-center justify-between">
                <span class="text-sm font-medium text-gray-700 dark:text-gray-300">
                  {{ t('userSubscriptions.weekly') }}
                </span>
                <span class="text-sm tabular-nums text-gray-500 dark:text-dark-400">
                  {{ formatWindowLabel(subscription, 'weekly') }}
                </span>
              </div>
              <div class="relative h-2 overflow-hidden rounded-full bg-gray-200 dark:bg-dark-600">
                <div
                  class="absolute inset-y-0 left-0 rounded-full transition-all duration-300"
                  :class="getWindowBarClass(subscription, 'weekly')"
                  :style="{ width: getWindowWidth(subscription, 'weekly') }"
                ></div>
              </div>
              <p
                v-if="subscription.weekly_window_start"
                class="text-xs text-gray-500 dark:text-dark-400"
              >
                {{
                  t('userSubscriptions.resetIn', {
                    time: formatResetTime(subscription.weekly_window_start, 168)
                  })
                }}
              </p>
            </div>

            <!-- Monthly Usage -->
            <div v-if="hasWindowLimit(subscription, 'monthly')" class="space-y-2">
              <div class="flex items-center justify-between">
                <span class="text-sm font-medium text-gray-700 dark:text-gray-300">
                  {{ t('userSubscriptions.monthly') }}
                </span>
                <span class="text-sm tabular-nums text-gray-500 dark:text-dark-400">
                  {{ formatWindowLabel(subscription, 'monthly') }}
                </span>
              </div>
              <div class="relative h-2 overflow-hidden rounded-full bg-gray-200 dark:bg-dark-600">
                <div
                  class="absolute inset-y-0 left-0 rounded-full transition-all duration-300"
                  :class="getWindowBarClass(subscription, 'monthly')"
                  :style="{ width: getWindowWidth(subscription, 'monthly') }"
                ></div>
              </div>
              <p
                v-if="subscription.monthly_window_start"
                class="text-xs text-gray-500 dark:text-dark-400"
              >
                {{
                  t('userSubscriptions.resetIn', {
                    time: formatResetTime(subscription.monthly_window_start, 720)
                  })
                }}
              </p>
            </div>

            <!-- Platform Sub-Quota Protection Progress (Percentage-Only) -->
            <div
              v-if="subscription.platform_sub_quotas && subscription.platform_sub_quotas.length > 0"
              class="rounded-xl border border-gray-200/80 bg-gray-50/70 p-3 dark:border-dark-700 dark:bg-dark-900/40"
            >
              <div class="mb-2 flex items-center justify-between gap-2">
                <span class="text-xs font-semibold text-gray-700 dark:text-gray-200">
                  {{ t('userSubscriptions.platformSubQuotaTitle') }}
                </span>
              </div>
              <div class="space-y-2.5">
                <div
                  v-for="sq in subscription.platform_sub_quotas"
                  :key="sq.platform"
                  class="space-y-1.5"
                >
                  <div class="flex items-center justify-between text-xs">
                    <span class="inline-flex items-center gap-1.5 font-medium text-gray-700 dark:text-gray-200">
                      <span class="h-1.5 w-1.5 rounded-full" :class="platformAccentDotClass(sq.platform)"></span>
                      {{ subPlatformDisplayLabel(sq.platform) }}
                    </span>
                    <div class="flex items-center gap-2 tabular-nums text-[11px] text-gray-500 dark:text-dark-400">
                      <span v-if="sq.has_five_hour_limit">
                        5h {{ Math.round(sq.five_hour_usage_percent ?? 0) }}%
                      </span>
                      <span v-if="sq.has_weekly_limit">
                        7d {{ Math.round(sq.weekly_usage_percent ?? 0) }}%
                      </span>
                    </div>
                  </div>
                  <div class="grid grid-cols-2 gap-2">
                    <div v-if="sq.has_five_hour_limit" class="h-1.5 overflow-hidden rounded-full bg-gray-200 dark:bg-dark-700">
                      <div
                        class="h-full rounded-full transition-all duration-300"
                        :class="percentBarClass(sq.five_hour_usage_percent ?? 0)"
                        :style="{ width: `${Math.min(100, Math.max(0, sq.five_hour_usage_percent ?? 0))}%` }"
                      ></div>
                    </div>
                    <div v-if="sq.has_weekly_limit" class="h-1.5 overflow-hidden rounded-full bg-gray-200 dark:bg-dark-700">
                      <div
                        class="h-full rounded-full transition-all duration-300"
                        :class="percentBarClass(sq.weekly_usage_percent ?? 0)"
                        :style="{ width: `${Math.min(100, Math.max(0, sq.weekly_usage_percent ?? 0))}%` }"
                      ></div>
                    </div>
                  </div>
                </div>
              </div>
              <p class="mt-2 text-[11px] leading-relaxed text-gray-500 dark:text-dark-400">
                {{ t('userSubscriptions.platformSubQuotaHint') }}
              </p>
            </div>

            <!-- Multi-client seamless switching tip for All-in-One composite subscriptions -->
            <div
              v-if="subscription.group?.platform === 'composite'"
              class="rounded-xl border border-cyan-200/70 bg-cyan-50/50 px-3 py-2 text-[11px] leading-relaxed text-cyan-900 dark:border-cyan-900/50 dark:bg-cyan-950/20 dark:text-cyan-200"
            >
              {{ t('userSubscriptions.allInOneClientTip') }}
            </div>

            <!-- No limits configured - Unlimited badge -->
            <div
              v-if="isUnlimitedSubscription(subscription)"
              class="flex items-center justify-center rounded-xl bg-gradient-to-r from-emerald-50 to-teal-50 py-6 dark:from-emerald-900/20 dark:to-teal-900/20"
            >
              <div class="flex items-center gap-3">
                <span class="text-4xl text-emerald-600 dark:text-emerald-400">∞</span>
                <div>
                  <p class="text-sm font-medium text-emerald-700 dark:text-emerald-300">
                    {{ t('userSubscriptions.unlimited') }}
                  </p>
                  <p class="text-xs text-emerald-600/70 dark:text-emerald-400/70">
                    {{ t('userSubscriptions.unlimitedDesc') }}
                  </p>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import { useAppStore } from '@/stores/app'
import subscriptionsAPI from '@/api/subscriptions'
import type { UserSubscription } from '@/types'
import AppLayout from '@/components/layout/AppLayout.vue'
import Icon from '@/components/icons/Icon.vue'
import { formatDateTimeToMinute } from '@/utils/format'
import { hasPeakRate, formatPeakRateWindow, serverTimezoneLabel } from '@/utils/peak-rate'
import { platformBorderClass, platformBadgeClass, platformButtonClass, platformLabel } from '@/utils/platformColors'
import {
  getExpirationDateRelation,
  getRemainingDurationParts,
  isOneTimeDailyQuota,
  type RemainingDurationParts
} from '@/utils/subscriptionQuota'

type QuotaWindowKey = 'five_hour' | 'daily' | 'weekly' | 'monthly'

function platformAccentDotClass(p: string): string {
  switch (p) {
    case 'anthropic': return 'bg-orange-500'
    case 'openai': return 'bg-emerald-500'
    case 'antigravity': return 'bg-purple-500'
    case 'gemini': return 'bg-blue-500'
    case 'composite': return 'bg-cyan-500'
    default: return 'bg-gray-400'
  }
}

function subPlatformDisplayLabel(p: string): string {
  switch (p) {
    case 'anthropic': return 'Claude'
    case 'openai': return 'GPT'
    case 'gemini': return 'Gemini'
    default: return platformLabel(p)
  }
}

function subPlatformPillClass(p: string): string {
  switch (p) {
    case 'anthropic': return 'bg-orange-50 text-orange-700 dark:bg-orange-900/30 dark:text-orange-300'
    case 'openai': return 'bg-emerald-50 text-emerald-700 dark:bg-emerald-900/30 dark:text-emerald-300'
    case 'gemini': return 'bg-blue-50 text-blue-700 dark:bg-blue-900/30 dark:text-blue-300'
    default: return 'bg-gray-100 text-gray-700 dark:bg-dark-700 dark:text-gray-300'
  }
}

function percentBarClass(pct: number): string {
  if (pct >= 90) return 'bg-red-500'
  if (pct >= 70) return 'bg-amber-500'
  return 'bg-emerald-500'
}

const { t } = useI18n()
const router = useRouter()
const appStore = useAppStore()

const subscriptions = ref<UserSubscription[]>([])
const loading = ref(true)

function subscriptionHasPeakRate(subscription: UserSubscription): boolean {
  return hasPeakRate(subscription.group)
}

function subscriptionPeakRateLabel(subscription: UserSubscription): string {
  return formatPeakRateWindow(subscription.group, serverTimezoneLabel(appStore.cachedPublicSettings?.server_utc_offset))
}

async function loadSubscriptions() {
  try {
    loading.value = true
    subscriptions.value = await subscriptionsAPI.getMySubscriptions()
  } catch (error) {
    console.error('Failed to load subscriptions:', error)
    appStore.showError(t('userSubscriptions.failedToLoad'))
  } finally {
    loading.value = false
  }
}

function hasWindowLimit(sub: UserSubscription, win: QuotaWindowKey): boolean {
  switch (win) {
    case 'five_hour':
      return Boolean(sub.has_five_hour_limit || (sub.group?.five_hour_limit_usd ?? 0) > 0)
    case 'daily':
      return Boolean(sub.has_daily_limit || (sub.group?.daily_limit_usd ?? 0) > 0)
    case 'weekly':
      return Boolean(sub.has_weekly_limit || (sub.group?.weekly_limit_usd ?? 0) > 0)
    case 'monthly':
      return Boolean(sub.has_monthly_limit || (sub.group?.monthly_limit_usd ?? 0) > 0)
  }
}

function isUnlimitedSubscription(sub: UserSubscription): boolean {
  return (
    !hasWindowLimit(sub, 'five_hour') &&
    !hasWindowLimit(sub, 'daily') &&
    !hasWindowLimit(sub, 'weekly') &&
    !hasWindowLimit(sub, 'monthly')
  )
}

function getWindowPercentage(sub: UserSubscription, win: QuotaWindowKey): number {
  let pct: number | null | undefined
  let used: number | undefined
  let limit: number | null | undefined
  switch (win) {
    case 'five_hour':
      pct = sub.five_hour_usage_percent
      used = sub.five_hour_usage_usd
      limit = sub.group?.five_hour_limit_usd
      break
    case 'daily':
      pct = sub.daily_usage_percent
      used = sub.daily_usage_usd
      limit = sub.group?.daily_limit_usd
      break
    case 'weekly':
      pct = sub.weekly_usage_percent
      used = sub.weekly_usage_usd
      limit = sub.group?.weekly_limit_usd
      break
    case 'monthly':
      pct = sub.monthly_usage_percent
      used = sub.monthly_usage_usd
      limit = sub.group?.monthly_limit_usd
      break
  }
  if (typeof pct === 'number' && Number.isFinite(pct)) {
    return Math.min(Math.max(pct, 0), 100)
  }
  if (!limit || limit <= 0) return 0
  return Math.min(Math.max(((used || 0) / limit) * 100, 0), 100)
}

function getWindowWidth(sub: UserSubscription, win: QuotaWindowKey): string {
  return `${getWindowPercentage(sub, win)}%`
}

function getWindowBarClass(sub: UserSubscription, win: QuotaWindowKey): string {
  const percentage = getWindowPercentage(sub, win)
  if (percentage >= 90) return 'bg-red-500'
  if (percentage >= 70) return 'bg-orange-500'
  return 'bg-green-500'
}

function formatWindowLabel(sub: UserSubscription, win: QuotaWindowKey): string {
  if (sub.group?.hide_usd_quota) {
    return t('userSubscriptions.usedPercent', {
      percent: Math.round(getWindowPercentage(sub, win))
    })
  }
  let used = 0
  let limit = 0
  switch (win) {
    case 'five_hour':
      used = sub.five_hour_usage_usd || 0
      limit = sub.group?.five_hour_limit_usd || 0
      break
    case 'daily':
      used = sub.daily_usage_usd || 0
      limit = sub.group?.daily_limit_usd || 0
      break
    case 'weekly':
      used = sub.weekly_usage_usd || 0
      limit = sub.group?.weekly_limit_usd || 0
      break
    case 'monthly':
      used = sub.monthly_usage_usd || 0
      limit = sub.group?.monthly_limit_usd || 0
      break
  }
  return `$${used.toFixed(2)} / $${limit.toFixed(2)}`
}

function formatExpirationDate(expiresAt: string): string {
  const now = new Date()
  const expires = new Date(expiresAt)
  const diff = expires.getTime() - now.getTime()
  const days = Math.ceil(diff / (1000 * 60 * 60 * 24))
  const relation = getExpirationDateRelation(expires, now)

  if (relation === null) return ''

  if (relation === 'expired') {
    return t('userSubscriptions.status.expired')
  }

  const dateStr = formatDateTimeToMinute(expires)

  if (relation === 'today') {
    return `${dateStr} (${t('common.today')})`
  }
  if (relation === 'tomorrow') {
    return `${dateStr} (${t('common.tomorrow')})`
  }

  return t('userSubscriptions.daysRemaining', { days }) + ` (${dateStr})`
}

function getExpirationClass(expiresAt: string): string {
  const now = new Date()
  const expires = new Date(expiresAt)
  const diff = expires.getTime() - now.getTime()
  const days = Math.ceil(diff / (1000 * 60 * 60 * 24))

  if (diff <= 0) return 'text-red-600 dark:text-red-400 font-medium'
  if (days <= 3) return 'text-red-600 dark:text-red-400'
  if (days <= 7) return 'text-orange-600 dark:text-orange-400'
  return 'text-gray-700 dark:text-gray-300'
}

function formatDurationParts(parts: RemainingDurationParts): string {
  if (parts.days > 0) {
    return `${parts.days}d ${parts.hours}h`
  }

  if (parts.hours > 0) {
    return `${parts.hours}h ${parts.minutes}m`
  }

  return `${parts.minutes}m`
}

function formatDailyUsageWindow(subscription: UserSubscription): string {
  if (isOneTimeDailyQuota(subscription) && subscription.expires_at) {
    const parts = getRemainingDurationParts(subscription.expires_at)
    if (!parts) return t('userSubscriptions.windowNotActive')
    return t('userSubscriptions.quotaEndsIn', { time: formatDurationParts(parts) })
  }

  return t('userSubscriptions.resetIn', {
    time: formatResetTime(subscription.daily_window_start, 24)
  })
}

function formatResetTime(windowStart: string | null, windowHours: number): string {
  if (!windowStart) return t('userSubscriptions.windowNotActive')

  const start = new Date(windowStart)
  const end = new Date(start.getTime() + windowHours * 60 * 60 * 1000)
  const parts = getRemainingDurationParts(end)

  return parts ? formatDurationParts(parts) : t('userSubscriptions.windowNotActive')
}

onMounted(() => {
  loadSubscriptions()
})
</script>
