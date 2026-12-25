<template>
  <div class="s2-auth-root relative flex min-h-screen flex-col items-center justify-center overflow-hidden px-4 py-10">
    <!-- Atmospheric Intelligent Sky Canopy -->
    <div class="s2-sky-canopy pointer-events-none fixed inset-x-0 top-0 h-[420px]"></div>

    <!-- Top Right Utility Controls -->
    <div class="fixed right-4 top-4 z-20 flex items-center gap-2">
      <LocaleSwitcher />
      <ThemeAppearanceSwitcher compact />
    </div>

    <!-- Content Container -->
    <div class="relative z-10 w-full max-w-[420px]">
      <!-- Brand Header -->
      <div class="mb-7 text-center">
        <template v-if="settingsLoaded">
          <div class="s2-auth-logo mx-auto mb-4 inline-flex h-14 w-14 items-center justify-center overflow-hidden rounded-2xl p-2">
            <img :src="siteLogo || '/logo.svg'" alt="Logo" class="h-full w-full object-contain" />
          </div>
          <h1 class="mb-1.5 text-3xl font-semibold tracking-tight" style="color: var(--s2-ink);">
            <span class="s2-brand-emphasis">{{ siteName }}</span>
          </h1>
          <p class="text-sm" style="color: var(--s2-sub);">
            {{ siteSubtitle }}
          </p>
        </template>
      </div>

      <!-- Borderless Luminous Panel Card -->
      <div class="s2-auth-card p-7 sm:p-8">
        <slot />
      </div>

      <!-- Footer Links -->
      <div class="mt-6 text-center text-sm">
        <slot name="footer" />
      </div>

      <!-- Copyright -->
      <div class="mt-8 text-center text-xs" style="color: var(--s2-sub);">
        &copy; {{ currentYear }} {{ siteName }}. All rights reserved.
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted } from 'vue'
import { useAppStore } from '@/stores'
import { sanitizeUrl } from '@/utils/url'
import LocaleSwitcher from '@/components/common/LocaleSwitcher.vue'
import ThemeAppearanceSwitcher from '@/components/common/ThemeAppearanceSwitcher.vue'

const appStore = useAppStore()

const siteName = computed(() => appStore.siteName || 'Sub2API')
const siteLogo = computed(() => sanitizeUrl(appStore.siteLogo || '', { allowRelative: true, allowDataUrl: true }))
const siteSubtitle = computed(
  () => appStore.cachedPublicSettings?.site_subtitle || 'Subscription to API Conversion Platform'
)
const settingsLoaded = computed(() => appStore.publicSettingsLoaded)

const currentYear = computed(() => new Date().getFullYear())

onMounted(() => {
  appStore.fetchPublicSettings()
})
</script>

<style scoped>
.s2-auth-root {
  background: var(--s2-surface);
  color: var(--s2-body);
}

.s2-auth-logo {
  background: var(--s2-panel);
  box-shadow: var(--s2-float);
}

.s2-auth-card {
  background: var(--s2-panel);
  border-radius: var(--s2-radius-card);
  box-shadow: var(--s2-overlay);
}
</style>
