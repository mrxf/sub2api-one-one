<template>
  <div class="card p-5">
    <div class="mb-4 flex flex-wrap items-center justify-between gap-2.5">
      <h3 class="text-[15px] font-semibold tracking-tight text-[var(--s2-ink)]">
        {{ title || t('usage.endpointDistribution') }}
      </h3>
      <div class="flex flex-wrap items-center justify-end gap-2">
        <div
          v-if="showSourceToggle"
          class="inline-flex rounded-full bg-[var(--s2-fill)] p-0.5"
        >
          <button
            type="button"
            class="rounded-full px-2.5 py-1 text-xs font-medium transition-all"
            :class="source === 'inbound'
              ? 'bg-[var(--s2-panel)] text-[var(--s2-ink)] shadow-[var(--s2-float)]'
              : 'text-[var(--s2-ink-2)] hover:text-[var(--s2-ink)]'"
            @click="emit('update:source', 'inbound')"
          >
            {{ t('usage.inbound') }}
          </button>
          <button
            type="button"
            class="rounded-full px-2.5 py-1 text-xs font-medium transition-all"
            :class="source === 'upstream'
              ? 'bg-[var(--s2-panel)] text-[var(--s2-ink)] shadow-[var(--s2-float)]'
              : 'text-[var(--s2-ink-2)] hover:text-[var(--s2-ink)]'"
            @click="emit('update:source', 'upstream')"
          >
            {{ t('usage.upstream') }}
          </button>
          <button
            type="button"
            class="rounded-full px-2.5 py-1 text-xs font-medium transition-all"
            :class="source === 'path'
              ? 'bg-[var(--s2-panel)] text-[var(--s2-ink)] shadow-[var(--s2-float)]'
              : 'text-[var(--s2-ink-2)] hover:text-[var(--s2-ink)]'"
            @click="emit('update:source', 'path')"
          >
            {{ t('usage.path') }}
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
      </div>
    </div>
    <div v-if="loading" class="flex h-48 items-center justify-center">
      <LoadingSpinner />
    </div>
    <div v-else-if="displayEndpointStats.length > 0 && chartData" class="flex flex-col items-center sm:flex-row sm:items-start" :class="showAccountCost ? 'gap-4' : 'gap-5'">
      <div class="shrink-0 self-center" :class="showAccountCost ? 'h-32 w-32' : 'h-40 w-40'">
        <Doughnut :data="chartData" :options="doughnutOptions" />
      </div>
      <div class="max-h-52 w-full min-w-0 flex-1 overflow-auto">
        <table class="w-full" :class="showAccountCost ? 'text-[11px]' : 'text-xs'">
          <thead>
            <tr class="text-[var(--s2-ink-3)]">
              <th class="pb-2 pr-1.5 text-left font-medium">{{ t('usage.endpoint') }}</th>
              <th :class="showAccountCost ? 'px-1' : 'px-1.5'" class="whitespace-nowrap pb-2 text-right font-medium">{{ t('admin.dashboard.requests') }}</th>
              <th :class="showAccountCost ? 'px-1' : 'px-1.5'" class="whitespace-nowrap pb-2 text-right font-medium">{{ t('admin.dashboard.tokens') }}</th>
              <th :class="showAccountCost ? 'px-1' : 'px-1.5'" class="whitespace-nowrap pb-2 text-right font-medium">{{ t('admin.dashboard.actual') }}</th>
              <th v-if="showAccountCost" class="whitespace-nowrap px-1 pb-2 text-right font-medium">{{ t('admin.dashboard.accountCost') }}</th>
              <th :class="showAccountCost ? 'pl-1' : 'pl-1.5'" class="whitespace-nowrap pb-2 text-right font-medium">{{ t('admin.dashboard.standard') }}</th>
            </tr>
          </thead>
          <tbody>
            <template v-for="(item, idx) in displayEndpointStats" :key="item.endpoint">
              <tr
                class="border-t border-[var(--s2-hair)] transition-colors"
                :class="enableBreakdown ? 'cursor-pointer hover:bg-[var(--s2-fill)]' : ''"
                @click="enableBreakdown && toggleBreakdown(item.endpoint)"
              >
                <td
                  class="truncate py-2 pr-1.5 font-mono font-medium"
                  :class="[
                    showAccountCost ? 'max-w-[110px]' : 'max-w-[160px]',
                    enableBreakdown ? 'text-[var(--s2-accent)]' : 'text-[var(--s2-ink)]'
                  ]"
                  :title="item.endpoint"
                >
                  <span class="inline-flex min-w-0 max-w-full items-center gap-1.5">
                    <span
                      class="h-2 w-2 shrink-0 rounded-full"
                      :style="{ background: chartColors[idx % chartColors.length] }"
                    />
                    <svg v-if="enableBreakdown && expandedKey === item.endpoint" class="h-3 w-3 shrink-0 opacity-70" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 9l-7 7-7-7"/></svg>
                    <svg v-else-if="enableBreakdown" class="h-3 w-3 shrink-0 opacity-50" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 5l7 7-7 7"/></svg>
                    <span class="truncate">{{ item.endpoint }}</span>
                  </span>
                </td>
                <td :class="showAccountCost ? 'px-1' : 'px-1.5'" class="whitespace-nowrap py-2 text-right font-mono tabular-nums text-[var(--s2-ink-2)]">
                  {{ formatNumber(item.requests) }}
                </td>
                <td :class="showAccountCost ? 'px-1' : 'px-1.5'" class="whitespace-nowrap py-2 text-right font-mono tabular-nums text-[var(--s2-ink-2)]">
                  {{ formatTokens(item.total_tokens) }}
                </td>
                <td :class="showAccountCost ? 'px-1' : 'px-1.5'" class="whitespace-nowrap py-2 text-right font-mono font-medium tabular-nums text-[var(--s2-ink)]">
                  ${{ formatCost(item.actual_cost) }}
                </td>
                <td v-if="showAccountCost" class="whitespace-nowrap px-1 py-2 text-right font-mono tabular-nums text-amber-600/90 dark:text-amber-400/90">
                  ${{ formatCost(item.account_cost ?? 0) }}
                </td>
                <td :class="showAccountCost ? 'pl-1' : 'pl-1.5'" class="whitespace-nowrap py-2 text-right font-mono tabular-nums text-[var(--s2-ink-3)]">
                  ${{ formatCost(item.cost) }}
                </td>
              </tr>
              <tr v-if="expandedKey === item.endpoint">
                <td :colspan="showAccountCost ? 6 : 5" class="p-0">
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
    <div v-else class="flex h-48 items-center justify-center text-sm text-[var(--s2-ink-3)]">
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
import type { EndpointStat, UserBreakdownItem } from '@/types'
import { getUserBreakdown } from '@/api/admin/dashboard'

