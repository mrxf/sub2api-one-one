<template>
  <div class="card p-5">
    <div class="mb-4 flex items-center justify-between">
      <h2 class="text-[15px] font-semibold tracking-tight text-[var(--s2-ink)]">{{ t('dashboard.recentUsage') }}</h2>
      <span class="rounded-full bg-[var(--s2-fill)] px-2.5 py-0.5 text-[11px] font-medium text-[var(--s2-ink-2)]">
        {{ t('dashboard.last7Days') }}
      </span>
    </div>
    <div>
      <div v-if="loading" class="flex items-center justify-center py-12">
        <LoadingSpinner size="lg" />
      </div>
      <div v-else-if="data.length === 0" class="py-6">
        <EmptyState :title="t('dashboard.noUsageRecords')" :description="t('dashboard.startUsingApi')" />
      </div>
      <div v-else class="space-y-1.5">
        <div
          v-for="log in data"
          :key="log.id"
          class="flex items-center justify-between rounded-xl px-3.5 py-3 transition-colors hover:bg-[var(--s2-fill)]"
        >
          <div class="flex min-w-0 items-center gap-3.5">
            <div class="flex h-9 w-9 shrink-0 items-center justify-center rounded-xl bg-[var(--s2-fill)] text-[var(--s2-accent)]">
              <Icon name="beaker" size="sm" />
            </div>
            <div class="min-w-0">
              <p class="truncate text-sm font-medium text-[var(--s2-ink)]">{{ log.model }}</p>
              <p class="text-xs text-[var(--s2-ink-3)]">{{ formatDateTime(log.created_at) }}</p>
            </div>
          </div>
          <div class="shrink-0 pl-3 text-right">
            <p class="font-mono text-sm font-semibold tabular-nums">
              <span class="text-[var(--s2-ink)]" :title="t('dashboard.actual')">${{ formatCost(log.actual_cost) }}</span>
              <span class="font-normal text-[var(--s2-ink-3)]" :title="t('dashboard.standard')"> / ${{ formatCost(log.total_cost) }}</span>
            </p>
            <p class="font-mono text-xs tabular-nums text-[var(--s2-ink-3)]">
              {{ (log.input_tokens + log.output_tokens).toLocaleString() }} tokens
            </p>
          </div>
        </div>

        <router-link
          to="/usage"
          class="mt-2 flex items-center justify-center gap-1.5 rounded-full py-2.5 text-sm font-medium text-[var(--s2-accent)] transition-colors hover:bg-[var(--s2-selected)]"
        >
          {{ t('dashboard.viewAllUsage') }}
          <Icon name="arrowRight" size="sm" />
        </router-link>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import Icon from '@/components/icons/Icon.vue'
import { formatDateTime } from '@/utils/format'
import type { UsageLog } from '@/types'

defineProps<{
  data: UsageLog[]
  loading: boolean
}>()
const { t } = useI18n()
const formatCost = (c: number) => c.toFixed(4)
</script>
