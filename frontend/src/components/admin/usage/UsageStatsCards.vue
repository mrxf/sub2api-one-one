<template>
  <div class="card p-5">
    <div class="grid grid-cols-1 gap-5 sm:grid-cols-2 lg:grid-cols-4 lg:gap-0 lg:divide-x lg:divide-[var(--s2-hair)]">
      <!-- Total Requests -->
      <div class="min-w-0 lg:pr-6">
        <div class="flex items-center gap-1.5 text-xs font-medium text-[var(--s2-ink-2)]">
          <Icon name="document" size="xs" class="text-[var(--s2-ink-3)]" />
          <span class="truncate">{{ t('usage.totalRequests') }}</span>
        </div>
        <p class="mt-2 font-mono text-2xl font-semibold tracking-tight tabular-nums text-[var(--s2-ink)]">
          {{ stats?.total_requests?.toLocaleString() || '0' }}
        </p>
        <p class="mt-1 text-xs text-[var(--s2-ink-3)]">
          {{ t('usage.inSelectedRange') }}
        </p>
      </div>

      <!-- Total Tokens -->
      <div class="min-w-0 lg:px-6">
        <div class="flex items-center gap-1.5 text-xs font-medium text-[var(--s2-ink-2)]">
          <Icon name="cube" size="xs" class="text-[var(--s2-ink-3)]" />
          <span class="truncate">{{ t('usage.totalTokens') }}</span>
        </div>
        <p class="mt-2 font-mono text-2xl font-semibold tracking-tight tabular-nums text-[var(--s2-ink)]">
          {{ formatTokens(stats?.total_tokens || 0) }}
        </p>
        <p class="mt-1 flex flex-wrap items-center gap-x-1.5 text-[11px] leading-relaxed tabular-nums text-[var(--s2-ink-3)]">
          <span>{{ t('usage.in') }}: {{ formatTokens(stats?.total_input_tokens || 0) }}</span>
          <span class="opacity-50">·</span>
          <span>{{ t('usage.out') }}: {{ formatTokens(stats?.total_output_tokens || 0) }}</span>
          <span class="opacity-50">·</span>
          <HelpTooltip width-class="w-56">
            <template #trigger>
              <span class="inline-flex cursor-help items-center gap-0.5 text-[var(--s2-ink-2)] transition-colors hover:text-[var(--s2-ink)]">
                <span>{{ cacheLabel() }}: {{ formatTokens(stats?.total_cache_tokens || 0) }}</span>
                <svg
                  class="h-3.5 w-3.5 text-[var(--s2-ink-3)]"
                  fill="none"
                  stroke="currentColor"
                  viewBox="0 0 24 24"
                >
                  <path
                    stroke-linecap="round"
                    stroke-linejoin="round"
                    stroke-width="2"
                    d="M13 16h-1v-4h-1m1-4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z"
                  />
                </svg>
              </span>
            </template>
            <span class="mb-2 block font-medium">{{ cacheDetailLabel() }}</span>
            <span class="flex items-center justify-between gap-3 text-gray-300">
              <span>{{ t('usage.cacheCreationTokensLabel') }}</span>
              <span class="font-mono tabular-nums">
                {{ formatTokens(stats?.total_cache_creation_tokens || 0) }}
              </span>
            </span>
            <span class="mt-1 flex items-center justify-between gap-3 text-gray-300">
              <span>{{ t('usage.cacheReadTokensLabel') }}</span>
              <span class="font-mono tabular-nums">
                {{ formatTokens(stats?.total_cache_read_tokens || 0) }}
              </span>
            </span>
          </HelpTooltip>
        </p>
      </div>

      <!-- Total Cost -->
      <div class="min-w-0 lg:px-6">
        <div class="flex items-center gap-1.5 text-xs font-medium text-[var(--s2-ink-2)]">
          <Icon name="dollar" size="xs" class="text-[var(--s2-ink-3)]" />
          <span class="truncate">{{ t('usage.totalCost') }}</span>
        </div>
        <p class="mt-2 font-mono text-2xl font-semibold tracking-tight tabular-nums text-[var(--s2-accent)]">
          ${{ (stats?.total_actual_cost || 0).toFixed(4) }}
        </p>
        <p class="mt-1 flex flex-wrap items-center gap-x-1.5 text-[11px] leading-relaxed tabular-nums text-[var(--s2-ink-3)]">
          <template v-if="showAccountCost && totalAccountCost != null">
            <span class="font-mono text-amber-600 dark:text-amber-400">{{ t('usage.accountCost') }} ${{ totalAccountCost.toFixed(4) }}</span>
            <span class="opacity-50">·</span>
          </template>
          <span>
            {{ t('usage.standardCost') }}
            <span class="font-mono" :class="{ 'line-through': strikeStandardCost }">${{ (stats?.total_cost || 0).toFixed(4) }}</span>
          </span>
        </p>
      </div>

      <!-- Avg Duration -->
      <div class="min-w-0 lg:pl-6">
        <div class="flex items-center gap-1.5 text-xs font-medium text-[var(--s2-ink-2)]">
          <Icon name="clock" size="xs" class="text-[var(--s2-ink-3)]" />
          <span class="truncate">{{ t('usage.avgDuration') }}</span>
        </div>
        <p class="mt-2 font-mono text-2xl font-semibold tracking-tight tabular-nums text-[var(--s2-ink)]">
          {{ formatDuration(stats?.average_duration_ms || 0) }}
        </p>
        <p class="mt-1 text-xs text-[var(--s2-ink-3)]">
          {{ t('usage.inSelectedRange') }}
        </p>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { AdminUsageStatsResponse } from '@/api/admin/usage'
import type { UsageStatsResponse } from '@/types'
import Icon from '@/components/icons/Icon.vue'
import HelpTooltip from '@/components/common/HelpTooltip.vue'

const props = withDefaults(defineProps<{
  stats: (AdminUsageStatsResponse | UsageStatsResponse) | null
  showAccountCost?: boolean
  strikeStandardCost?: boolean
}>(), {
  showAccountCost: true,
  strikeStandardCost: false,
})

const { t } = useI18n()

const totalAccountCost = computed(() => {
  const stats = props.stats as (AdminUsageStatsResponse & { total_account_cost?: number }) | null
  return stats?.total_account_cost ?? null
})
const showAccountCost = computed(() => props.showAccountCost)
const strikeStandardCost = computed(() => props.strikeStandardCost)

const formatDuration = (ms: number) =>
  ms < 1000 ? `${ms.toFixed(0)}ms` : `${(ms / 1000).toFixed(2)}s`

const formatTokens = (value: number) => {
  if (value >= 1e9) return (value / 1e9).toFixed(2) + 'B'
  if (value >= 1e6) return (value / 1e6).toFixed(2) + 'M'
  if (value >= 1e3) return (value / 1e3).toFixed(2) + 'K'
  return value.toLocaleString()
}

const cacheLabel = () => t('usage.cacheTotal')
const cacheDetailLabel = () => t('usage.cacheBreakdown')
</script>
