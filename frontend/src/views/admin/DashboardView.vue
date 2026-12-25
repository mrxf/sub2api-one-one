<template>
  <AppLayout>
    <div class="space-y-5">
      <!-- Loading State -->
      <div v-if="loading" class="flex items-center justify-center py-12">
        <LoadingSpinner />
      </div>

      <template v-else-if="stats">
        <!-- Top Summary: Token & Spend Hero + Unified 6-Metric Matrix -->
        <div class="grid grid-cols-1 gap-5 lg:grid-cols-12">
          <!-- Left Hero Card: Today & Total Token / Cost Overview -->
          <div class="card flex flex-col justify-between p-6 lg:col-span-5">
            <div>
              <div class="flex items-center justify-between gap-2">
                <span class="text-xs font-medium text-[var(--s2-ink-2)]">
                  {{ t('admin.dashboard.todayTokens') }}
                </span>
                <span class="inline-flex items-center gap-1.5 text-xs font-medium text-emerald-600 dark:text-emerald-400">
                  <span class="h-1.5 w-1.5 rounded-full bg-emerald-500"></span>
                  <span class="tabular-nums">{{ stats.active_users }} {{ t('admin.dashboard.activeUsers') }}</span>
                </span>
              </div>
              <p class="mt-2 font-mono text-[32px] font-semibold leading-tight tracking-tight tabular-nums text-[var(--s2-ink)]">
                {{ formatTokens(stats.today_tokens) }}
              </p>
            </div>

            <div class="mt-6 grid grid-cols-2 gap-4 border-t border-[var(--s2-hair)] pt-4">
              <!-- Today Spend Breakdown -->
              <div class="min-w-0">
                <p class="text-[11px] font-medium text-[var(--s2-ink-3)]">
                  {{ t('admin.dashboard.actual') }} / {{ t('admin.dashboard.accountCost') }}
                </p>
                <p class="mt-1 font-mono text-base font-semibold tabular-nums text-[var(--s2-accent)]" :title="t('admin.dashboard.actual')">
                  ${{ formatCost(stats.today_actual_cost) }}
                </p>
                <p class="mt-0.5 truncate font-mono text-[11px] tabular-nums text-[var(--s2-ink-3)]">
                  <span :title="t('admin.dashboard.accountCost')">${{ formatCost(stats.today_account_cost) }}</span>
                  <span> / </span>
                  <span :title="t('admin.dashboard.standard')">${{ formatCost(stats.today_cost) }}</span>
                </p>
              </div>

              <!-- Total Tokens & Spend Breakdown -->
              <div class="min-w-0">
                <p class="text-[11px] font-medium text-[var(--s2-ink-3)]">
                  {{ t('admin.dashboard.totalTokens') }}
                </p>
                <p class="mt-1 font-mono text-base font-semibold tabular-nums text-[var(--s2-ink)]">
                  {{ formatTokens(stats.total_tokens) }}
                </p>
                <p class="mt-0.5 truncate font-mono text-[11px] tabular-nums text-[var(--s2-ink-3)]">
                  <span class="text-[var(--s2-ink-2)]" :title="t('admin.dashboard.actual')">${{ formatCost(stats.total_actual_cost) }}</span>
                  <span> / </span>
                  <span :title="t('admin.dashboard.accountCost')">${{ formatCost(stats.total_account_cost) }}</span>
                  <span> / </span>
                  <span :title="t('admin.dashboard.standard')">${{ formatCost(stats.total_cost) }}</span>
                </p>
              </div>
            </div>
          </div>

          <!-- Right Unified 6-Metric Matrix -->
          <div class="card p-5 lg:col-span-7">
            <div class="grid grid-cols-2 gap-x-5 gap-y-5 sm:grid-cols-3">
              <!-- API Keys -->
              <div class="min-w-0">
                <div class="flex items-center gap-1.5 text-xs font-medium text-[var(--s2-ink-2)]">
                  <Icon name="key" size="xs" class="text-[var(--s2-ink-3)]" />
                  <span class="truncate">{{ t('admin.dashboard.apiKeys') }}</span>
                </div>
                <p class="mt-1.5 font-mono text-xl font-semibold tabular-nums text-[var(--s2-ink)]">
                  {{ stats.total_api_keys }}
                </p>
                <p class="mt-0.5 inline-flex items-center gap-1.5 text-xs text-[var(--s2-ink-2)]">
                  <span class="h-1.5 w-1.5 rounded-full bg-emerald-500"></span>
                  <span class="tabular-nums">{{ stats.active_api_keys }} {{ t('common.active') }}</span>
                </p>
              </div>

              <!-- Service Accounts -->
              <div class="min-w-0">
                <div class="flex items-center gap-1.5 text-xs font-medium text-[var(--s2-ink-2)]">
                  <Icon name="server" size="xs" class="text-[var(--s2-ink-3)]" />
                  <span class="truncate">{{ t('admin.dashboard.accounts') }}</span>
                </div>
                <p class="mt-1.5 font-mono text-xl font-semibold tabular-nums text-[var(--s2-ink)]">
                  {{ stats.total_accounts }}
                </p>
                <p class="mt-0.5 flex flex-wrap items-center gap-x-2 gap-y-0.5 text-xs">
                  <span class="inline-flex items-center gap-1.5 text-[var(--s2-ink-2)]">
                    <span class="h-1.5 w-1.5 rounded-full bg-emerald-500"></span>
                    <span class="tabular-nums">{{ stats.normal_accounts }} {{ t('common.active') }}</span>
                  </span>
                  <span v-if="stats.error_accounts > 0" class="inline-flex items-center gap-1 font-medium text-rose-500 dark:text-rose-400">
                    <span class="h-1.5 w-1.5 rounded-full bg-rose-500"></span>
                    <span class="tabular-nums">{{ stats.error_accounts }} {{ t('common.error') }}</span>
                  </span>
                </p>
              </div>

              <!-- Performance (RPM/TPM) -->
              <div class="min-w-0">
                <div class="flex items-center gap-1.5 text-xs font-medium text-[var(--s2-ink-2)]">
                  <Icon name="bolt" size="xs" class="text-[var(--s2-ink-3)]" />
                  <span class="truncate">{{ t('admin.dashboard.performance') }}</span>
                </div>
                <div class="mt-1.5 flex items-baseline gap-1.5">
                  <span class="font-mono text-xl font-semibold tabular-nums text-[var(--s2-ink)]">
                    {{ formatTokens(stats.rpm) }}
                  </span>
                  <span class="text-[11px] font-medium text-[var(--s2-ink-3)]">RPM</span>
                </div>
                <p class="mt-0.5 font-mono text-xs tabular-nums text-[var(--s2-accent)]">
                  {{ formatTokens(stats.tpm) }}
                  <span class="font-sans text-[var(--s2-ink-3)]">TPM</span>
                </p>
              </div>

              <!-- Today Requests -->
              <div class="min-w-0">
                <div class="flex items-center gap-1.5 text-xs font-medium text-[var(--s2-ink-2)]">
                  <Icon name="chart" size="xs" class="text-[var(--s2-ink-3)]" />
                  <span class="truncate">{{ t('admin.dashboard.todayRequests') }}</span>
                </div>
                <p class="mt-1.5 font-mono text-xl font-semibold tabular-nums text-[var(--s2-ink)]">
                  {{ formatNumber(stats.today_requests) }}
                </p>
                <p class="mt-0.5 truncate text-xs tabular-nums text-[var(--s2-ink-3)]">
                  {{ t('common.total') }}: {{ formatNumber(stats.total_requests) }}
                </p>
              </div>

              <!-- New Users Today -->
              <div class="min-w-0">
                <div class="flex items-center gap-1.5 text-xs font-medium text-[var(--s2-ink-2)]">
                  <Icon name="userPlus" size="xs" class="text-[var(--s2-ink-3)]" />
                  <span class="truncate">{{ t('admin.dashboard.users') }}</span>
                </div>
                <p class="mt-1.5 font-mono text-xl font-semibold tabular-nums text-emerald-600 dark:text-emerald-400">
                  +{{ stats.today_new_users }}
                </p>
                <p class="mt-0.5 truncate text-xs tabular-nums text-[var(--s2-ink-3)]">
                  {{ t('common.total') }}: {{ formatNumber(stats.total_users) }}
                </p>
              </div>

              <!-- Avg Response Time -->
              <div class="min-w-0">
                <div class="flex items-center gap-1.5 text-xs font-medium text-[var(--s2-ink-2)]">
                  <Icon name="clock" size="xs" class="text-[var(--s2-ink-3)]" />
                  <span class="truncate">{{ t('admin.dashboard.avgResponse') }}</span>
                </div>
                <p class="mt-1.5 font-mono text-xl font-semibold tabular-nums text-[var(--s2-ink)]">
                  {{ formatDuration(stats.average_duration_ms) }}
                </p>
                <p class="mt-0.5 truncate text-xs tabular-nums text-[var(--s2-ink-3)]">
                  {{ stats.active_users }} {{ t('admin.dashboard.activeUsers') }}
                </p>
              </div>
            </div>
          </div>
        </div>

        <!-- Quick Actions -->
        <div class="card p-5">
          <div class="mb-2.5 flex items-center justify-between">
            <h2 class="text-[15px] font-semibold tracking-tight text-[var(--s2-ink)]">
              {{ t('admin.dashboard.quickActions') }}
            </h2>
          </div>
          <div class="grid grid-cols-1 gap-2.5 md:grid-cols-2">
            <button
              v-if="canUseBatchImage"
              type="button"
              class="group flex items-center gap-3.5 rounded-xl px-3 py-2.5 text-left transition-all duration-150 hover:bg-[var(--s2-surface)] active:scale-[0.995]"
              @click="router.push('/batch-image')"
            >
              <span class="flex h-9 w-9 shrink-0 items-center justify-center rounded-xl bg-[var(--s2-surface)] text-[var(--s2-ink-2)] transition-all duration-150 group-hover:bg-[var(--s2-panel)] group-hover:text-[var(--s2-accent)] group-hover:shadow-[var(--s2-float)]">
                <Icon name="sparkles" size="sm" :stroke-width="1.8" />
              </span>
              <span class="min-w-0 flex-1">
                <span class="block text-[13.5px] font-medium text-[var(--s2-ink)] transition-colors group-hover:text-[var(--s2-accent)]">
                  {{ t('admin.dashboard.batchImage') }}
                </span>
                <span class="mt-0.5 block truncate text-xs text-[var(--s2-ink-3)]">
                  {{ t('admin.dashboard.batchImageDesc') }}
                </span>
              </span>
              <Icon name="chevronRight" size="sm" class="shrink-0 text-[var(--s2-ink-3)]/70 transition-all duration-150 group-hover:translate-x-0.5 group-hover:text-[var(--s2-accent)]" />
            </button>
            <button
              type="button"
              class="group flex items-center gap-3.5 rounded-xl px-3 py-2.5 text-left transition-all duration-150 hover:bg-[var(--s2-surface)] active:scale-[0.995]"
              @click="router.push('/admin/groups')"
            >
              <span class="flex h-9 w-9 shrink-0 items-center justify-center rounded-xl bg-[var(--s2-surface)] text-[var(--s2-ink-2)] transition-all duration-150 group-hover:bg-[var(--s2-panel)] group-hover:text-[var(--s2-accent)] group-hover:shadow-[var(--s2-float)]">
                <Icon name="grid" size="sm" :stroke-width="1.8" />
              </span>
              <span class="min-w-0 flex-1">
                <span class="block text-[13.5px] font-medium text-[var(--s2-ink)] transition-colors group-hover:text-[var(--s2-accent)]">
                  {{ t('admin.dashboard.groupPricing') }}
                </span>
                <span class="mt-0.5 block truncate text-xs text-[var(--s2-ink-3)]">
                  {{ t('admin.dashboard.groupPricingDesc') }}
                </span>
              </span>
              <Icon name="chevronRight" size="sm" class="shrink-0 text-[var(--s2-ink-3)]/70 transition-all duration-150 group-hover:translate-x-0.5 group-hover:text-[var(--s2-accent)]" />
            </button>
          </div>
        </div>

        <!-- Charts Section -->
        <div class="space-y-4">
          <!-- Transparent Surface Filter Bar -->
          <div class="flex flex-wrap items-center justify-between gap-3">
            <div class="flex flex-wrap items-center gap-2.5">
              <DateRangePicker
                v-model:start-date="startDate"
                v-model:end-date="endDate"
                @change="onDateRangeChange"
              />
              <button
                type="button"
                @click="loadDashboardStats"
                :disabled="chartsLoading"
                class="btn btn-secondary btn-sm"
              >
                {{ t('common.refresh') }}
              </button>
            </div>
            <div class="flex items-center gap-2.5">
              <span class="text-xs font-medium text-[var(--s2-ink-2)]">
                {{ t('admin.dashboard.granularity') }}
              </span>
              <SegmentedControl
                :model-value="granularity"
                size="sm"
                :options="granularityOptions"
                @update:model-value="onGranularityChange"
              />
            </div>
          </div>

          <!-- Charts Grid -->
          <div class="grid grid-cols-1 gap-5 lg:grid-cols-2">
            <ModelDistributionChart
              :model-stats="modelStats"
              :enable-ranking-view="true"
              :ranking-items="rankingItems"
              :ranking-total-actual-cost="rankingTotalActualCost"
              :ranking-total-requests="rankingTotalRequests"
              :ranking-total-tokens="rankingTotalTokens"
              :loading="chartsLoading"
              :ranking-loading="rankingLoading"
              :ranking-error="rankingError"
              :start-date="startDate"
              :end-date="endDate"
              @ranking-click="goToUserUsage"
            />
            <TokenUsageTrend :trend-data="trendData" :loading="chartsLoading" />
          </div>

          <!-- User Usage Trend (Full Width) -->
          <div class="card p-5">
            <div class="mb-4 flex flex-wrap items-center justify-between gap-3">
              <h3 class="text-[15px] font-semibold tracking-tight text-[var(--s2-ink)]">
                {{ t('admin.dashboard.recentUsage') }} (Top 12)
              </h3>
              <div
                class="inline-flex items-center rounded-full bg-[var(--s2-fill)] p-0.5"
                role="group"
                :aria-label="t('admin.dashboard.recentUsage')"
              >
                <button
                  v-for="metric in (['tokens', 'actual_cost'] as const)"
                  :key="metric"
                  type="button"
                  class="rounded-full px-3 py-1 text-xs font-medium transition-all"
                  :class="
                    userTrendMetric === metric
                      ? 'bg-[var(--s2-panel)] text-[var(--s2-ink)] shadow-[var(--s2-float)]'
                      : 'text-[var(--s2-ink-2)] hover:text-[var(--s2-ink)]'
                  "
                  :aria-pressed="userTrendMetric === metric"
                  @click="setUserTrendMetric(metric)"
                >
                  {{ t(metric === 'tokens' ? 'admin.dashboard.tokens' : 'admin.dashboard.actualSpending') }}
                </button>
              </div>
            </div>
            <div class="h-64">
              <div v-if="userTrendLoading" class="flex h-full items-center justify-center">
                <LoadingSpinner size="md" />
              </div>
              <Line v-else-if="userTrendChartData" :data="userTrendChartData" :options="lineOptions" />
              <div
                v-else
                class="flex h-full items-center justify-center text-sm text-[var(--s2-ink-3)]"
              >
                {{ t('admin.dashboard.noDataAvailable') }}
              </div>
            </div>
          </div>
        </div>
      </template>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import { useAppStore } from '@/stores/app'