ChartJS.register(ArcElement, Tooltip, Legend)

const { t } = useI18n()

type DistributionMetric = 'tokens' | 'actual_cost'
type EndpointSource = 'inbound' | 'upstream' | 'path'

const props = withDefaults(
  defineProps<{
    endpointStats: EndpointStat[]
    upstreamEndpointStats?: EndpointStat[]
    endpointPathStats?: EndpointStat[]
    loading?: boolean
    title?: string
    metric?: DistributionMetric
    source?: EndpointSource
    showMetricToggle?: boolean
    showSourceToggle?: boolean
    enableBreakdown?: boolean
    showAccountCost?: boolean
    startDate?: string
    endDate?: string
    filters?: Record<string, any>
  }>(),
  {
    upstreamEndpointStats: () => [],
    endpointPathStats: () => [],
    loading: false,
    title: '',
    metric: 'tokens',
    source: 'inbound',
    showMetricToggle: false,
    showSourceToggle: false,
    enableBreakdown: true,
    showAccountCost: true
  }
)

const emit = defineEmits<{
  'update:metric': [value: DistributionMetric]
  'update:source': [value: EndpointSource]
}>()

const expandedKey = ref<string | null>(null)
const breakdownItems = ref<UserBreakdownItem[]>([])
const breakdownLoading = ref(false)

const toggleBreakdown = async (endpoint: string) => {
  if (expandedKey.value === endpoint) {
    expandedKey.value = null
    return
  }
  expandedKey.value = endpoint
  breakdownLoading.value = true
  breakdownItems.value = []
  try {
    const res = await getUserBreakdown({
      ...props.filters,
      start_date: props.startDate,
      end_date: props.endDate,
      endpoint,
      endpoint_type: props.source,
    })
    breakdownItems.value = res.users || []
  } catch {
    breakdownItems.value = []
  } finally {
    breakdownLoading.value = false
  }
}

const chartColors = [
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

const displayEndpointStats = computed(() => {
  const sourceStats = props.source === 'upstream'
    ? props.upstreamEndpointStats
    : props.source === 'path'
      ? props.endpointPathStats
      : props.endpointStats
  if (!sourceStats?.length) return []

  const metricKey = props.metric === 'actual_cost' ? 'actual_cost' : 'total_tokens'
  return [...sourceStats].sort((a, b) => b[metricKey] - a[metricKey])
})

const chartData = computed(() => {
  if (!displayEndpointStats.value?.length) return null

  return {
    labels: displayEndpointStats.value.map((item) => item.endpoint),
    datasets: [
      {
        data: displayEndpointStats.value.map((item) =>
          props.metric === 'actual_cost' ? item.actual_cost : item.total_tokens
        ),
        backgroundColor: displayEndpointStats.value.map((_, i) => chartColors[i % chartColors.length]),
        borderWidth: 0
      }
    ]
  }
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
  return value.toLocaleString()
}

const formatCost = (value: number): string => {
  if (value >= 1000) {
    return (value / 1000).toFixed(2) + 'K'
  } else if (value >= 1) {
    return value.toFixed(2)
  } else if (value >= 0.01) {
    return value.toFixed(3)
  }
  return value.toFixed(4)
}
</script>
