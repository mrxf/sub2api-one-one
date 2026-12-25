<template>
  <div class="flex min-w-0 flex-1 items-start justify-between gap-3">
    <!-- Left: name + description -->
    <div
      class="flex min-w-0 flex-1 flex-col items-start"
      :title="description || undefined"
    >
      <!-- Row 1: platform icon + clean neutral ink group name -->
      <GroupBadge
        :name="name"
        :platform="platform"
        :subscription-type="subscriptionType"
        :show-rate="false"
        class="groupOptionItemBadge"
      />
      <!-- Row 2: description with clean muted spacing -->
      <span
        v-if="description"
        class="mt-1 w-full whitespace-pre-line [overflow-wrap:anywhere] text-left text-xs leading-relaxed text-[var(--s2-ink-3)] line-clamp-3"
      >
        {{ description }}
      </span>
    </div>

    <!-- Right: restrained neutral rate chip + checkmark -->
    <div class="flex shrink-0 items-center gap-2 pt-0.5">
      <div class="flex shrink-0 flex-col items-end gap-1">
        <span
          v-if="rateMultiplier !== undefined"
          class="inline-flex items-center whitespace-nowrap rounded-full bg-[var(--s2-fill)] px-2.5 py-0.5 font-mono text-[11px] font-medium tabular-nums text-[var(--s2-ink-2)]"
        >
          <template v-if="hasCustomRate">
            <span class="mr-1 line-through opacity-50">{{ rateMultiplier }}x</span>
            <span class="font-semibold text-[var(--s2-accent)]">{{ userRateMultiplier }}x</span>
          </template>
          <template v-else>
            {{ rateMultiplier }}x {{ t('admin.groups.rateLabel') }}
          </template>
        </span>
        <span
          v-if="hasPeakRate"
          class="inline-flex items-center whitespace-nowrap rounded-full bg-amber-500/10 px-2.5 py-0.5 font-mono text-[11px] font-medium tabular-nums text-amber-600 dark:text-amber-400"
          :title="peakRateTitle"
        >
          {{ peakRateText }}
        </span>
      </div>
      <!-- Checkmark -->
      <svg
        v-if="showCheckmark && selected"
        class="h-4 w-4 shrink-0 text-[var(--s2-accent)]"
        fill="none"
        stroke="currentColor"
        viewBox="0 0 24 24"
        stroke-width="2.2"
      >
        <path stroke-linecap="round" stroke-linejoin="round" d="M5 13l4 4L19 7" />
      </svg>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import GroupBadge from './GroupBadge.vue'
import type { SubscriptionType, GroupPlatform } from '@/types'
import { useAppStore } from '@/stores/app'
import { formatPeakRateWindow, serverTimezoneLabel } from '@/utils/peak-rate'

const { t } = useI18n()

interface Props {
  name: string
  platform: GroupPlatform
  subscriptionType?: SubscriptionType
  rateMultiplier?: number
  userRateMultiplier?: number | null
  peakRateEnabled?: boolean
  peakStart?: string
  peakEnd?: string
  peakRateMultiplier?: number
  description?: string | null
  selected?: boolean
  showCheckmark?: boolean
}

const props = withDefaults(defineProps<Props>(), {
  subscriptionType: 'standard',
  selected: false,
  showCheckmark: true,
  userRateMultiplier: null,
  peakRateEnabled: false
})

// Whether user has a custom rate different from default
const hasCustomRate = computed(() => {
  return (
    props.userRateMultiplier !== null &&
    props.userRateMultiplier !== undefined &&
    props.rateMultiplier !== undefined &&
    props.userRateMultiplier !== props.rateMultiplier
  )
})

const appStore = useAppStore()

const hasPeakRate = computed(() => {
  return Boolean(props.peakRateEnabled && props.peakStart && props.peakEnd)
})

const peakRateText = computed(() => {
  return formatPeakRateWindow(
    {
      peak_rate_enabled: props.peakRateEnabled,
      peak_start: props.peakStart,
      peak_end: props.peakEnd,
      peak_rate_multiplier: props.peakRateMultiplier
    },
    serverTimezoneLabel(appStore.cachedPublicSettings?.server_utc_offset)
  )
})

const peakRateTitle = computed(() => {
  return t('common.peakRateTooltip', { window: peakRateText.value })
})
</script>

<style scoped>
/* Render GroupBadge as a clean borderless platform-icon + ink label inside dropdown menus */
.groupOptionItemBadge {
  background: transparent !important;
  border-color: transparent !important;
  padding: 0 !important;
  color: var(--s2-ink) !important;
  font-size: 13px !important;
  line-height: 1.35 !important;
  gap: 8px !important;
}
.groupOptionItemBadge :deep(span.truncate) {
  font-weight: 500;
  color: var(--s2-ink);
}
</style>