const { t } = useI18n()
import { adminAPI } from '@/api/admin'
import type {
  DashboardStats,
  TrendDataPoint,
  ModelStat,
  UserUsageTrendPoint,
  UserSpendingRankingItem
} from '@/types'
import AppLayout from '@/components/layout/AppLayout.vue'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import Icon from '@/components/icons/Icon.vue'
import DateRangePicker from '@/components/common/DateRangePicker.vue'
import SegmentedControl from '@/components/common/SegmentedControl.vue'
import ModelDistributionChart from '@/components/charts/ModelDistributionChart.vue'
import TokenUsageTrend from '@/components/charts/TokenUsageTrend.vue'
import { useBatchImageAccess } from '@/composables/useBatchImageAccess'

import {
  Chart as ChartJS,
  CategoryScale,
  LinearScale,
  PointElement,
  LineElement,
  Tooltip,
  Legend,
  Filler
} from 'chart.js'
import { Line } from 'vue-chartjs'
import { useTheme } from '@/composables/useTheme'

// Register Chart.js components
ChartJS.register(
  CategoryScale,
  LinearScale,
  PointElement,
  LineElement,
  Tooltip,
  Legend,
  Filler
)

const appStore = useAppStore()
const router = useRouter()
const { canUseBatchImage, refreshBatchImageAccess } = useBatchImageAccess()
const { isDark: isDarkMode } = useTheme()
const stats = ref<DashboardStats | null>(null)
const loading = ref(false)
const chartsLoading = ref(false)
const userTrendLoading = ref(false)
const rankingLoading = ref(false)
const rankingError = ref(false)

