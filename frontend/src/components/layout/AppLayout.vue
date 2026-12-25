<template>
  <div class="s2-shell min-h-screen" :class="{ 'has-sky': showSkyCanopy }">
    <!-- Subtle Atmospheric Intelligent Sky Canopy (C-end entry/workspace only) -->
    <div v-if="showSkyCanopy" class="s2-sky-canopy pointer-events-none fixed inset-x-0 top-0 z-0 h-72 opacity-90"></div>

    <!-- Top Transparent Bar -->
    <AppHeader />

    <!-- Floating Glass-Slab Left Rail & Borderless Admin Surface Directory -->
    <AppSidebar />

    <!-- Main Workspace Container aligned to --nav-line & --nav-end -->
    <div
      class="s2-workspace relative z-10"
      :class="{ 'with-admin-dir': showAdminDirectory }"
    >
      <!-- Inline Page Header + Contextual C-End Sub-Page Pills -->
      <div v-if="pageTitle || contextualTabs.length > 1" class="s2-page-head">
        <div v-if="pageTitle" class="flex flex-wrap items-baseline gap-x-3 gap-y-1">
          <h1 class="s2-page-h1">{{ pageTitle }}</h1>
          <p v-if="pageDescription" class="s2-page-desc">{{ pageDescription }}</p>
        </div>

        <!-- Contextual Sub-Navigation Pill Strip for Aggregated C-End Groups -->
        <nav
          v-if="contextualTabs.length > 1"
          class="s2-subtabs"
          :aria-label="pageTitle || t('nav.dashboard')"
        >
          <router-link
            v-for="tab in contextualTabs"
            :key="tab.to"
            :to="tab.to"
            class="s2-subtab"
            :aria-current="isTabActive(tab.matchPath) ? 'page' : undefined"
          >
            {{ tab.label }}
          </router-link>
        </nav>
      </div>

      <!-- Page Slot -->
      <main class="s2-main">
        <slot />
      </main>
    </div>
  </div>
</template>

