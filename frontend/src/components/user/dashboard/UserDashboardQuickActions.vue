<template>
  <div class="card p-5">
    <h2 class="mb-2 text-[15px] font-semibold tracking-tight text-[var(--s2-ink)]">
      {{ t('dashboard.quickActions') }}
    </h2>
    <div class="divide-y divide-[var(--s2-hair)]">
      <div class="py-1 first:pt-0 last:pb-0">
        <button
          type="button"
          @click="router.push('/keys')"
          class="group -mx-2 flex w-[calc(100%+1rem)] items-center gap-3.5 rounded-xl px-2.5 py-2.5 text-left transition-all duration-150 hover:bg-[var(--s2-surface)] active:scale-[0.995]"
        >
          <div class="flex h-9 w-9 shrink-0 items-center justify-center rounded-xl bg-[var(--s2-surface)] text-[var(--s2-ink-2)] transition-all duration-150 group-hover:bg-[var(--s2-panel)] group-hover:text-[var(--s2-accent)] group-hover:shadow-[var(--s2-float)]">
            <Icon name="key" size="sm" />
          </div>
          <div class="min-w-0 flex-1">
            <p class="text-[13.5px] font-medium text-[var(--s2-ink)] transition-colors group-hover:text-[var(--s2-accent)]">
              {{ t('dashboard.createApiKey') }}
            </p>
            <p class="mt-0.5 truncate text-xs text-[var(--s2-ink-3)]">{{ t('dashboard.generateNewKey') }}</p>
          </div>
          <Icon
            name="chevronRight"
            size="sm"
            class="shrink-0 text-[var(--s2-ink-3)]/70 transition-all duration-150 group-hover:translate-x-0.5 group-hover:text-[var(--s2-accent)]"
          />
        </button>
      </div>

      <div class="py-1 first:pt-0 last:pb-0">
        <button
          type="button"
          @click="router.push('/usage')"
          class="group -mx-2 flex w-[calc(100%+1rem)] items-center gap-3.5 rounded-xl px-2.5 py-2.5 text-left transition-all duration-150 hover:bg-[var(--s2-surface)] active:scale-[0.995]"
        >
          <div class="flex h-9 w-9 shrink-0 items-center justify-center rounded-xl bg-[var(--s2-surface)] text-[var(--s2-ink-2)] transition-all duration-150 group-hover:bg-[var(--s2-panel)] group-hover:text-[var(--s2-accent)] group-hover:shadow-[var(--s2-float)]">
            <Icon name="chart" size="sm" />
          </div>
          <div class="min-w-0 flex-1">
            <p class="text-[13.5px] font-medium text-[var(--s2-ink)] transition-colors group-hover:text-[var(--s2-accent)]">
              {{ t('dashboard.viewUsage') }}
            </p>
            <p class="mt-0.5 truncate text-xs text-[var(--s2-ink-3)]">{{ t('dashboard.checkDetailedLogs') }}</p>
          </div>
          <Icon
            name="chevronRight"
            size="sm"
            class="shrink-0 text-[var(--s2-ink-3)]/70 transition-all duration-150 group-hover:translate-x-0.5 group-hover:text-[var(--s2-accent)]"
          />
        </button>
      </div>

      <div v-if="canUseBatchImage" class="py-1 first:pt-0 last:pb-0">
        <button
          type="button"
          @click="router.push('/batch-image')"
          class="group -mx-2 flex w-[calc(100%+1rem)] items-center gap-3.5 rounded-xl px-2.5 py-2.5 text-left transition-all duration-150 hover:bg-[var(--s2-surface)] active:scale-[0.995]"
        >
          <div class="flex h-9 w-9 shrink-0 items-center justify-center rounded-xl bg-[var(--s2-surface)] text-[var(--s2-ink-2)] transition-all duration-150 group-hover:bg-[var(--s2-panel)] group-hover:text-[var(--s2-accent)] group-hover:shadow-[var(--s2-float)]">
            <Icon name="sparkles" size="sm" />
          </div>
          <div class="min-w-0 flex-1">
            <p class="text-[13.5px] font-medium text-[var(--s2-ink)] transition-colors group-hover:text-[var(--s2-accent)]">
              {{ t('dashboard.batchImageAgent') }}
            </p>
            <p class="mt-0.5 truncate text-xs text-[var(--s2-ink-3)]">{{ t('dashboard.batchImageAgentDesc') }}</p>
          </div>
          <Icon
            name="chevronRight"
            size="sm"
            class="shrink-0 text-[var(--s2-ink-3)]/70 transition-all duration-150 group-hover:translate-x-0.5 group-hover:text-[var(--s2-accent)]"
          />
        </button>
      </div>

      <div class="py-1 first:pt-0 last:pb-0">
        <button
          type="button"
          @click="router.push('/redeem')"
          class="group -mx-2 flex w-[calc(100%+1rem)] items-center gap-3.5 rounded-xl px-2.5 py-2.5 text-left transition-all duration-150 hover:bg-[var(--s2-surface)] active:scale-[0.995]"
        >
          <div class="flex h-9 w-9 shrink-0 items-center justify-center rounded-xl bg-[var(--s2-surface)] text-[var(--s2-ink-2)] transition-all duration-150 group-hover:bg-[var(--s2-panel)] group-hover:text-[var(--s2-accent)] group-hover:shadow-[var(--s2-float)]">
            <Icon name="gift" size="sm" />
          </div>
          <div class="min-w-0 flex-1">
            <p class="text-[13.5px] font-medium text-[var(--s2-ink)] transition-colors group-hover:text-[var(--s2-accent)]">
              {{ t('dashboard.redeemCode') }}
            </p>
            <p class="mt-0.5 truncate text-xs text-[var(--s2-ink-3)]">{{ t('dashboard.addBalanceWithCode') }}</p>
          </div>
          <Icon
            name="chevronRight"
            size="sm"
            class="shrink-0 text-[var(--s2-ink-3)]/70 transition-all duration-150 group-hover:translate-x-0.5 group-hover:text-[var(--s2-accent)]"
          />
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import { useBatchImageAccess } from '@/composables/useBatchImageAccess'
const router = useRouter()
const { t } = useI18n()
const { canUseBatchImage, refreshBatchImageAccess } = useBatchImageAccess()

onMounted(() => {
  void refreshBatchImageAccess()
})
</script>
