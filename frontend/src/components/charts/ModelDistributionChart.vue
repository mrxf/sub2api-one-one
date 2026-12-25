<template>
  <div class="card p-5">
    <div class="mb-4 flex flex-wrap items-center justify-between gap-2.5">
      <h3 class="text-[15px] font-semibold tracking-tight text-[var(--s2-ink)]">
        {{ !enableRankingView || activeView === 'model_distribution'
          ? t('admin.dashboard.modelDistribution')
          : t('admin.dashboard.spendingRankingTitle') }}
      </h3>
      <div class="flex flex-wrap items-center justify-end gap-2">
        <div
          v-if="showSourceToggle"
          class="inline-flex rounded-full bg-[var(--s2-fill)] p-0.5"
        >
          <button
            type="button"
            class="rounded-full px-2.5 py-1 text-xs font-medium transition-all"
            :class="source === 'requested'
              ? 'bg-[var(--s2-panel)] text-[var(--s2-ink)] shadow-[var(--s2-float)]'
              : 'text-[var(--s2-ink-2)] hover:text-[var(--s2-ink)]'"
            @click="emit('update:source', 'requested')"
          >
            {{ t('usage.requestedModel') }}
          </button>
          <button
            type="button"
            class="rounded-full px-2.5 py-1 text-xs font-medium transition-all"
            :class="source === 'upstream'
              ? 'bg-[var(--s2-panel)] text-[var(--s2-ink)] shadow-[var(--s2-float)]'
              : 'text-[var(--s2-ink-2)] hover:text-[var(--s2-ink)]'"
            @click="emit('update:source', 'upstream')"
          >
            {{ t('usage.upstreamModel') }}
          </button>
          <button
            type="button"
            class="rounded-full px-2.5 py-1 text-xs font-medium transition-all"
            :class="source === 'mapping'
              ? 'bg-[var(--s2-panel)] text-[var(--s2-ink)] shadow-[var(--s2-float)]'
              : 'text-[var(--s2-ink-2)] hover:text-[var(--s2-ink)]'"
            @click="emit('update:source', 'mapping')"
          >
            {{ t('usage.mapping') }}
          </button>
        </div>
        <div
          v-if="showMetricToggle"
          class="inline-flex rounded-full bg-[var(--s2-fill)] p-0.5"
        >
          <button
            type="button"
            class="rounded-full px-2.5 py-1 text-xs font-medium transition-all"
            :class="metric === 'tokens'
              ? 'bg-[var(--s2-panel)] text-[var(--s2-ink)] shadow-[var(--s2-float)]'
              : 'text-[var(--s2-ink-2)] hover:text-[var(--s2-ink)]'"
            @click="emit('update:metric', 'tokens')"
          >
            {{ t('admin.dashboard.metricTokens') }}
          </button>
          <button
            type="button"
            class="rounded-full px-2.5 py-1 text-xs font-medium transition-all"
            :class="metric === 'actual_cost'
              ? 'bg-[var(--s2-panel)] text-[var(--s2-ink)] shadow-[var(--s2-float)]'
              : 'text-[var(--s2-ink-2)] hover:text-[var(--s2-ink)]'"
            @click="emit('update:metric', 'actual_cost')"
          >
            {{ t('admin.dashboard.metricActualCost') }}
          </button>
        </div>
        <div v-if="enableRankingView" class="inline-flex rounded-full bg-[var(--s2-fill)] p-0.5">
          <button
            type="button"
            class="rounded-full px-2.5 py-1 text-xs font-medium transition-all"
            :class="
              activeView === 'model_distribution'
                ? 'bg-[var(--s2-panel)] text-[var(--s2-ink)] shadow-[var(--s2-float)]'
                : 'text-[var(--s2-ink-2)] hover:text-[var(--s2-ink)]'
            "
            @click="activeView = 'model_distribution'"
          >
            {{ t('admin.dashboard.viewModelDistribution') }}
          </button>
          <button
            type="button"
            class="rounded-full px-2.5 py-1 text-xs font-medium transition-all"
            :class="
              activeView === 'spending_ranking'
                ? 'bg-[var(--s2-panel)] text-[var(--s2-ink)] shadow-[var(--s2-float)]'
                : 'text-[var(--s2-ink-2)] hover:text-[var(--s2-ink)]'
            "
            @click="activeView = 'spending_ranking'"
          >
            {{ t('admin.dashboard.viewSpendingRanking') }}
          </button>
        </div>
      </div>
    </div>

    <div v-if="activeView === 'model_distribution' && loading" class="flex h-48 items-center justify-center">
      <LoadingSpinner />
    </div>
    <div
      v-else-if="activeView === 'model_distribution' && displayModelStats.length > 0 && chartData"
      class="flex flex-col items-center sm:flex-row sm:items-start"
      :class="showAccountCost ? 'gap-4' : 'gap-5'"
    >
      <div class="shrink-0 self-center" :class="showAccountCost ? 'h-32 w-32' : 'h-40 w-40'">
        <Doughnut :data="chartData" :options="doughnutOptions" />
      </div>
      <div class="max-h-52 w-full min-w-0 flex-1 overflow-auto">
        <table class="w-full" :class="showAccountCost ? 'text-[11px]' : 'text-xs'">
          <thead>
            <tr class="text-[var(--s2-ink-3)]">
              <th class="pb-2 pr-1.5 text-left font-medium">{{ t('admin.dashboard.model') }}</th>
              <th :class="showAccountCost ? 'px-1' : 'px-1.5'" class="whitespace-nowrap pb-2 text-right font-medium">{{ t('admin.dashboard.requests') }}</th>
              <th :class="showAccountCost ? 'px-1' : 'px-1.5'" class="whitespace-nowrap pb-2 text-right font-medium">{{ t('admin.dashboard.tokens') }}</th>
              <th :class="showAccountCost ? 'px-1' : 'px-1.5'" class="whitespace-nowrap pb-2 text-right font-medium">{{ t('admin.dashboard.actual') }}</th>
              <th v-if="showAccountCost" class="whitespace-nowrap px-1 pb-2 text-right font-medium">{{ t('admin.dashboard.accountCost') }}</th>
              <th :class="showAccountCost ? 'pl-1' : 'pl-1.5'" class="whitespace-nowrap pb-2 text-right font-medium">{{ t('admin.dashboard.standard') }}</th>
            </tr>
          </thead>
          <tbody>
            <template v-for="(model, idx) in displayModelStats" :key="model.model">
              <tr
                class="border-t border-[var(--s2-hair)] transition-colors"
                :class="enableBreakdown ? 'cursor-pointer hover:bg-[var(--s2-fill)]' : ''"
                @click="enableBreakdown && toggleBreakdown('model', model.model)"
              >
                <td
                  class="truncate py-2 pr-1.5 font-medium"
                  :class="[
                    showAccountCost ? 'max-w-[104px]' : 'max-w-[130px]',
                    enableBreakdown ? 'text-[var(--s2-accent)]' : 'text-[var(--s2-ink)]'
                  ]"
                  :title="model.model"
                >
                  <span class="inline-flex min-w-0 max-w-full items-center gap-1.5">
                    <span
                      class="h-2 w-2 shrink-0 rounded-full"
                      :style="{ background: chartColors[idx % chartColors.length] }"
                    />
                    <svg v-if="enableBreakdown && expandedKey === `model-${model.model}`" class="h-3 w-3 shrink-0 opacity-70" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 9l-7 7-7-7"/></svg>
                    <svg v-else-if="enableBreakdown" class="h-3 w-3 shrink-0 opacity-50" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 5l7 7-7 7"/></svg>
                    <span class="truncate">{{ model.model }}</span>
                  </span>
                </td>
                <td :class="showAccountCost ? 'px-1' : 'px-1.5'" class="whitespace-nowrap py-2 text-right font-mono tabular-nums text-[var(--s2-ink-2)]">
                  {{ formatNumber(model.requests) }}
                </td>
                <td :class="showAccountCost ? 'px-1' : 'px-1.5'" class="whitespace-nowrap py-2 text-right font-mono tabular-nums text-[var(--s2-ink-2)]">
                  {{ formatTokens(model.total_tokens) }}
                </td>
                <td :class="showAccountCost ? 'px-1' : 'px-1.5'" class="whitespace-nowrap py-2 text-right font-mono font-medium tabular-nums text-[var(--s2-ink)]">
                  ${{ formatCost(model.actual_cost) }}
                </td>
                <td v-if="showAccountCost" class="whitespace-nowrap px-1 py-2 text-right font-mono tabular-nums text-amber-600/90 dark:text-amber-400/90">
                  ${{ formatCost(model.account_cost) }}
                </td>
                <td :class="showAccountCost ? 'pl-1' : 'pl-1.5'" class="whitespace-nowrap py-2 text-right font-mono tabular-nums text-[var(--s2-ink-3)]">
                  ${{ formatCost(model.cost) }}
                </td>
              </tr>
              <tr v-if="expandedKey === `model-${model.model}`">
                <td :colspan="distributionColspan" class="p-0">
                  <UserBreakdownSubTable
                    :items="breakdownItems"
                    :loading="breakdownLoading"
                    :show-account-cost="showAccountCost"
                  />
                </td>
              </tr>
            </template>
          </tbody>
        </table>
      </div>
    </div>
    <div
      v-else-if="activeView === 'model_distribution'"
      class="flex h-48 items-center justify-center text-sm text-[var(--s2-ink-3)]"
    >
      {{ t('admin.dashboard.noDataAvailable') }}
    </div>

    <div v-else-if="rankingLoading" class="flex h-48 items-center justify-center">
      <LoadingSpinner />
    </div>
    <div
      v-else-if="rankingError"
      class="flex h-48 items-center justify-center text-sm text-[var(--s2-ink-3)]"
    >
      {{ t('admin.dashboard.failedToLoad') }}
    </div>
    <div v-else-if="rankingDisplayItems.length > 0 && rankingChartData" class="flex flex-col items-center gap-5 sm:flex-row sm:items-start">
      <div class="h-40 w-40 shrink-0 self-center">
        <Doughnut :data="rankingChartData" :options="rankingDoughnutOptions" />
      </div>
      <div class="max-h-52 w-full min-w-0 flex-1 overflow-auto">
        <table class="w-full text-xs">
          <thead>
            <tr class="text-[var(--s2-ink-3)]">
              <th class="pb-2 pr-2 text-left font-medium">{{ t('admin.dashboard.spendingRankingUser') }}</th>
              <th class="px-1.5 pb-2 text-right font-medium">{{ t('admin.dashboard.spendingRankingRequests') }}</th>
              <th class="px-1.5 pb-2 text-right font-medium">{{ t('admin.dashboard.spendingRankingTokens') }}</th>
              <th class="pb-2 pl-1.5 text-right font-medium">{{ t('admin.dashboard.spendingRankingSpend') }}</th>
            </tr>
          </thead>
          <tbody>
            <tr
              v-for="(item, index) in rankingDisplayItems"
              :key="item.isOther ? 'others' : `${item.user_id}-${index}`"
              class="border-t border-[var(--s2-hair)] transition-colors"
              :class="item.isOther
                ? 'bg-[var(--s2-fill)]'
                : 'cursor-pointer hover:bg-[var(--s2-fill)]'"
              @click="item.isOther ? undefined : emit('ranking-click', item)"
            >
              <td class="py-2 pr-2">
                <div class="flex min-w-0 items-center gap-2">
                  <span
                    class="h-2 w-2 shrink-0 rounded-full"
                    :style="{ background: item.isOther ? '#94a3b8' : chartColors[index % chartColors.length] }"
                  />
                  <span class="shrink-0 font-mono text-[11px] font-medium text-[var(--s2-ink-3)]">
                    {{ item.isOther ? 'Σ' : `#${index + 1}` }}
                  </span>
                  <span
                    class="block max-w-[140px] truncate font-medium text-[var(--s2-ink)]"
                    :title="getRankingRowLabel(item)"
                  >
                    {{ getRankingRowLabel(item) }}
                  </span>
                </div>
              </td>
              <td class="px-1.5 py-2 text-right font-mono tabular-nums text-[var(--s2-ink-2)]">
                {{ formatNumber(item.requests) }}
              </td>
              <td class="px-1.5 py-2 text-right font-mono tabular-nums text-[var(--s2-ink-2)]">
                {{ formatTokens(item.tokens) }}
              </td>
              <td class="py-2 pl-1.5 text-right font-mono font-medium tabular-nums text-[var(--s2-accent)]">
                ${{ formatCost(item.actual_cost) }}
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>
    <div
      v-else
      class="flex h-48 items-center justify-center text-sm text-[var(--s2-ink-3)]"
    >
      {{ t('admin.dashboard.noDataAvailable') }}
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { Chart as ChartJS, ArcElement, Tooltip, Legend } from 'chart.js'
import { Doughnut } from 'vue-chartjs'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import UserBreakdownSubTable from './UserBreakdownSubTable.vue'
import type { ModelStat, UserSpendingRankingItem, UserBreakdownItem } from '@/types'
import { getUserBreakdown } from '@/api/admin/dashboard'