<script setup lang="ts">
import '@/styles/onboarding.css'
import { computed, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores'
import { useAuthStore } from '@/stores/auth'
import { useAdminSettingsStore } from '@/stores/adminSettings'
import { useOnboardingTour } from '@/composables/useOnboardingTour'
import { useOnboardingStore } from '@/stores/onboarding'
import { useBatchImageAccess } from '@/composables/useBatchImageAccess'
import { resolveRouteMetaKeys } from '@/router/title'
import { resolveSiteBillingMode } from '@/utils/siteBillingMode'
import { FeatureFlags, isFeatureFlagEnabled } from '@/utils/featureFlags'
import AppSidebar from './AppSidebar.vue'
import AppHeader from './AppHeader.vue'

interface ContextualTab {
  to: string
  matchPath: string
  label: string
}

const route = useRoute()
const { t } = useI18n()
const appStore = useAppStore()
const authStore = useAuthStore()
const adminSettingsStore = useAdminSettingsStore()
const { canUseBatchImage } = useBatchImageAccess()

const isAdmin = computed(() => authStore.user?.role === 'admin')
const showAdminDirectory = computed(() => authStore.isAdmin && route.path.startsWith('/admin'))

const showSkyCanopy = computed(() => {
  if (route.path.startsWith('/admin')) return false
  return ['/dashboard', '/dedicated-accounts', '/purchase', '/model-plaza'].some(
    (p) => route.path === p || route.path.startsWith(p + '/')
  )
})

const routeMetaKeys = computed(() =>
  resolveRouteMetaKeys(route, {
    billingMode: resolveSiteBillingMode(appStore.cachedPublicSettings)
  })
)

const pageTitle = computed(() => {
  if (route.name === 'CustomPage') {
    const id = route.params.id as string
    const publicItems = appStore.cachedPublicSettings?.custom_menu_items ?? []
    const menuItem =
      publicItems.find((item) => item.id === id) ??
      (authStore.isAdmin ? adminSettingsStore.customMenuItems.find((item) => item.id === id) : undefined)
    if (menuItem?.label) return menuItem.label
  }
  const titleKey = routeMetaKeys.value.titleKey
  if (titleKey) {
    return t(titleKey)
  }
  return (route.meta.title as string) || ''
})

const pageDescription = computed(() => {
  const descKey = routeMetaKeys.value.descriptionKey
  if (descKey) {
    return t(descKey)
  }
  return (route.meta.description as string) || ''
})

const purchaseNavLabel = computed(() => {
  switch (resolveSiteBillingMode(appStore.cachedPublicSettings)) {
    case 'recharge_only':
      return t('nav.recharge')
    case 'subscription_only':
      return t('nav.subscribe')
    default:
      return t('nav.buySubscription')
  }
})

// Contextual C-end horizontal sub-navigation strip for aggregated floating-rail groups
const contextualTabs = computed<ContextualTab[]>(() => {
  if (route.path.startsWith('/admin') || authStore.isSimpleMode) return []

  const path = route.path
  const is = (p: string) => path === p || path.startsWith(p + '/')

  // 1. Channels & Models
  if (is('/available-channels') || is('/monitor') || is('/model-plaza')) {
    const tabs: ContextualTab[] = []
    if (isFeatureFlagEnabled(FeatureFlags.availableChannels)) {
      tabs.push({ to: '/available-channels', matchPath: '/available-channels', label: t('nav.availableChannels') })
    }
    if (isFeatureFlagEnabled(FeatureFlags.channelMonitor)) {
      tabs.push({ to: '/monitor', matchPath: '/monitor', label: t('nav.channelStatus') })
    }
    if (isFeatureFlagEnabled(FeatureFlags.modelPlaza)) {
      tabs.push({ to: '/model-plaza?embedded=1', matchPath: '/model-plaza', label: t('nav.modelPlaza') })
    }
    return tabs
  }

  // 2. Usage & Billing
  if (is('/usage') || is('/subscriptions') || is('/orders')) {
    const tabs: ContextualTab[] = [
      { to: '/usage', matchPath: '/usage', label: t('nav.usage') }
    ]
    if (isFeatureFlagEnabled(FeatureFlags.subscription)) {
      tabs.push({ to: '/subscriptions', matchPath: '/subscriptions', label: t('nav.mySubscriptions') })
    }
    if (isFeatureFlagEnabled(FeatureFlags.payment)) {
      tabs.push({ to: '/orders', matchPath: '/orders', label: t('nav.myOrders') })
    }
    return tabs
  }

  // 3. Assets & Benefits
  if (is('/purchase') || is('/redeem') || is('/affiliate')) {
    const tabs: ContextualTab[] = []
    if (isFeatureFlagEnabled(FeatureFlags.payment)) {
      tabs.push({ to: '/purchase', matchPath: '/purchase', label: purchaseNavLabel.value })
    }
    tabs.push({ to: '/redeem', matchPath: '/redeem', label: t('nav.redeem') })
    if (isFeatureFlagEnabled(FeatureFlags.affiliate)) {
      tabs.push({ to: '/affiliate', matchPath: '/affiliate', label: t('nav.affiliate') })
    }
    return tabs
  }

  // 4. Extensions & MCP
  if (is('/settings/mcp') || is('/batch-image') || is('/custom')) {
    const tabs: ContextualTab[] = []
    if (isFeatureFlagEnabled(FeatureFlags.mcp)) {
      tabs.push({ to: '/settings/mcp', matchPath: '/settings/mcp', label: t('mcp.title') })
    }
    if (canUseBatchImage.value) {
      tabs.push({ to: '/batch-image', matchPath: '/batch-image', label: t('nav.batchImage') })
    }
    const userCustom = (appStore.cachedPublicSettings?.custom_menu_items ?? [])
      .filter((item) => item.visibility === 'user')
      .sort((a, b) => a.sort_order - b.sort_order)
    for (const cm of userCustom) {
      tabs.push({ to: `/custom/${cm.id}`, matchPath: `/custom/${cm.id}`, label: cm.label })
    }
    return tabs
  }

  return []
})

function isTabActive(matchPath: string): boolean {
  return route.path === matchPath || route.path.startsWith(matchPath + '/')
}

const { replayTour } = useOnboardingTour({
  storageKey: isAdmin.value ? 'admin_guide' : 'user_guide',
  autoStart: true
})

const onboardingStore = useOnboardingStore()

onMounted(() => {
  onboardingStore.setReplayCallback(replayTour)
})

defineExpose({ replayTour })
</script>

<style scoped>
.s2-shell {
  background: var(--s2-surface);
  color: var(--s2-body);
}

.s2-workspace {
  padding-left: var(--nav-line);
  padding-right: var(--nav-end);
  padding-top: var(--s2-s2);
  padding-bottom: 84px;
  transition: padding-left var(--s2-glide);
}

@media (min-width: 1024px) {
  .s2-workspace {
    padding-bottom: var(--s2-s10);
  }
}

@media (min-width: 1280px) {
  .s2-workspace.with-admin-dir {
    padding-left: calc(var(--nav-line) + var(--dir-width) + var(--dir-gap));
  }
}

.s2-page-head {
  display: flex;
  flex-direction: column;
  gap: var(--s2-s3);
  margin-bottom: var(--s2-s5);
}

.s2-page-h1 {
  font: var(--s2-title);
  color: var(--s2-ink);
  margin: 0;
}

.s2-page-desc {
  font: var(--s2-caption);
  color: var(--s2-sub);
  margin: 0;
}

.s2-subtabs {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--s2-s1);
}

.s2-subtab {
  display: inline-flex;
  align-items: center;
  height: var(--s2-compact);
  padding-inline: var(--s2-s3);
  border-radius: var(--s2-pill);
  font: var(--s2-label);
  color: var(--s2-sub);
  text-decoration: none;
  transition: background-color var(--s2-tap), color var(--s2-tap);
}

.s2-subtab:hover {
  background: var(--s2-fill);
  color: var(--s2-ink);
}

.s2-subtab[aria-current='page'] {
  background: var(--s2-panel);
  color: var(--s2-ink);
  box-shadow: var(--s2-float);
}

:global(.dark) .s2-subtab[aria-current='page'],
:global([data-theme='dark']) .s2-subtab[aria-current='page'] {
  background: var(--s2-raised);
  box-shadow: none;
}

.s2-main {
  min-width: 0;
}
</style>
