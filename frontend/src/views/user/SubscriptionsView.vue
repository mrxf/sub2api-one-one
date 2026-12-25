<template>
  <AppLayout>
    <div class="space-y-5">
      <!-- Loading State -->
      <div v-if="loading" class="flex justify-center py-14">
        <div
          class="h-7 w-7 animate-spin rounded-full border-2 border-[var(--s2-accent)] border-t-transparent"
        ></div>
      </div>

      <!-- Empty State -->
      <div v-else-if="subscriptions.length === 0" class="card p-14 text-center">
        <div
          class="mx-auto mb-4 flex h-14 w-14 items-center justify-center rounded-2xl bg-[var(--s2-surface)] text-[var(--s2-ink-3)]"
        >
          <Icon name="creditCard" size="lg" />
        </div>
        <h3 class="text-base font-semibold tracking-tight text-[var(--s2-ink)]">
          {{ t('userSubscriptions.noActiveSubscriptions') }}
        </h3>
        <p class="mx-auto mt-1.5 max-w-sm text-xs leading-relaxed text-[var(--s2-ink-3)]">
          {{ t('userSubscriptions.noActiveSubscriptionsDesc') }}
        </p>
      </div>

      <!-- Subscriptions Grid -->
      <div v-else class="grid gap-5 lg:grid-cols-2">
        <div
          v-for="subscription in subscriptions"
          :key="subscription.id"
          class="card flex flex-col overflow-hidden"
        >
          <!-- Card Header -->
          <div class="flex flex-wrap items-start justify-between gap-3 border-b border-[var(--s2-hair)] px-6 py-5">
            <div class="min-w-0 flex-1">
              <div class="flex flex-wrap items-center gap-2">
                <span :class="['h-2 w-2 shrink-0 rounded-full', platformAccentDotClass(subscription.group?.platform || '')]" />
                <h3 class="truncate text-base font-semibold tracking-tight text-[var(--s2-ink)]">
                  {{ subscription.group?.name || `Group #${subscription.group_id}` }}
                </h3>
                <span class="rounded-full bg-[var(--s2-surface)] px-2.5 py-0.5 text-[11px] font-medium text-[var(--s2-ink-2)]">
                  {{ subscription.group?.platform === 'composite' ? t('payment.planCard.allInOnePass') : platformLabel(subscription.group?.platform || '') }}
                </span>
                <span
                  v-if="subscription.group?.hide_usd_quota"
                  class="rounded-full bg-[var(--s2-accent-soft)] px-2.5 py-0.5 text-[11px] font-medium text-[var(--s2-accent)]"
                >
                  {{ t('userSubscriptions.managedBadge') }}
                </span>
              </div>

              <!-- Composite Sub-Platforms -->
              <div
                v-if="subscription.group?.platform === 'composite'"
                class="mt-2 flex flex-wrap items-center gap-1.5"
              >
                <span
                  v-for="fam in (subscription.included_platforms?.length ? subscription.included_platforms : ['anthropic', 'openai', 'gemini'])"
                  :key="fam"
                  class="inline-flex items-center gap-1.5 rounded-full bg-[var(--s2-surface)] px-2.5 py-0.5 text-[10px] font-medium text-[var(--s2-ink-2)]"
                >
                  <span class="h-1.5 w-1.5 rounded-full" :class="platformAccentDotClass(fam)"></span>
                  {{ subPlatformDisplayLabel(fam) }}
                </span>
              </div>

              <p v-if="subscription.group?.description" class="mt-1.5 text-xs leading-relaxed text-[var(--s2-ink-3)]">
                {{ subscription.group.description }}
              </p>

              <div
                v-if="!subscription.group?.hide_usd_quota"
                class="mt-2 flex flex-wrap items-center gap-x-3 gap-y-1 font-mono text-[11px] tabular-nums text-[var(--s2-ink-3)]"
              >
                <span>{{ t('payment.planCard.rate') }} ×{{ subscription.group?.rate_multiplier ?? 1 }}</span>
                <span v-if="subscriptionHasPeakRate(subscription)" class="text-amber-600 dark:text-amber-400">
                  {{ t('payment.planCard.peakRate') }} {{ subscriptionPeakRateLabel(subscription) }}
                </span>
              </div>
            </div>

            <div class="flex shrink-0 items-center gap-2">
              <span
                :class="[
                  'inline-flex items-center gap-1.5 rounded-full px-2.5 py-1 text-[11px] font-medium',
                  subscription.status === 'active'
                    ? 'bg-emerald-500/10 text-emerald-600 dark:text-emerald-400'
                    : subscription.status === 'expired'
                      ? 'bg-[var(--s2-fill)] text-[var(--s2-ink-3)]'
                      : 'bg-rose-500/10 text-rose-600 dark:text-rose-400'
                ]"
              >
                <span
                  :class="[
                    'h-1.5 w-1.5 rounded-full',
                    subscription.status === 'active'
                      ? 'bg-emerald-500'
                      : subscription.status === 'expired'
                        ? 'bg-[var(--s2-ink-3)]'
                        : 'bg-rose-500'
                  ]"
                />
                {{ t(`userSubscriptions.status.${subscription.status}`) }}
              </span>
              <button
                v-if="subscription.status === 'active'"
                type="button"
                class="btn btn-primary btn-sm"
                @click="router.push({ path: '/purchase', query: { tab: 'subscription', group: String(subscription.group_id) } })"
              >
                {{ t('payment.renewNow') }}
              </button>
            </div>
          </div>

          <!-- Usage Progress & Quotas -->
          <div class="flex-1 space-y-5 p-6">
            <!-- Expiration Info Strip -->
            <div class="flex items-center justify-between rounded-xl bg-[var(--s2-surface)] px-4 py-2.5 text-xs">
              <span class="font-medium text-[var(--s2-ink-2)]">{{ t('userSubscriptions.expires') }}</span>
              <span
                v-if="subscription.expires_at"
                class="font-mono font-medium tabular-nums"
                :class="getExpirationClass(subscription.expires_at)"
              >
                {{ formatExpirationDate(subscription.expires_at) }}
              </span>
              <span v-else class="font-medium text-[var(--s2-ink)]">
                {{ t('userSubscriptions.noExpiration') }}
              </span>
            </div>

            <!-- 5-Hour Usage -->
            <div v-if="hasWindowLimit(subscription, 'five_hour')" class="space-y-1.5">
              <div class="flex items-center justify-between text-xs">
                <span class="font-medium text-[var(--s2-ink-2)]">
                  {{ t('userSubscriptions.fiveHour') }}
                </span>
                <span class="font-mono font-medium tabular-nums text-[var(--s2-ink)]">
                  {{ formatWindowLabel(subscription, 'five_hour') }}
                </span>
              </div>
              <div class="relative h-1.5 overflow-hidden rounded-full bg-[var(--s2-fill)]">
                <div
                  class="absolute inset-y-0 left-0 rounded-full transition-all duration-300"
                  :class="getWindowBarClass(subscription, 'five_hour')"
                  :style="{ width: getWindowWidth(subscription, 'five_hour') }"
                ></div>
              </div>
              <p class="text-[11px] text-[var(--s2-ink-3)]">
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
            <div v-if="hasWindowLimit(subscription, 'daily')" class="space-y-1.5">
              <div class="flex items-center justify-between text-xs">
                <span class="font-medium text-[var(--s2-ink-2)]">
                  {{ t('userSubscriptions.daily') }}
                </span>
                <span class="font-mono font-medium tabular-nums text-[var(--s2-ink)]">
                  {{ formatWindowLabel(subscription, 'daily') }}
                </span>
              </div>
              <div class="relative h-1.5 overflow-hidden rounded-full bg-[var(--s2-fill)]">
                <div
                  class="absolute inset-y-0 left-0 rounded-full transition-all duration-300"
                  :class="getWindowBarClass(subscription, 'daily')"
                  :style="{ width: getWindowWidth(subscription, 'daily') }"
                ></div>
              </div>
              <p
                v-if="subscription.daily_window_start"
                class="text-[11px] text-[var(--s2-ink-3)]"
              >
                {{ formatDailyUsageWindow(subscription) }}
              </p>
            </div>

            <!-- Weekly Usage -->
            <div v-if="hasWindowLimit(subscription, 'weekly')" class="space-y-1.5">
              <div class="flex items-center justify-between text-xs">
                <span class="font-medium text-[var(--s2-ink-2)]">
                  {{ t('userSubscriptions.weekly') }}
                </span>
                <span class="font-mono font-medium tabular-nums text-[var(--s2-ink)]">
                  {{ formatWindowLabel(subscription, 'weekly') }}
                </span>
              </div>
              <div class="relative h-1.5 overflow-hidden rounded-full bg-[var(--s2-fill)]">
                <div
                  class="absolute inset-y-0 left-0 rounded-full transition-all duration-300"
                  :class="getWindowBarClass(subscription, 'weekly')"
                  :style="{ width: getWindowWidth(subscription, 'weekly') }"
                ></div>
              </div>
              <p
                v-if="subscription.weekly_window_start"
                class="text-[11px] text-[var(--s2-ink-3)]"
              >
                {{
                  t('userSubscriptions.resetIn', {
                    time: formatResetTime(subscription.weekly_window_start, 168)
                  })
                }}
              </p>
            </div>

            <!-- Monthly Usage -->
            <div v-if="hasWindowLimit(subscription, 'monthly')" class="space-y-1.5">
              <div class="flex items-center justify-between text-xs">
                <span class="font-medium text-[var(--s2-ink-2)]">
                  {{ t('userSubscriptions.monthly') }}
                </span>
                <span class="font-mono font-medium tabular-nums text-[var(--s2-ink)]">
                  {{ formatWindowLabel(subscription, 'monthly') }}
                </span>
              </div>
              <div class="relative h-1.5 overflow-hidden rounded-full bg-[var(--s2-fill)]">
                <div
                  class="absolute inset-y-0 left-0 rounded-full transition-all duration-300"
                  :class="getWindowBarClass(subscription, 'monthly')"
                  :style="{ width: getWindowWidth(subscription, 'monthly') }"
                ></div>
              </div>
              <p
                v-if="subscription.monthly_window_start"
                class="text-[11px] text-[var(--s2-ink-3)]"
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
              class="rounded-xl bg-[var(--s2-surface)] p-4"
            >
              <div class="mb-2.5 flex items-center justify-between gap-2">
                <span class="text-xs font-semibold text-[var(--s2-ink)]">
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
                    <span class="inline-flex items-center gap-1.5 font-medium text-[var(--s2-ink)]">
                      <span class="h-1.5 w-1.5 rounded-full" :class="platformAccentDotClass(sq.platform)"></span>
                      {{ subPlatformDisplayLabel(sq.platform) }}
                    </span>
                    <div class="flex items-center gap-2.5 font-mono text-[11px] tabular-nums text-[var(--s2-ink-2)]">
                      <span v-if="sq.has_five_hour_limit">
                        5h {{ Math.round(sq.five_hour_usage_percent ?? 0) }}%
                      </span>
                      <span v-if="sq.has_weekly_limit">
                        7d {{ Math.round(sq.weekly_usage_percent ?? 0) }}%
                      </span>
                    </div>
                  </div>
                  <div class="grid grid-cols-2 gap-2">
                    <div v-if="sq.has_five_hour_limit" class="h-1.5 overflow-hidden rounded-full bg-[var(--s2-fill)]">
                      <div
                        class="h-full rounded-full transition-all duration-300"
                        :class="percentBarClass(sq.five_hour_usage_percent ?? 0)"
                        :style="{ width: `${Math.min(100, Math.max(0, sq.five_hour_usage_percent ?? 0))}%` }"
                      ></div>
                    </div>
                    <div v-if="sq.has_weekly_limit" class="h-1.5 overflow-hidden rounded-full bg-[var(--s2-fill)]">
                      <div
                        class="h-full rounded-full transition-all duration-300"
                        :class="percentBarClass(sq.weekly_usage_percent ?? 0)"
                        :style="{ width: `${Math.min(100, Math.max(0, sq.weekly_usage_percent ?? 0))}%` }"
                      ></div>
                    </div>
                  </div>
                </div>
              </div>
              <p class="mt-2.5 text-[11px] leading-relaxed text-[var(--s2-ink-3)]">
                {{ t('userSubscriptions.platformSubQuotaHint') }}
              </p>
            </div>

            <!-- Multi-client seamless switching tip for All-in-One composite subscriptions -->
            <div
              v-if="subscription.group?.platform === 'composite'"
              class="flex items-start gap-2.5 rounded-xl bg-[var(--s2-surface)] px-4 py-3 text-xs leading-relaxed text-[var(--s2-ink-2)]"
            >
              <span class="mt-1.5 h-1.5 w-1.5 shrink-0 rounded-full bg-[var(--s2-ai-cyan)]"></span>
              <span>{{ t('userSubscriptions.allInOneClientTip') }}</span>
            </div>

            <!-- No limits configured - Unlimited badge -->
            <div
              v-if="isUnlimitedSubscription(subscription)"
              class="flex items-center justify-center gap-3.5 rounded-xl bg-[var(--s2-surface)] px-5 py-6"
            >
              <span class="font-mono text-3xl font-light text-[var(--s2-accent)]">∞</span>
              <div>
                <p class="text-sm font-semibold text-[var(--s2-ink)]">
                  {{ t('userSubscriptions.unlimited') }}
                </p>
                <p class="mt-0.5 text-xs text-[var(--s2-ink-3)]">
                  {{ t('userSubscriptions.unlimitedDesc') }}
                </p>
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
import { platformLabel } from '@/utils/platformColors'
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
