<template>
  <div class="card p-5">
    <div class="mb-4 flex flex-wrap items-center justify-between gap-2.5">
      <h3 class="text-[15px] font-semibold tracking-tight text-[var(--s2-ink)]">
        {{ t('admin.dashboard.groupDistribution') }}
      </h3>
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
    <div v-if="loading" class="flex h-48 items-center justify-center">
      <LoadingSpinner />
    </div>
    <div v-else-if="displayGroupStats.length > 0 && chartData" class="flex flex-col items-center sm:flex-row sm:items-start" :class="showAccountCost ? 'gap-4' : 'gap-5'">
      <div class="shrink-0 self-center" :class="showAccountCost ? 'h-32 w-32' : 'h-40 w-40'">
        <Doughnut :data="chartData" :options="doughnutOptions" />
      </div>
      <div class="max-h-52 w-full min-w-0 flex-1 overflow-auto">
        <table class="w-full" :class="showAccountCost ? 'text-[11px]' : 'text-xs'">
          <thead>
            <tr class="text-[var(--s2-ink-3)]">
              <th class="pb-2 pr-1.5 text-left font-medium">{{ t('admin.dashboard.group') }}</th>
              <th :class="showAccountCost ? 'px-1' : 'px-1.5'" class="whitespace-nowrap pb-2 text-right font-medium">{{ t('admin.dashboard.requests') }}</th>
              <th :class="showAccountCost ? 'px-1' : 'px-1.5'" class="whitespace-nowrap pb-2 text-right font-medium">{{ t('admin.dashboard.tokens') }}</th>
              <th :class="showAccountCost ? 'px-1' : 'px-1.5'" class="whitespace-nowrap pb-2 text-right font-medium">{{ t('admin.dashboard.actual') }}</th>
              <th v-if="showAccountCost" class="whitespace-nowrap px-1 pb-2 text-right font-medium">{{ t('admin.dashboard.accountCost') }}</th>
              <th :class="showAccountCost ? 'pl-1' : 'pl-1.5'" class="whitespace-nowrap pb-2 text-right font-medium">{{ t('admin.dashboard.standard') }}</th>
            </tr>
          </thead>
          <tbody>
            <template v-for="(group, idx) in displayGroupStats" :key="group.group_id">
              <tr
                class="border-t border-[var(--s2-hair)] transition-colors"
                :class="enableBreakdown && group.group_id > 0 ? 'cursor-pointer hover:bg-[var(--s2-fill)]' : ''"
                @click="enableBreakdown && group.group_id > 0 && toggleBreakdown('group', group.group_id)"
              >
                <td
                  class="truncate py-2 pr-1.5 font-medium"
                  :class="[
                    showAccountCost ? 'max-w-[104px]' : 'max-w-[130px]',
                    enableBreakdown && group.group_id > 0 ? 'text-[var(--s2-accent)]' : 'text-[var(--s2-ink)]'
                  ]"
                  :title="group.group_name || String(group.group_id)"
                >
                  <span class="inline-flex min-w-0 max-w-full items-center gap-1.5">
                    <span
                      class="h-2 w-2 shrink-0 rounded-full"
                      :style="{ background: chartColors[idx % chartColors.length] }"
                    />
                    <svg v-if="enableBreakdown && group.group_id > 0 && expandedKey === `group-${group.group_id}`" class="h-3 w-3 shrink-0 opacity-70" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 9l-7 7-7-7"/></svg>
                    <svg v-else-if="enableBreakdown && group.group_id > 0" class="h-3 w-3 shrink-0 opacity-50" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 5l7 7-7 7"/></svg>
                    <span class="truncate">{{ group.group_name || t('admin.dashboard.noGroup') }}</span>
                  </span>
                </td>
                <td :class="showAccountCost ? 'px-1' : 'px-1.5'" class="whitespace-nowrap py-2 text-right font-mono tabular-nums text-[var(--s2-ink-2)]">
                  {{ formatNumber(group.requests) }}
                </td>
                <td :class="showAccountCost ? 'px-1' : 'px-1.5'" class="whitespace-nowrap py-2 text-right font-mono tabular-nums text-[var(--s2-ink-2)]">
                  {{ formatTokens(group.total_tokens) }}
                </td>
                <td :class="showAccountCost ? 'px-1' : 'px-1.5'" class="whitespace-nowrap py-2 text-right font-mono font-medium tabular-nums text-[var(--s2-ink)]">
                  ${{ formatCost(group.actual_cost) }}
                </td>
                <td v-if="showAccountCost" class="whitespace-nowrap px-1 py-2 text-right font-mono tabular-nums text-amber-600/90 dark:text-amber-400/90">
                  ${{ formatCost(group.account_cost) }}
                </td>
                <td :class="showAccountCost ? 'pl-1' : 'pl-1.5'" class="whitespace-nowrap py-2 text-right font-mono tabular-nums text-[var(--s2-ink-3)]">
                  ${{ formatCost(group.cost) }}
                </td>
              </tr>
              <!-- User breakdown sub-rows -->
              <tr v-if="expandedKey === `group-${group.group_id}`">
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
import type { GroupStat, UserBreakdownItem } from '@/types'
import { getUserBreakdown } from '@/api/admin/dashboard'

ChartJS.register(ArcElement, Tooltip, Legend)

const { t } = useI18n()

type DistributionMetric = 'tokens' | 'actual_cost'

const props = withDefaults(defineProps<{
  groupStats: GroupStat[]
  loading?: boolean
  metric?: DistributionMetric
  showMetricToggle?: boolean
  enableBreakdown?: boolean
  showAccountCost?: boolean
  startDate?: string
  endDate?: string
  filters?: Record<string, any>
}>(), {
  loading: false,
  metric: 'tokens',
  showMetricToggle: false,
  enableBreakdown: true,
  showAccountCost: true,
})

const emit = defineEmits<{
  'update:metric': [value: DistributionMetric]
}>()

const expandedKey = ref<string | null>(null)
const breakdownItems = ref<UserBreakdownItem[]>([])
const breakdownLoading = ref(false)
const showAccountCost = computed(() => props.showAccountCost)
const distributionColspan = computed(() => showAccountCost.value ? 6 : 5)

const toggleBreakdown = async (type: string, id: number | string) => {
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
      group_id: Number(id),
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
  '#9258A4'
]

const displayGroupStats = computed(() => {
  if (!props.groupStats?.length) return []

  const metricKey = props.metric === 'actual_cost' ? 'actual_cost' : 'total_tokens'
  return [...props.groupStats].sort((a, b) => toFiniteNumber(b[metricKey]) - toFiniteNumber(a[metricKey]))
})

const chartData = computed(() => {
  if (!props.groupStats?.length) return null

  return {
    labels: displayGroupStats.value.map((g) => g.group_name || String(g.group_id)),
    datasets: [
      {
        data: displayGroupStats.value.map((g) => toFiniteNumber(props.metric === 'actual_cost' ? g.actual_cost : g.total_tokens)),
        backgroundColor: displayGroupStats.value.map((_, i) => chartColors[i % chartColors.length]),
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
  return toFiniteNumber(value).toLocaleString()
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
