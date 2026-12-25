<template>
  <header
    class="sticky top-0 z-30 bg-[var(--s2-surface)]/80 backdrop-blur-xl"
  >
    <div class="mx-auto flex max-w-7xl items-center justify-between gap-4 px-4 py-3.5 sm:px-6">
      <!-- 左:站点 logo + 名称 -->
      <router-link to="/home" class="flex min-w-0 items-center gap-3">
        <template v-if="settings">
          <span
            class="flex h-9 w-9 flex-shrink-0 items-center justify-center overflow-hidden rounded-xl bg-[var(--s2-panel)] shadow-xs"
          >
            <img :src="siteLogo || '/logo.svg'" alt="Logo" class="h-full w-full object-contain" />
          </span>
          <span class="truncate text-base font-semibold tracking-tight text-[var(--s2-ink)]">
            {{ siteName }}
          </span>
        </template>
        <template v-else>
          <span class="s2-skeleton h-9 w-9 flex-shrink-0 rounded-xl" aria-hidden="true"></span>
          <span class="s2-skeleton h-5 w-28 rounded" aria-hidden="true"></span>
        </template>
      </router-link>

      <!-- 右:主题切换 + 语言 + 登录 / 回到后台 -->
      <div class="flex shrink-0 items-center gap-2">
        <LocaleSwitcher />
        <ThemeAppearanceSwitcher compact />
        <RouterLink
          v-if="isAuthenticated"
          :to="backTarget"
          class="btn btn-ai btn-sm flex-shrink-0 px-4"
        >
          {{ t('modelPlaza.nav.backToDashboard') }}
        </RouterLink>
        <RouterLink
          v-else
          :to="{ path: '/login', query: { redirect: '/model-plaza' } }"
          class="btn btn-ai btn-sm flex-shrink-0 px-4"
        >
          {{ t('modelPlaza.nav.login') }}
        </RouterLink>
      </div>
    </div>
  </header>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import LocaleSwitcher from '@/components/common/LocaleSwitcher.vue'
import ThemeAppearanceSwitcher from '@/components/common/ThemeAppearanceSwitcher.vue'
import { sanitizeUrl } from '@/utils/url'
import { useAppStore } from '@/stores/app'
import { useAuthStore } from '@/stores/auth'

const { t } = useI18n()
const appStore = useAppStore()
const authStore = useAuthStore()

const settings = computed(() => appStore.cachedPublicSettings)
const siteName = computed(() => settings.value?.site_name || 'Sub2API')
const siteLogo = computed(() =>
  sanitizeUrl(settings.value?.site_logo || '', { allowRelative: true, allowDataUrl: true })
)
const isAuthenticated = computed(() => authStore.isAuthenticated)
const backTarget = computed(() => (authStore.isAdmin ? '/admin/dashboard' : '/dashboard'))
</script>