// Chart data
const trendData = ref<TrendDataPoint[]>([])
const modelStats = ref<ModelStat[]>([])
const userTrend = ref<UserUsageTrendPoint[]>([])
const userTrendMetric = ref<'tokens' | 'actual_cost'>('tokens')
const rankingItems = ref<UserSpendingRankingItem[]>([])
const rankingTotalActualCost = ref(0)
const rankingTotalRequests = ref(0)
const rankingTotalTokens = ref(0)
let chartLoadSeq = 0
let usersTrendLoadSeq = 0
let rankingLoadSeq = 0
const rankingLimit = 12

// Helper function to format date in local timezone
const formatLocalDate = (date: Date): string => {
  return `${date.getFullYear()}-${String(date.getMonth() + 1).padStart(2, '0')}-${String(date.getDate()).padStart(2, '0')}`
}

const getLast24HoursRangeDates = (): { start: string; end: string } => {
  const end = new Date()
  const start = new Date(end.getTime() - 24 * 60 * 60 * 1000)
  return {
    start: formatLocalDate(start),
    end: formatLocalDate(end)
  }
}

// Date range
const granularity = ref<'day' | 'hour'>('hour')
const defaultRange = getLast24HoursRangeDates()
const startDate = ref(defaultRange.start)
const endDate = ref(defaultRange.end)

