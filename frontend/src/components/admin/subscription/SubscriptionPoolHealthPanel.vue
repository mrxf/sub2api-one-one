<template>
  <div class="mb-4 rounded-xl border border-gray-200 bg-white shadow-sm dark:border-dark-700 dark:bg-dark-900">
    <!-- Header Bar -->
    <div class="flex flex-wrap items-center justify-between gap-3 px-4 py-3">
      <div class="flex items-center gap-3">
        <div class="flex h-8 w-8 items-center justify-center rounded-lg bg-primary-500/12 text-primary-600 dark:bg-primary-500/18 dark:text-primary-400">
          <Icon name="server" size="sm" />
        </div>
        <div>
          <div class="flex items-center gap-2">
            <h3 class="text-sm font-semibold text-gray-900 dark:text-white">
              {{ t('admin.subscriptions.poolHealth.title') }}
            </h3>
            <span
              v-if="report && report.summary.critical_groups > 0"
              class="rounded-full bg-red-100 px-2 py-0.5 text-[11px] font-semibold text-red-700 dark:bg-red-900/40 dark:text-red-300"
            >
              {{ report.summary.critical_groups }} {{ t('admin.subscriptions.poolHealth.level.critical') }}
            </span>
            <span
              v-else-if="report && report.summary.warning_groups > 0"
              class="rounded-full bg-amber-100 px-2 py-0.5 text-[11px] font-semibold text-amber-700 dark:bg-amber-900/40 dark:text-amber-300"
            >
              {{ report.summary.warning_groups }} {{ t('admin.subscriptions.poolHealth.level.warning') }}
            </span>
          </div>
          <p class="text-xs text-gray-500 dark:text-dark-400">
            {{ t('admin.subscriptions.poolHealth.subtitle') }}
          </p>
        </div>
      </div>

      <div class="flex items-center gap-2">
        <button
          type="button"
          class="btn btn-secondary btn-sm inline-flex items-center gap-1.5"
          :disabled="loading"
          @click="loadPoolHealth"
        >
          <Icon name="refresh" size="sm" :class="{ 'animate-spin': loading }" />
          <span>{{ t('admin.subscriptions.poolHealth.refresh') }}</span>
        </button>
        <button
          type="button"
          class="btn btn-secondary btn-sm"
          @click="expanded = !expanded"
        >
          {{ expanded ? t('admin.subscriptions.poolHealth.collapse') : t('admin.subscriptions.poolHealth.expand') }}
        </button>
      </div>
    </div>

    <!-- Compact KPI Summary Strip -->
    <div
      v-if="report"
      class="grid grid-cols-2 gap-3 border-t border-gray-100 px-4 py-3 dark:border-dark-800 sm:grid-cols-4"
    >
      <div class="rounded-lg bg-gray-50 px-3 py-2 dark:bg-dark-800/70">
        <div class="text-[11px] text-gray-500 dark:text-dark-400">
          {{ t('admin.subscriptions.poolHealth.activeSeats') }}
        </div>
        <div class="mt-0.5 flex items-baseline gap-2">
          <span class="text-lg font-semibold tabular-nums text-gray-900 dark:text-white">
            {{ report.summary.active_seats }}
          </span>
          <span v-if="report.summary.heavy_seats > 0" class="text-xs text-amber-600 dark:text-amber-400">
            {{ t('admin.subscriptions.poolHealth.heavySeats') }} {{ report.summary.heavy_seats }}
          </span>
        </div>
      </div>

      <div class="rounded-lg bg-gray-50 px-3 py-2 dark:bg-dark-800/70">
        <div class="text-[11px] text-gray-500 dark:text-dark-400">
          {{ t('admin.subscriptions.poolHealth.weeklyUtilization') }}
        </div>
        <div class="mt-0.5 flex items-baseline gap-2">
          <span
            class="text-lg font-semibold tabular-nums"
            :class="utilizationTextClass(report.summary.avg_weekly_utilization_pct)"
          >
            {{ report.summary.avg_weekly_utilization_pct.toFixed(1) }}%
          </span>
          <span class="text-[11px] tabular-nums text-gray-400 dark:text-dark-400">
            ${{ report.summary.total_actual_weekly_used_usd.toFixed(1) }} / ${{ report.summary.total_committed_weekly_usd.toFixed(0) }}
          </span>
        </div>
      </div>

      <div class="rounded-lg bg-gray-50 px-3 py-2 dark:bg-dark-800/70">
        <div class="text-[11px] text-gray-500 dark:text-dark-400">
          {{ t('admin.subscriptions.poolHealth.healthyAccounts') }}
        </div>
        <div class="mt-0.5 flex items-baseline gap-2">
          <span class="text-lg font-semibold tabular-nums text-emerald-600 dark:text-emerald-400">
            {{ report.summary.total_healthy_accounts }}
          </span>
          <span v-if="report.summary.total_healthy_accounts > 0" class="text-[11px] tabular-nums text-gray-400 dark:text-dark-400">
            {{ (report.summary.active_seats / report.summary.total_healthy_accounts).toFixed(2) }}x
          </span>
        </div>
      </div>

      <div class="rounded-lg bg-gray-50 px-3 py-2 dark:bg-dark-800/70">
        <div class="text-[11px] text-gray-500 dark:text-dark-400">
          {{ t('admin.subscriptions.poolHealth.throttledSeats') }} (5h)
        </div>
        <div class="mt-0.5 flex items-baseline gap-2">
          <span
            class="text-lg font-semibold tabular-nums"
            :class="report.summary.throttled_five_hour_seats > 0 ? 'text-amber-600 dark:text-amber-400' : 'text-gray-900 dark:text-white'"
          >
            {{ report.summary.throttled_five_hour_seats }}
          </span>
        </div>
      </div>
    </div>

    <!-- Expandable Group Breakdown Table -->
    <div v-if="expanded && report" class="border-t border-gray-100 dark:border-dark-800">
      <div v-if="report.groups.length === 0" class="px-4 py-6 text-center text-xs text-gray-500 dark:text-dark-400">
        {{ t('admin.subscriptions.poolHealth.empty') }}
      </div>
      <div v-else class="overflow-x-auto">
        <table class="min-w-full divide-y divide-gray-100 text-xs dark:divide-dark-800">
          <thead class="bg-gray-50/80 dark:bg-dark-800/50">
            <tr>
              <th class="px-4 py-2.5 text-left font-medium text-gray-500 dark:text-dark-400">
                {{ t('admin.subscriptions.poolHealth.columns.group') }}
              </th>
              <th class="px-4 py-2.5 text-left font-medium text-gray-500 dark:text-dark-400">
                {{ t('admin.subscriptions.poolHealth.columns.seats') }}
              </th>
              <th class="px-4 py-2.5 text-left font-medium text-gray-500 dark:text-dark-400">
                {{ t('admin.subscriptions.poolHealth.columns.weekly') }}
              </th>
              <th class="px-4 py-2.5 text-left font-medium text-gray-500 dark:text-dark-400">
                {{ t('admin.subscriptions.poolHealth.columns.fiveHour') }}
              </th>
              <th class="px-4 py-2.5 text-left font-medium text-gray-500 dark:text-dark-400">
                {{ t('admin.subscriptions.poolHealth.columns.accounts') }}
              </th>
              <th class="px-4 py-2.5 text-left font-medium text-gray-500 dark:text-dark-400">
                {{ t('admin.subscriptions.poolHealth.columns.status') }}
              </th>
            </tr>
          </thead>
          <tbody class="divide-y divide-gray-100 dark:divide-dark-800">
            <tr
              v-for="item in report.groups"
              :key="item.group_id"
              class="hover:bg-gray-50/70 dark:hover:bg-dark-800/40"
            >
              <td class="px-4 py-2.5">
                <div class="flex items-center gap-2">
                  <button
                    type="button"
                    class="font-medium text-gray-900 hover:text-primary-600 hover:underline dark:text-white dark:hover:text-primary-400"
                    :title="t('admin.subscriptions.poolHealth.filterGroup')"
                    @click="emit('select-group', item.group_id)"
                  >
                    {{ item.group_name }}
                  </button>
                  <span
                    v-if="item.hide_usd_quota"
                    class="rounded bg-primary-50 px-1.5 py-0.5 text-[10px] font-medium text-primary-700 dark:bg-primary-900/30 dark:text-primary-300"
                  >
                    {{ t('admin.subscriptions.poolHealth.managedTag') }}
                  </span>
                </div>
                <div class="mt-0.5 text-[11px] text-gray-400 dark:text-dark-400">
                  {{ item.platform }}
                  <span v-if="item.five_hour_limit_usd"> · 5h ${{ item.five_hour_limit_usd }}</span>
                  <span v-if="item.weekly_limit_usd"> · 7d ${{ item.weekly_limit_usd }}</span>
                </div>
              </td>
              <td class="px-4 py-2.5 tabular-nums">
                <div class="font-medium text-gray-900 dark:text-white">
                  {{ item.active_seats }}
                </div>
                <div v-if="item.heavy_seats > 0" class="text-[11px] text-amber-600 dark:text-amber-400">
                  {{ t('admin.subscriptions.poolHealth.heavySeats') }}: {{ item.heavy_seats }}
                </div>
              </td>
              <td class="px-4 py-2.5">
                <div class="flex items-center gap-2">
                  <div class="h-1.5 w-20 overflow-hidden rounded-full bg-gray-200 dark:bg-dark-700">
                    <div
                      class="h-full rounded-full"
                      :class="utilizationBarClass(item.avg_weekly_utilization_pct)"
                      :style="{ width: `${Math.min(100, item.avg_weekly_utilization_pct)}%` }"
                    ></div>
                  </div>
                  <span class="font-medium tabular-nums" :class="utilizationTextClass(item.avg_weekly_utilization_pct)">
                    {{ item.avg_weekly_utilization_pct.toFixed(1) }}%
                  </span>
                </div>
                <div class="mt-0.5 text-[11px] tabular-nums text-gray-400 dark:text-dark-400">
                  ${{ item.actual_weekly_used_usd.toFixed(2) }} / ${{ item.committed_weekly_usd.toFixed(0) }}
                </div>
              </td>
              <td class="px-4 py-2.5 tabular-nums">
                <div class="text-gray-800 dark:text-gray-200">
                  ${{ item.actual_five_hour_used_usd.toFixed(2) }}
                  <span class="text-gray-400">({{ item.active_five_hour_seats }})</span>
                </div>
                <div v-if="item.throttled_five_hour_seats > 0" class="text-[11px] text-amber-600 dark:text-amber-400">
                  {{ t('admin.subscriptions.poolHealth.throttledSeats') }}: {{ item.throttled_five_hour_seats }}
                </div>
              </td>
              <td class="px-4 py-2.5 tabular-nums">
                <div>
                  <span class="font-semibold text-emerald-600 dark:text-emerald-400">{{ item.healthy_accounts }}</span>
                  <span class="text-gray-400"> / {{ item.total_accounts }}</span>
                  <span v-if="item.rate_limited_accounts > 0" class="ml-1 text-amber-600 dark:text-amber-400">
                    ({{ item.rate_limited_accounts }} 429)
                  </span>
                  <span v-if="item.error_accounts > 0" class="ml-1 text-red-600 dark:text-red-400">
                    ({{ item.error_accounts }} err)
                  </span>
                </div>
                <div class="mt-0.5 text-[11px] text-gray-400 dark:text-dark-400">
                  {{ t('admin.subscriptions.poolHealth.seatRatio') }}:
                  <span class="font-medium text-gray-700 dark:text-gray-300">
                    {{ item.healthy_accounts > 0 ? `${item.seats_per_healthy_account.toFixed(2)}x` : '∞' }}
                  </span>
                </div>
                <div
                  v-if="item.platform_breakdown && item.platform_breakdown.length > 0"
                  class="mt-1.5 flex flex-wrap gap-1"
                >
                  <span
                    v-for="pb in item.platform_breakdown"
                    :key="pb.platform"
                    class="inline-flex items-center gap-1 rounded-md border px-1.5 py-0.5 text-[10px] font-medium"
                    :class="
                      pb.total_accounts > 0 && pb.healthy_accounts === 0
                        ? 'border-red-300 bg-red-50 text-red-700 dark:border-red-800/70 dark:bg-red-950/40 dark:text-red-300'
                        : 'border-gray-200 bg-gray-50 text-gray-700 dark:border-dark-700 dark:bg-dark-800 dark:text-gray-300'
                    "
                  >
                    <span>{{ platformDisplayLabel(pb.platform) }}</span>
                    <span class="tabular-nums">{{ pb.healthy_accounts }}/{{ pb.total_accounts }}</span>
                    <span v-if="pb.weekly_share_pct > 0" class="text-gray-400 dark:text-dark-400">
                      · {{ pb.weekly_share_pct.toFixed(0) }}%
                    </span>
                  </span>
                </div>
              </td>
              <td class="px-4 py-2.5">
                <span
                  class="inline-flex rounded-full px-2 py-0.5 text-[11px] font-semibold"
                  :class="levelBadgeClass(item.health_level)"
                >
                  {{ t(`admin.subscriptions.poolHealth.level.${item.health_level}`) }}
                </span>
                <div v-if="item.alert_reasons.length > 0" class="mt-1 flex flex-wrap gap-1">
                  <span
                    v-for="reason in item.alert_reasons"
                    :key="reason"
                    class="rounded bg-gray-100 px-1.5 py-0.5 text-[10px] text-gray-600 dark:bg-dark-800 dark:text-gray-300"
                  >
                    {{ t(`admin.subscriptions.poolHealth.alerts.${reason}`) }}
                  </span>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { adminAPI } from '@/api/admin'
