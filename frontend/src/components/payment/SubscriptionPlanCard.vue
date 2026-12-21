<template>
  <div
    :class="[
      'group relative flex flex-col overflow-hidden rounded-2xl border transition-all',
      'hover:shadow-xl hover:-translate-y-0.5',
      borderClass,
      'bg-white dark:bg-dark-800',
    ]"
  >
    <!-- Colored top accent bar -->
    <div :class="['h-1.5', accentClass]" />

    <div class="flex flex-1 flex-col p-4">
      <!-- Header: name + badge + price -->
      <div class="mb-3 flex items-start justify-between gap-2">
        <div class="min-w-0 flex-1">
          <h3
            :title="plan.name"
            class="h-12 min-w-0 break-words [overflow-wrap:anywhere] text-base font-bold leading-6 text-gray-900 dark:text-white line-clamp-2"
          >
            {{ plan.name }}
          </h3>
          <p v-if="plan.description" class="mt-0.5 text-xs leading-relaxed text-gray-500 dark:text-dark-400 line-clamp-2">
            {{ plan.description }}
          </p>
        </div>
        <div class="shrink-0 text-right">
          <div class="flex items-baseline gap-1">
            <span class="text-xs text-gray-400 dark:text-dark-500">{{ planCurrencySymbol }}</span>
            <span :class="['text-2xl font-extrabold tracking-tight', textClass]">{{ plan.price }}</span>
            <span v-if="plan.currency" class="text-xs font-medium text-gray-400 dark:text-dark-500">{{ plan.currency }}</span>
          </div>
          <div class="flex items-center justify-end gap-1">
            <span :class="['inline-flex shrink-0 rounded-full px-2 py-0.5 text-[11px] font-medium', badgeLightClass]">
              {{ pLabel }}
            </span>
            <span class="text-[11px] text-gray-400 dark:text-dark-500">/ {{ validitySuffix }}</span>
          </div>
          <div v-if="plan.original_price" class="mt-0.5 flex items-center justify-end gap-1.5">
            <span class="text-xs text-gray-400 line-through dark:text-dark-500">{{ planCurrencySymbol }}{{ plan.original_price }}<template v-if="plan.currency"> {{ plan.currency }}</template></span>
            <span :class="['rounded px-1 py-0.5 text-[10px] font-semibold', discountClass]">{{ discountText }}</span>
          </div>
        </div>
      </div>

      <!-- Group quota info (compact) -->
      <div class="mb-3 grid grid-cols-2 gap-x-3 gap-y-1.5 rounded-lg bg-gray-50 px-3 py-2 text-xs dark:bg-dark-700/50">
        <template v-if="plan.hide_usd_quota">
          <div class="flex items-center justify-between">
            <span class="text-gray-400 dark:text-dark-500">{{ t('payment.planCard.quota') }}</span>
            <span class="font-medium text-gray-700 dark:text-gray-300">
              {{ isComposite ? t('payment.planCard.allInOneManagedMode') : t('payment.planCard.managedMode') }}
            </span>
          </div>
          <div v-if="plan.has_five_hour_limit || plan.has_weekly_limit" class="flex items-center justify-between">
            <span class="text-gray-400 dark:text-dark-500">{{ t('payment.planCard.quotaCycle') }}</span>
            <span class="font-medium text-gray-700 dark:text-gray-300">
              {{
                [
                  plan.has_five_hour_limit ? t('payment.planCard.fiveHourCycle') : '',
                  plan.has_weekly_limit ? t('payment.planCard.weeklyCycle') : ''
                ]
                  .filter(Boolean)
                  .join(' · ')
              }}
            </span>
          </div>
        </template>
        <template v-else>
          <div class="flex items-center justify-between">
            <span class="text-gray-400 dark:text-dark-500">{{ t('payment.planCard.rate') }}</span>
            <span class="font-medium text-gray-700 dark:text-gray-300">{{ rateDisplay }}</span>
          </div>
          <div v-if="hasPeakRate" class="col-span-2 flex items-center justify-between gap-2">
            <span class="text-gray-400 dark:text-dark-500">{{ t('payment.planCard.peakRate') }}</span>
            <span class="text-right font-medium text-amber-700 dark:text-amber-300">{{ peakRateDisplay }}</span>
          </div>
          <div v-if="plan.five_hour_limit_usd != null" class="flex items-center justify-between">
            <span class="text-gray-400 dark:text-dark-500">{{ t('payment.planCard.fiveHourLimit') }}</span>
            <span class="font-medium text-gray-700 dark:text-gray-300">${{ plan.five_hour_limit_usd }}</span>
          </div>
          <div v-if="plan.daily_limit_usd != null" class="flex items-center justify-between">
            <span class="text-gray-400 dark:text-dark-500">{{ t('payment.planCard.dailyLimit') }}</span>
            <span class="font-medium text-gray-700 dark:text-gray-300">${{ plan.daily_limit_usd }}</span>
          </div>
          <div v-if="plan.weekly_limit_usd != null" class="flex items-center justify-between">
            <span class="text-gray-400 dark:text-dark-500">{{ t('payment.planCard.weeklyLimit') }}</span>
            <span class="font-medium text-gray-700 dark:text-gray-300">${{ plan.weekly_limit_usd }}</span>
          </div>
          <div v-if="plan.monthly_limit_usd != null" class="flex items-center justify-between">
            <span class="text-gray-400 dark:text-dark-500">{{ t('payment.planCard.monthlyLimit') }}</span>
            <span class="font-medium text-gray-700 dark:text-gray-300">${{ plan.monthly_limit_usd }}</span>
          </div>
          <div v-if="plan.five_hour_limit_usd == null && plan.daily_limit_usd == null && plan.weekly_limit_usd == null && plan.monthly_limit_usd == null" class="flex items-center justify-between">
            <span class="text-gray-400 dark:text-dark-500">{{ t('payment.planCard.quota') }}</span>
            <span class="font-medium text-gray-700 dark:text-gray-300">{{ t('payment.planCard.unlimited') }}</span>
          </div>
        </template>
        <div v-if="includedPlatformLabels.length > 0" class="col-span-2 flex items-center justify-between gap-2">
          <span class="text-gray-400 dark:text-dark-500">{{ t('payment.planCard.includedModels') }}</span>
          <div class="flex flex-wrap justify-end gap-1">
            <span
              v-for="item in includedPlatformLabels"
              :key="item.key"
              class="inline-flex items-center gap-1 rounded-md px-1.5 py-0.5 text-[10px] font-semibold"
              :class="item.pillClass"
            >
              <span class="h-1.5 w-1.5 rounded-full" :class="item.dotClass"></span>
              {{ item.label }}
            </span>
          </div>
        </div>
        <div v-if="modelScopeLabels.length > 0" class="col-span-2 flex items-center justify-between">
          <span class="text-gray-400 dark:text-dark-500">{{ t('payment.planCard.models') }}</span>
          <div class="flex flex-wrap justify-end gap-1">
            <span v-for="scope in modelScopeLabels" :key="scope"
              class="rounded bg-gray-200/80 px-1.5 py-0.5 text-[10px] font-medium text-gray-600 dark:bg-dark-600 dark:text-gray-300">
              {{ scope }}
            </span>
          </div>
        </div>
      </div>

      <!-- Features list (compact) -->
      <div v-if="plan.features.length > 0" class="mb-3 space-y-1">
        <div v-for="feature in plan.features" :key="feature" class="flex items-start gap-1.5">
          <svg :class="['mt-0.5 h-3.5 w-3.5 flex-shrink-0', iconClass]" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2.5">
            <path stroke-linecap="round" stroke-linejoin="round" d="M4.5 12.75l6 6 9-13.5" />
          </svg>
          <span class="text-xs text-gray-600 dark:text-gray-300">{{ feature }}</span>
        </div>
      </div>

      <div class="flex-1" />

      <!-- Subscribe Button -->
      <button
        type="button"
        :class="['w-full rounded-xl py-2.5 text-sm font-semibold transition-all active:scale-[0.98]', btnClass]"
        @click="emit('select', plan)"
      >
        {{ isRenewal ? t('payment.renewNow') : t('payment.subscribeNow') }}
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { SubscriptionPlan } from '@/types/payment'
import type { UserSubscription } from '@/types'
import { useAppStore } from '@/stores/app'
import { hasPeakRate as groupHasPeakRate, formatPeakRateWindow, serverTimezoneLabel } from '@/utils/peak-rate'
import { planValiditySuffix } from './validity'
import { currencySymbol } from '@/components/payment/currency'
import {
  platformAccentBarClass,
  platformBadgeLightClass,
  platformBorderClass,
  platformTextClass,
  platformIconClass,
  platformButtonClass,
  platformDiscountClass,
  platformLabel,
} from '@/utils/platformColors'