// Granularity options for SegmentedControl
const granularityOptions = computed(() => [
  { value: 'day', label: t('admin.dashboard.day') },
  { value: 'hour', label: t('admin.dashboard.hour') }
])

const onGranularityChange = (val: string | number) => {
  const next = val === 'hour' ? 'hour' : 'day'
  if (granularity.value === next) return
  granularity.value = next
  loadChartData()
}

// Chart colors
const chartColors = computed(() => ({
  text: isDarkMode.value ? '#9ca0ab' : '#5a606c',
  grid: isDarkMode.value ? 'rgba(255, 255, 255, 0.06)' : 'rgba(22, 23, 29, 0.06)'
}))

// Line chart options (for user trend chart)
const lineOptions = computed(() => ({
  responsive: true,
  maintainAspectRatio: false,
  interaction: {
    intersect: false,
    mode: 'index' as const
  },
  plugins: {
    legend: {
      position: 'top' as const,
      labels: {
        color: chartColors.value.text,
        usePointStyle: true,
        pointStyle: 'circle',
        boxWidth: 6,
        boxHeight: 6,
        padding: 14,
        font: {
          size: 11
        }
      }
    },
    tooltip: {
      itemSort: (a: any, b: any) => {
        const aValue = typeof a?.raw === 'number' ? a.raw : Number(a?.parsed?.y ?? 0)
        const bValue = typeof b?.raw === 'number' ? b.raw : Number(b?.parsed?.y ?? 0)
        return bValue - aValue
      },
      callbacks: {
        label: (context: any) => {
          return `${context.dataset.label}: ${formatUserTrendValue(Number(context.raw))}`
        }
      }
    }
  },
  scales: {
    x: {
      border: {
        display: false
      },
      grid: {
        display: false
      },
      ticks: {
        color: chartColors.value.text,
        font: {
          size: 10
        }
      }
    },
    y: {
      border: {
        display: false
      },
      grid: {
        color: chartColors.value.grid
      },
      ticks: {
        color: chartColors.value.text,
        font: {
          size: 10
        },
        callback: (value: string | number) => formatUserTrendValue(Number(value))
      }
    }
  }
}))