import type { SubscriptionPoolHealthReport } from '@/api/admin/subscriptions'
import Icon from '@/components/icons/Icon.vue'

const emit = defineEmits<{
  'select-group': [groupId: number]
}>()

const { t } = useI18n()

const report = ref<SubscriptionPoolHealthReport | null>(null)
const loading = ref(false)
const expanded = ref(true)

async function loadPoolHealth() {
  if (typeof adminAPI.subscriptions?.getPoolHealth !== 'function') return
  loading.value = true
  try {
    report.value = await adminAPI.subscriptions.getPoolHealth()
  } catch (error) {
    console.error('Failed to load subscription pool health:', error)
  } finally {
    loading.value = false
  }
}

function platformDisplayLabel(platform: string): string {
  switch (platform) {
    case 'anthropic':
      return 'Claude'
    case 'openai':
      return 'GPT'
    case 'gemini':
      return 'Gemini'
    case 'antigravity':
      return 'Antigravity'
    default:
      return platform
  }
}

function utilizationBarClass(pct: number): string {
  if (pct >= 85) return 'bg-red-500'
  if (pct >= 70) return 'bg-amber-500'
  return 'bg-emerald-500'
}

function utilizationTextClass(pct: number): string {
  if (pct >= 85) return 'text-red-600 dark:text-red-400'
  if (pct >= 70) return 'text-amber-600 dark:text-amber-400'
  return 'text-emerald-600 dark:text-emerald-400'
}

function levelBadgeClass(level: 'healthy' | 'warning' | 'critical'): string {
  switch (level) {
    case 'critical':
      return 'bg-red-100 text-red-700 dark:bg-red-900/40 dark:text-red-300'
    case 'warning':
      return 'bg-amber-100 text-amber-700 dark:bg-amber-900/40 dark:text-amber-300'
    default:
      return 'bg-emerald-100 text-emerald-700 dark:bg-emerald-900/40 dark:text-emerald-300'
  }
}

onMounted(() => {
  loadPoolHealth()
})

defineExpose({ reload: loadPoolHealth })
</script>