const props = defineProps<{ plan: SubscriptionPlan; activeSubscriptions?: UserSubscription[] }>()
const emit = defineEmits<{ select: [plan: SubscriptionPlan] }>()
const { t } = useI18n()

const platform = computed(() => props.plan.group_platform || '')
const isComposite = computed(() => platform.value === 'composite')
const isRenewal = computed(() =>
  props.activeSubscriptions?.some(s => s.group_id === props.plan.group_id && s.status === 'active') ?? false
)

// Derived color classes from central config
const accentClass = computed(() => platformAccentBarClass(platform.value))
const borderClass = computed(() => platformBorderClass(platform.value))
const badgeLightClass = computed(() => platformBadgeLightClass(platform.value))
const textClass = computed(() => platformTextClass(platform.value))
const iconClass = computed(() => platformIconClass(platform.value))
const btnClass = computed(() => platformButtonClass(platform.value))
const discountClass = computed(() => platformDiscountClass(platform.value))
const pLabel = computed(() =>
  isComposite.value ? t('payment.planCard.allInOnePass') : platformLabel(platform.value)
)

const COMPOSITE_PLATFORM_META: Record<string, { label: string; dotClass: string; pillClass: string }> = {
  anthropic: {
    label: 'Claude',
    dotClass: 'bg-orange-500',
    pillClass: 'bg-orange-50 text-orange-700 dark:bg-orange-900/30 dark:text-orange-300',
  },
  openai: {
    label: 'GPT',
    dotClass: 'bg-emerald-500',
    pillClass: 'bg-emerald-50 text-emerald-700 dark:bg-emerald-900/30 dark:text-emerald-300',
  },
  gemini: {
    label: 'Gemini',
    dotClass: 'bg-blue-500',
    pillClass: 'bg-blue-50 text-blue-700 dark:bg-blue-900/30 dark:text-blue-300',
  },
}