// User trend chart data
const userTrendChartData = computed(() => {
  if (!userTrend.value?.length) return null

  const getDisplayName = (point: UserUsageTrendPoint): string => {
    const username = point.username?.trim()
    if (username) {
      return username
    }

    const email = point.email?.trim()
    if (email) {
      return email
    }

    return t('admin.redeem.userPrefix', { id: point.user_id })
  }

  // Group by user_id to avoid merging different users with the same display name
  const userGroups = new Map<number, { name: string; data: Map<string, number> }>()
  const allDates = new Set<string>()

  userTrend.value.forEach((point) => {
    allDates.add(point.date)
    const key = point.user_id
    if (!userGroups.has(key)) {
      userGroups.set(key, { name: getDisplayName(point), data: new Map() })
    }
    userGroups.get(key)!.data.set(point.date, userTrendMetric.value === 'tokens' ? point.tokens : point.actual_cost)
  })

  const sortedDates = Array.from(allDates).sort()
  const colors = [
    '#375EE7',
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

  const datasets = Array.from(userGroups.values()).map((group, idx) => ({
    label: group.name,
    data: sortedDates.map((date) => group.data.get(date) || 0),
    borderColor: colors[idx % colors.length],
    backgroundColor: `${colors[idx % colors.length]}20`,
    borderWidth: 2,
    pointRadius: 0,
    pointHoverRadius: 4,
    fill: false,
    tension: 0.35
  }))

  return {
    labels: sortedDates,
    datasets
  }
})

// Format helpers
const formatUserTrendValue = (value: number): string =>
  userTrendMetric.value === 'tokens' ? formatTokens(value) : `$${formatCost(value)}`

const formatTokens = (value: number | undefined): string => {
  if (value === undefined || value === null) return '0'
  if (value >= 1_000_000_000) {
    return `${(value / 1_000_000_000).toFixed(2)}B`
  } else if (value >= 1_000_000) {
    return `${(value / 1_000_000).toFixed(2)}M`
  } else if (value >= 1_000) {
    return `${(value / 1_000).toFixed(2)}K`
  }
  return value.toLocaleString()
}

const toFiniteNumber = (value: unknown): number => {
  const numberValue = Number(value)
  return Number.isFinite(numberValue) ? numberValue : 0
}

const formatNumber = (value: number | null | undefined): string => {
  return toFiniteNumber(value).toLocaleString()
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

const formatDuration = (ms: number): string => {
  if (ms >= 1000) {
    return `${(ms / 1000).toFixed(2)}s`
  }
  return `${Math.round(ms)}ms`
}

const goToUserUsage = (item: UserSpendingRankingItem) => {
  void router.push({
    path: '/admin/usage',
    query: {
      user_id: String(item.user_id),
      start_date: startDate.value,
      end_date: endDate.value
    }
  })
}

// Date range change handler
const onDateRangeChange = (range: {
  startDate: string
  endDate: string
  preset: string | null
}) => {
  // Auto-select granularity based on date range
  const start = new Date(range.startDate)
  const end = new Date(range.endDate)
  const daysDiff = Math.ceil((end.getTime() - start.getTime()) / (1000 * 60 * 60 * 24))

  // If range is 1 day, use hourly granularity
  if (daysDiff <= 1) {
    granularity.value = 'hour'
  } else {
    granularity.value = 'day'
  }

  loadChartData()
}

// Load data
const loadDashboardSnapshot = async (includeStats: boolean) => {
  const currentSeq = ++chartLoadSeq
  if (includeStats && !stats.value) {
    loading.value = true
  }
  chartsLoading.value = true
  try {
    const response = await adminAPI.dashboard.getSnapshotV2({
      start_date: startDate.value,
      end_date: endDate.value,
      granularity: granularity.value,
      include_stats: includeStats,
      include_trend: true,
      include_model_stats: true,
      include_group_stats: false,
      include_users_trend: false
    })
    if (currentSeq !== chartLoadSeq) return
    if (includeStats && response.stats) {
      stats.value = response.stats
    }
    trendData.value = response.trend || []
    modelStats.value = response.models || []
  } catch (error) {
    if (currentSeq !== chartLoadSeq) return
    appStore.showError(t('admin.dashboard.failedToLoad'))
    console.error('Error loading dashboard snapshot:', error)
  } finally {
    if (currentSeq === chartLoadSeq) {
      loading.value = false
      chartsLoading.value = false
    }
  }
}

const setUserTrendMetric = (metric: 'tokens' | 'actual_cost') => {
  if (userTrendMetric.value === metric) return
  userTrendMetric.value = metric
  userTrend.value = []
  loadUsersTrend()
}

const loadUsersTrend = async () => {
  const currentSeq = ++usersTrendLoadSeq
  userTrendLoading.value = true
  try {
    const response = await adminAPI.dashboard.getUserUsageTrend({
      start_date: startDate.value,
      end_date: endDate.value,
      granularity: granularity.value,
      limit: 12,
      metric: userTrendMetric.value
    })
    if (currentSeq !== usersTrendLoadSeq) return
    userTrend.value = response.trend || []
  } catch (error) {
    if (currentSeq !== usersTrendLoadSeq) return
    console.error('Error loading users trend:', error)
    userTrend.value = []
  } finally {
    if (currentSeq === usersTrendLoadSeq) {
      userTrendLoading.value = false
    }
  }
}

const loadUserSpendingRanking = async () => {
  const currentSeq = ++rankingLoadSeq
  rankingLoading.value = true
  rankingError.value = false
  try {
    const response = await adminAPI.dashboard.getUserSpendingRanking({
      start_date: startDate.value,
      end_date: endDate.value,
      limit: rankingLimit
    })
    if (currentSeq !== rankingLoadSeq) return
    rankingItems.value = response.ranking || []
    rankingTotalActualCost.value = response.total_actual_cost || 0
    rankingTotalRequests.value = response.total_requests || 0
    rankingTotalTokens.value = response.total_tokens || 0
  } catch (error) {
    if (currentSeq !== rankingLoadSeq) return
    console.error('Error loading user spending ranking:', error)
    rankingItems.value = []
    rankingTotalActualCost.value = 0
    rankingTotalRequests.value = 0
    rankingTotalTokens.value = 0
    rankingError.value = true
  } finally {
    if (currentSeq === rankingLoadSeq) {
      rankingLoading.value = false
    }
  }
}

const loadDashboardStats = async () => {
  await Promise.all([
    loadDashboardSnapshot(true),
    loadUsersTrend(),
    loadUserSpendingRanking()
  ])
}

const loadChartData = async () => {
  await Promise.all([
    loadDashboardSnapshot(false),
    loadUsersTrend(),
    loadUserSpendingRanking()
  ])
}

onMounted(() => {
  void refreshBatchImageAccess()
  loadDashboardStats()
})
</script>

<style scoped>
</style>