ChartJS.register(ArcElement, Tooltip, Legend)

const { t } = useI18n()

type DistributionMetric = 'tokens' | 'actual_cost'
type ModelSource = 'requested' | 'upstream' | 'mapping'
type RankingDisplayItem = UserSpendingRankingItem & { isOther?: boolean }
const props = withDefaults(defineProps<{
  modelStats: ModelStat[]
  upstreamModelStats?: ModelStat[]
  mappingModelStats?: ModelStat[]
  source?: ModelSource
  enableRankingView?: boolean
  rankingItems?: UserSpendingRankingItem[]
  rankingTotalActualCost?: number
  rankingTotalRequests?: number
  rankingTotalTokens?: number
  loading?: boolean
  metric?: DistributionMetric
  showSourceToggle?: boolean
  showMetricToggle?: boolean
  enableBreakdown?: boolean
  showAccountCost?: boolean
  rankingLoading?: boolean
  rankingError?: boolean
  startDate?: string
  endDate?: string
  filters?: Record<string, any>
}>(), {
  upstreamModelStats: () => [],
  mappingModelStats: () => [],
  source: 'requested',
  enableRankingView: false,
  rankingItems: () => [],
  rankingTotalActualCost: 0,
  rankingTotalRequests: 0,
  rankingTotalTokens: 0,
  loading: false,
  metric: 'tokens',
  showSourceToggle: false,
  showMetricToggle: false,
  enableBreakdown: true,
  showAccountCost: true,
  rankingLoading: false,
  rankingError: false
})

