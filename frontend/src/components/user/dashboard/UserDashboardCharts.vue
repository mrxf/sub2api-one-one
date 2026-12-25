<template>
  <div class="space-y-4">
    <!-- Surface Filter Bar -->
    <div class="flex flex-wrap items-center justify-between gap-3">
      <div class="flex flex-wrap items-center gap-2.5">
        <DateRangePicker
          :start-date="startDate"
          :end-date="endDate"
          @update:startDate="$emit('update:startDate', $event)"
          @update:endDate="$emit('update:endDate', $event)"
          @change="$emit('dateRangeChange', $event)"
        />
        <button
          type="button"
          @click="$emit('refresh')"
          :disabled="loading"
          class="btn btn-secondary btn-sm"
        >
          {{ t('common.refresh') }}
        </button>
      </div>
      <div class="flex items-center gap-2.5">
        <span class="text-xs font-medium text-[var(--s2-ink-2)]">{{ t('dashboard.granularity') }}</span>
        <SegmentedControl
          :model-value="granularity"
          size="sm"
          :options="granularityOptions"
          @update:model-value="handleGranularityChange"
        />
      </div>
    </div>

    <!-- Asymmetric 5 : 7 Charts Grid -->
    <div class="grid grid-cols-1 gap-5 lg:grid-cols-12">
      <!-- Model Distribution Chart -->
      <div class="card relative overflow-hidden p-5 lg:col-span-5">
        <div
          v-if="loading"
          class="absolute inset-0 z-10 flex items-center justify-center bg-[var(--s2-panel)]/70 backdrop-blur-sm"
        >
          <LoadingSpinner size="md" />
        </div>
        <h3 class="mb-4 text-[15px] font-semibold tracking-tight text-[var(--s2-ink)]">
          {{ t('dashboard.modelDistribution') }}
        </h3>
        <div class="flex flex-col items-center gap-4 sm:flex-row sm:gap-5">
          <div class="h-44 w-44 shrink-0">
            <Doughnut v-if="modelData" :data="modelData" :options="doughnutOptions" />
            <div v-else class="flex h-full items-center justify-center text-sm text-[var(--s2-ink-3)]">
              {{ t('dashboard.noDataAvailable') }}
            </div>
          </div>
          <div class="max-h-52 w-full min-w-0 flex-1 overflow-auto">
            <table class="w-full text-xs">
              <thead>
                <tr class="text-[var(--s2-ink-3)]">
                  <th class="pb-2 text-left font-medium">{{ t('dashboard.model') }}</th>
                  <th class="pb-2 text-right font-medium">{{ t('dashboard.tokens') }}</th>
                  <th class="pb-2 text-right font-medium">{{ t('dashboard.actual') }}</th>
                </tr>
              </thead>
              <tbody>
                <tr
                  v-for="(model, idx) in models"
                  :key="model.model"
                  class="border-t border-[var(--s2-hair)]"
                >
                  <td
                    class="max-w-[120px] truncate py-2 font-medium text-[var(--s2-ink)]"
                    :title="model.model"
                  >
                    <span class="inline-flex items-center gap-1.5">
                      <span
                        class="h-2 w-2 shrink-0 rounded-full"
                        :style="{ background: CHART_PALETTE[idx % CHART_PALETTE.length] }"
                      />
                      <span class="truncate">{{ model.model }}</span>
                    </span>
                  </td>
                  <td class="py-2 text-right font-mono tabular-nums text-[var(--s2-ink-2)]">
                    {{ formatTokens(model.total_tokens) }}
                  </td>
                  <td class="py-2 text-right font-mono tabular-nums text-[var(--s2-ink)]">
                    <span :title="`${t('dashboard.actual')} / ${t('dashboard.standard')}: $${formatCost(model.cost)}`">
                      ${{ formatCost(model.actual_cost) }}
                    </span>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
      </div>

      <!-- Token Usage Trend Chart -->
      <div class="lg:col-span-7">
        <TokenUsageTrend :trend-data="trend" :loading="loading" />
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import DateRangePicker from '@/components/common/DateRangePicker.vue'
import SegmentedControl from '@/components/common/SegmentedControl.vue'
import { Doughnut } from 'vue-chartjs'
import TokenUsageTrend from '@/components/charts/TokenUsageTrend.vue'
import type { TrendDataPoint, ModelStat } from '@/types'
import { formatCostFixed as formatCost, formatTokensK as formatTokens } from '@/utils/format'
import { Chart as ChartJS, CategoryScale, LinearScale, PointElement, LineElement, ArcElement, Title, Tooltip, Legend, Filler } from 'chart.js'
ChartJS.register(CategoryScale, LinearScale, PointElement, LineElement, ArcElement, Title, Tooltip, Legend, Filler)

const props = defineProps<{ loading: boolean, startDate: string, endDate: string, granularity: string, trend: TrendDataPoint[], models: ModelStat[] }>()
const emit = defineEmits(['update:startDate', 'update:endDate', 'update:granularity', 'dateRangeChange', 'granularityChange', 'refresh'])
const { t } = useI18n()

const CHART_PALETTE = ['#375EE7', '#087BB4', '#7363B9', '#1F9B6E', '#BA852F', '#C85060', '#4B6FB8', '#6E788A']

const granularityOptions = computed(() => [
  { value: 'day', label: t('dashboard.day') },
  { value: 'hour', label: t('dashboard.hour') }
])

const handleGranularityChange = (val: string | number) => {
  emit('update:granularity', String(val))
  emit('granularityChange')
}

const modelData = computed(() => !props.models?.length ? null : {
  labels: props.models.map((m: ModelStat) => m.model),
  datasets: [{
    data: props.models.map((m: ModelStat) => m.total_tokens),
    backgroundColor: props.models.map((_: ModelStat, i: number) => CHART_PALETTE[i % CHART_PALETTE.length]),
    borderWidth: 0
  }]
})

const doughnutOptions = {
  responsive: true,
  maintainAspectRatio: false,
  cutout: '68%',
  plugins: {
    legend: { display: false },
    tooltip: {
      callbacks: {
        label: (context: any) => `${context.label}: ${formatTokens(context.parsed)} tokens`
      }
    }
  }
}
</script>