const includedPlatformLabels = computed(() => {
  if (!isComposite.value) return []
  const list =
    props.plan.included_platforms && props.plan.included_platforms.length > 0
      ? props.plan.included_platforms
      : ['anthropic', 'openai', 'gemini']
  return list.map(key => {
    const meta = COMPOSITE_PLATFORM_META[key]
    return meta
      ? { key, ...meta }
      : {
          key,
          label: platformLabel(key),
          dotClass: 'bg-gray-400',
          pillClass: 'bg-gray-200/80 text-gray-700 dark:bg-dark-600 dark:text-gray-200',
        }
  })
})

const discountText = computed(() => {
  if (!props.plan.original_price || props.plan.original_price <= 0) return ''
  const pct = Math.round((1 - props.plan.price / props.plan.original_price) * 100)
  return pct > 0 ? `-${pct}%` : ''
})

const rateDisplay = computed(() => {
  const rate = props.plan.rate_multiplier ?? 1
  return `×${Number(rate.toPrecision(10))}`
})

const appStore = useAppStore()
const planCurrencySymbol = computed(() => currencySymbol(props.plan.currency || 'USD'))

const hasPeakRate = computed(() => groupHasPeakRate(props.plan))

const peakRateDisplay = computed(() => {
  return formatPeakRateWindow(props.plan, serverTimezoneLabel(appStore.cachedPublicSettings?.server_utc_offset))
})

const MODEL_SCOPE_LABELS: Record<string, string> = {
  claude: 'Claude',
  gemini_text: 'Gemini',
  gemini_image: 'Imagen',
}

const modelScopeLabels = computed(() => {
  if (platform.value !== 'antigravity') return []
  const scopes = props.plan.supported_model_scopes
  if (!scopes || scopes.length === 0) return []
  return scopes.map(s => MODEL_SCOPE_LABELS[s] || s)
})

const validitySuffix = computed(() => planValiditySuffix(props.plan, t))
</script>