const expandedKey = ref<string | null>(null)
const breakdownItems = ref<UserBreakdownItem[]>([])
const breakdownLoading = ref(false)

const toggleBreakdown = async (type: string, id: string) => {
  const key = `${type}-${id}`
  if (expandedKey.value === key) {
    expandedKey.value = null
    return
  }
  expandedKey.value = key
  breakdownLoading.value = true
  breakdownItems.value = []
  try {
    const res = await getUserBreakdown({
      ...props.filters,
      start_date: props.startDate,
      end_date: props.endDate,
      model: id,
      model_source: props.source,
    })
    breakdownItems.value = res.users || []
  } catch {
    breakdownItems.value = []
  } finally {
    breakdownLoading.value = false
  }
}

const emit = defineEmits<{
  'update:metric': [value: DistributionMetric]
  'update:source': [value: ModelSource]
  'ranking-click': [item: UserSpendingRankingItem]
}>()

const enableRankingView = computed(() => props.enableRankingView)
const showAccountCost = computed(() => props.showAccountCost)
const distributionColspan = computed(() => showAccountCost.value ? 6 : 5)
const activeView = ref<'model_distribution' | 'spending_ranking'>('model_distribution')

const chartColors = [
  '#3b82f6',
  '#087BB4',
  '#7363B9',
  '#1F9B6E',
  '#BA852F',
  '#C85060',
  '#4B6FB8',
  '#6E788A',
  '#05847F',
  '#9258A4',
  '#598123',
  '#6366f1'
]

