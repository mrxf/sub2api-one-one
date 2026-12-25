<template>
  <div class="card p-5">
    <h2 class="mb-3 text-[15px] font-semibold tracking-tight text-[var(--s2-ink)]">
      {{ t('dashboard.quickActions') }}
    </h2>
    <div class="space-y-2">
      <button
        type="button"
        @click="router.push('/keys')"
        class="group flex w-full items-center gap-3.5 rounded-xl bg-[var(--s2-surface)] px-3.5 py-3 text-left transition-all hover:bg-[var(--s2-fill)] active:scale-[0.99]"
      >
        <div class="flex h-10 w-10 flex-shrink-0 items-center justify-center rounded-xl bg-[var(--s2-panel)] text-[var(--s2-accent)] shadow-xs transition-transform group-hover:scale-105">
          <Icon name="key" size="md" />
        </div>
        <div class="min-w-0 flex-1">
          <p class="text-sm font-medium text-[var(--s2-ink)]">{{ t('dashboard.createApiKey') }}</p>
          <p class="text-xs text-[var(--s2-ink-3)]">{{ t('dashboard.generateNewKey') }}</p>
        </div>
        <Icon
          name="chevronRight"
          size="sm"
          class="text-[var(--s2-ink-3)] transition-transform group-hover:translate-x-0.5 group-hover:text-[var(--s2-ink)]"
        />
      </button>

      <button
        type="button"
        @click="router.push('/usage')"
        class="group flex w-full items-center gap-3.5 rounded-xl bg-[var(--s2-surface)] px-3.5 py-3 text-left transition-all hover:bg-[var(--s2-fill)] active:scale-[0.99]"
      >
        <div class="flex h-10 w-10 flex-shrink-0 items-center justify-center rounded-xl bg-[var(--s2-panel)] text-[var(--s2-ai-cyan)] shadow-xs transition-transform group-hover:scale-105">
          <Icon name="chart" size="md" />
        </div>
        <div class="min-w-0 flex-1">
          <p class="text-sm font-medium text-[var(--s2-ink)]">{{ t('dashboard.viewUsage') }}</p>
          <p class="text-xs text-[var(--s2-ink-3)]">{{ t('dashboard.checkDetailedLogs') }}</p>
        </div>
        <Icon
          name="chevronRight"
          size="sm"
          class="text-[var(--s2-ink-3)] transition-transform group-hover:translate-x-0.5 group-hover:text-[var(--s2-ink)]"
        />
      </button>

      <button
        v-if="canUseBatchImage"
        type="button"
        @click="router.push('/batch-image')"
        class="group flex w-full items-center gap-3.5 rounded-xl bg-[var(--s2-surface)] px-3.5 py-3 text-left transition-all hover:bg-[var(--s2-fill)] active:scale-[0.99]"
      >
        <div class="flex h-10 w-10 flex-shrink-0 items-center justify-center rounded-xl bg-[var(--s2-panel)] text-[var(--s2-ai-violet)] shadow-xs transition-transform group-hover:scale-105">
          <Icon name="sparkles" size="md" />
        </div>
        <div class="min-w-0 flex-1">
          <p class="text-sm font-medium text-[var(--s2-ink)]">{{ t('dashboard.batchImageAgent') }}</p>
          <p class="text-xs text-[var(--s2-ink-3)]">{{ t('dashboard.batchImageAgentDesc') }}</p>
        </div>
        <Icon
          name="chevronRight"
          size="sm"
          class="text-[var(--s2-ink-3)] transition-transform group-hover:translate-x-0.5 group-hover:text-[var(--s2-ink)]"
        />
      </button>

      <button
        type="button"
        @click="router.push('/redeem')"
        class="group flex w-full items-center gap-3.5 rounded-xl bg-[var(--s2-surface)] px-3.5 py-3 text-left transition-all hover:bg-[var(--s2-fill)] active:scale-[0.99]"
      >
        <div class="flex h-10 w-10 flex-shrink-0 items-center justify-center rounded-xl bg-[var(--s2-panel)] text-[var(--s2-ink-2)] shadow-xs transition-transform group-hover:scale-105">
          <Icon name="gift" size="md" />
        </div>
        <div class="min-w-0 flex-1">
          <p class="text-sm font-medium text-[var(--s2-ink)]">{{ t('dashboard.redeemCode') }}</p>
          <p class="text-xs text-[var(--s2-ink-3)]">{{ t('dashboard.addBalanceWithCode') }}</p>
        </div>
        <Icon
          name="chevronRight"
          size="sm"
          class="text-[var(--s2-ink-3)] transition-transform group-hover:translate-x-0.5 group-hover:text-[var(--s2-ink)]"
        />
      </button>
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