const displayModelStats = computed(() => {
  const sourceStats = props.source === 'upstream'
    ? props.upstreamModelStats
    : props.source === 'mapping'
      ? props.mappingModelStats
      : props.modelStats
  if (!sourceStats?.length) return []

  const metricKey = props.metric === 'actual_cost' ? 'actual_cost' : 'total_tokens'
  return [...sourceStats].sort((a, b) => toFiniteNumber(b[metricKey]) - toFiniteNumber(a[metricKey]))
})

const chartData = computed(() => {
  if (!displayModelStats.value.length) return null

  return {
    labels: displayModelStats.value.map((m) => m.model),
    datasets: [
      {
        data: displayModelStats.value.map((m) => toFiniteNumber(props.metric === 'actual_cost' ? m.actual_cost : m.total_tokens)),
        backgroundColor: displayModelStats.value.map((_, i) => chartColors[i % chartColors.length]),
        borderWidth: 0
      }
    ]
  }
})

const rankingChartData = computed(() => {
  if (!props.rankingItems?.length) return null

  const labels = props.rankingItems.map((item, index) => `#${index + 1} ${getRankingUserLabel(item)}`)
  const data = props.rankingItems.map((item) => toFiniteNumber(item.actual_cost))
  const backgroundColor = props.rankingItems.map((_, i) => chartColors[i % chartColors.length])

  if (otherRankingItem.value) {
    labels.push(t('admin.dashboard.spendingRankingOther'))
    data.push(otherRankingItem.value.actual_cost)
    backgroundColor.push('#94a3b8')
  }

  return {
    labels,
    datasets: [
      {
        data,
        backgroundColor,
        borderWidth: 0
      }
    ]
  }
})

const otherRankingItem = computed<RankingDisplayItem | null>(() => {
  if (!props.rankingItems?.length) return null

  const rankedActualCost = props.rankingItems.reduce((sum, item) => sum + toFiniteNumber(item.actual_cost), 0)
  const rankedRequests = props.rankingItems.reduce((sum, item) => sum + toFiniteNumber(item.requests), 0)
  const rankedTokens = props.rankingItems.reduce((sum, item) => sum + toFiniteNumber(item.tokens), 0)

  const otherActualCost = Math.max((props.rankingTotalActualCost || 0) - rankedActualCost, 0)
  const otherRequests = Math.max((props.rankingTotalRequests || 0) - rankedRequests, 0)
  const otherTokens = Math.max((props.rankingTotalTokens || 0) - rankedTokens, 0)

  if (otherActualCost <= 0.000001 && otherRequests <= 0 && otherTokens <= 0) return null

  return {
    user_id: 0,
    email: '',
    username: '',
    actual_cost: otherActualCost,
    requests: otherRequests,
    tokens: otherTokens,
    isOther: true
  }
})

const rankingDisplayItems = computed<RankingDisplayItem[]>(() => {
  if (!props.rankingItems?.length) return []
  return otherRankingItem.value
    ? [...props.rankingItems, otherRankingItem.value]
    : [...props.rankingItems]
})

const doughnutOptions = computed(() => ({
  responsive: true,
  maintainAspectRatio: false,
  cutout: '70%',
  plugins: {
    legend: {
      display: false
    },
    tooltip: {
      callbacks: {
        label: (context: any) => {
          const value = context.raw as number
          const total = context.dataset.data.reduce((a: number, b: number) => a + b, 0)
          const percentage = total > 0 ? ((value / total) * 100).toFixed(1) : '0.0'
          const formattedValue = props.metric === 'actual_cost'
            ? `$${formatCost(value)}`
            : formatTokens(value)
          return `${context.label}: ${formattedValue} (${percentage}%)`
        }
      }
    }
  }
}))

const rankingDoughnutOptions = computed(() => ({
  responsive: true,
  maintainAspectRatio: false,
  cutout: '70%',
  plugins: {
    legend: {
      display: false
    },
    tooltip: {
      callbacks: {
        label: (context: any) => {
          const value = context.raw as number
          const total = context.dataset.data.reduce((a: number, b: number) => a + b, 0)
          const percentage = total > 0 ? ((value / total) * 100).toFixed(1) : '0.0'
          return `${context.label}: $${formatCost(value)} (${percentage}%)`
        }
      }
    }
  }
}))

const formatTokens = (value: number): string => {
  if (value >= 1_000_000_000) {
    return `${(value / 1_000_000_000).toFixed(2)}B`
  } else if (value >= 1_000_000) {
    return `${(value / 1_000_000).toFixed(2)}M`
  } else if (value >= 1_000) {
    return `${(value / 1_000).toFixed(2)}K`
  }
  return value.toLocaleString()
}

const formatNumber = (value: number): string => {
  return toFiniteNumber(value).toLocaleString()
}

const getRankingUserLabel = (item: UserSpendingRankingItem): string => {
  if (item.username?.trim()) return item.username.trim()
  if (item.email?.trim()) return item.email.trim()
  return t('admin.redeem.userPrefix', { id: item.user_id })
}

const getRankingRowLabel = (item: RankingDisplayItem): string => {
  if (item.isOther) return t('admin.dashboard.spendingRankingOther')
  return getRankingUserLabel(item)
}

const toFiniteNumber = (value: unknown): number => {
  const numberValue = Number(value)
  return Number.isFinite(numberValue) ? numberValue : 0
}

const formatCost = (value: number | null | undefined): string => {
  const safeValue = toFiniteNumber(value)
  if (safeValue >= 1000) {
    return (safeValue / 1000).toFixed(2) + 'K'
  } else if (safeValue >= 1) {
    return safeValue.toFixed(2)
  } else if (safeValue >= 0.01) {
    return safeValue.toFixed(3)
  }
  return safeValue.toFixed(4)
}
</script>
