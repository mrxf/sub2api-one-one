<template>
  <!-- Desktop Floating Glass-Slab Left Rail (ArtBuddy-inspired) -->
  <nav
    v-if="!appStore.backendModeEnabled || isAdmin"
    class="s2-rail hidden lg:block"
    :class="{ open: railHovered }"
    :aria-label="t('nav.dashboard')"
    @mouseenter="railHovered = true"
    @mouseleave="railHovered = false"
    @focusin="railHovered = true"
    @focusout="onRailFocusOut"
  >
    <div class="s2-rail-slab">
      <div class="s2-rail-light" :style="railIndicatorStyle" aria-hidden="true"></div>
      <div
        v-if="activeRailIndex >= 0"
        class="s2-rail-tile"
        :class="railMoveDir"
        :style="railIndicatorStyle"
        aria-hidden="true"
      ></div>

      <router-link
        v-for="(entry, idx) in railEntries"
        :key="entry.key"
        :to="entry.to"
        class="s2-rail-item"
        :class="{
          's2-rail-admin': entry.isAdminEntry,
          hit: hitKey === entry.key
        }"
        :style="{ '--i': idx }"
        :aria-current="idx === activeRailIndex ? 'page' : undefined"
        :data-tour="entry.key === 'keys' ? 'sidebar-my-keys' : undefined"
        @click="onRailClick(entry)"
      >
        <!-- Animated Duotone Navigation Icons -->
        <svg v-if="entry.iconType === 'home'" class="i-home" viewBox="0 0 24 24" aria-hidden="true">
          <g class="n-b">
            <path class="n-wall" d="M5 10.6 12 5l7 5.6V19a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2z" />
          </g>
          <path class="n-roof" d="M3 11.2 12 4l9 7.2-1.3 1.6L12 6.6 4.3 12.8z" />
          <rect class="n-door" x="10" y="14" width="4" height="7" rx="1.2" />
        </svg>

        <svg v-else-if="entry.iconType === 'keys'" class="i-keys" viewBox="0 0 24 24" aria-hidden="true">
          <circle class="n-b n-ring" cx="8.5" cy="12" r="4.8" />
          <circle cx="8.5" cy="12" r="1.8" class="n-scene" />
          <path class="n-shaft" d="M12.6 10.9h7.9a1.1 1.1 0 0 1 0 2.2h-1.8v2a1 1 0 0 1-2 0v-2h-1.4v1.4a1 1 0 0 1-2 0v-1.4h-.7z" />
        </svg>

        <svg v-else-if="entry.iconType === 'dedicated'" class="i-shield" viewBox="0 0 24 24" aria-hidden="true">
          <path class="n-b n-plate" d="M12 3 5 6v5.8c0 4.6 3 8 7 9.2 4-1.2 7-4.6 7-9.2V6l-7-3z" />
          <path class="n-check" d="m9.2 12.1 2 2 3.8-4" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" />
        </svg>

        <svg v-else-if="entry.iconType === 'channels'" class="i-signal" viewBox="0 0 24 24" aria-hidden="true">
          <path class="n-b n-arc-outer" d="M5.2 17.8a9.5 9.5 0 0 1 0-11.6M18.8 6.2a9.5 9.5 0 0 1 0 11.6" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" />
          <path class="n-arc-inner" d="M8.4 15.2a5.2 5.2 0 0 1 0-6.4M15.6 8.8a5.2 5.2 0 0 1 0 6.4" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" />
          <circle class="n-core" cx="12" cy="12" r="2.2" />
        </svg>

        <svg v-else-if="entry.iconType === 'usage'" class="i-bars" viewBox="0 0 24 24" aria-hidden="true">
          <rect class="n-b n-bar1" x="4" y="13" width="4" height="7" rx="1.5" />
          <rect class="n-bar2" x="10" y="9" width="4" height="11" rx="1.5" />
          <rect class="n-b n-bar3" x="16" y="5" width="4" height="15" rx="1.5" />
        </svg>

        <svg v-else-if="entry.iconType === 'assets'" class="i-wallet" viewBox="0 0 24 24" aria-hidden="true">
          <rect class="n-b n-back" x="4" y="6" width="16" height="12" rx="3" />
          <path class="n-front" d="M12 8.2 13.1 11l2.8 1.1-2.8 1.1L12 16l-1.1-2.8-2.8-1.1 2.8-1.1z" />
        </svg>

        <svg v-else-if="entry.iconType === 'extensions'" class="i-plug" viewBox="0 0 24 24" aria-hidden="true">
          <path class="n-pins" d="M9 4v4M15 4v4" fill="none" stroke="currentColor" stroke-width="2.1" stroke-linecap="round" />
          <path class="n-b n-head" d="M6.5 8h11v3.2a5.5 5.5 0 0 1-11 0z" />
          <path class="n-cord" d="M12 16.5V20" fill="none" stroke="currentColor" stroke-width="2.1" stroke-linecap="round" />
        </svg>

        <svg v-else class="i-gear" viewBox="0 0 24 24" aria-hidden="true">
          <g class="n-teeth">
            <path class="n-b" d="M10.2 3.2h3.6l.6 2.3a6.9 6.9 0 0 1 1.7.7l2-1.2 2.5 2.5-1.2 2c.3.5.5 1.1.7 1.7l2.3.6v3.6l-2.3.6a6.9 6.9 0 0 1-.7 1.7l1.2 2-2.5 2.5-2-1.2c-.5.3-1.1.5-1.7.7l-.6 2.3h-3.6l-.6-2.3a6.9 6.9 0 0 1-1.7-.7l-2 1.2-2.5-2.5 1.2-2a6.9 6.9 0 0 1-.7-1.7l-2.3-.6v-3.6l2.3-.6c.2-.6.4-1.2.7-1.7l-1.2-2 2.5-2.5 2 1.2c.5-.3 1.1-.5 1.7-.7z" />
          </g>
          <circle class="n-hub n-scene" cx="12" cy="12" r="3.2" />
        </svg>

        <span class="s2-rail-label">{{ entry.label }}</span>
      </router-link>
    </div>
  </nav>

  <!-- Desktop Borderless Surface Directory (Shown in Admin Console) -->
  <aside
    v-if="showAdminDirectory"
    id="directory"
    class="s2-directory hidden xl:flex xl:flex-col"
    :aria-label="t('nav.adminConsole')"
  >
    <nav ref="sidebarNavRef" class="sidebar-nav s2-dir-scroll scrollbar-hide">
      <div class="s2-dir-list">
        <template v-for="group in adminDirectoryGroups" :key="group.key">
          <h3 v-if="group.label" class="s2-dir-heading">{{ group.label }}</h3>

          <template v-for="item in group.items" :key="item.path">
            <template v-if="item.children?.length">
              <button
                type="button"
                class="s2-dir-link s2-dir-group-btn"
                :class="{ 'is-active': isGroupActive(item) && !isGroupExpanded(item) }"
                @click="handleGroupClick(item)"
              >
                <span class="min-w-0 flex-1 truncate text-left">{{ item.label }}</span>
                <ChevronDownIcon
                  class="h-3.5 w-3.5 flex-shrink-0 opacity-60 transition-transform"
                  :class="isGroupExpanded(item) ? 'rotate-180' : ''"
                />
              </button>
              <div v-if="isGroupExpanded(item)" class="s2-dir-children">
                <router-link
                  v-for="child in item.children"
                  :key="child.path"
                  :to="child.path"
                  class="s2-dir-link s2-dir-child"
                  :aria-current="route.path === child.path ? 'page' : undefined"
                  @click="handleMenuItemClick(child.path)"
                >
                  <span class="truncate">{{ child.label }}</span>
                </router-link>
              </div>
            </template>

            <router-link
              v-else
              :to="item.path"
              class="s2-dir-link"
              :aria-current="isActive(item.path) ? 'page' : undefined"
              :id="resolveTourId(item.path)"
              @click="handleMenuItemClick(item.path)"
            >
              <span v-if="item.iconSvg" class="sidebar-svg-icon h-4 w-4 flex-shrink-0" v-html="sanitizeSvg(item.iconSvg)"></span>
              <span class="truncate">{{ item.label }}</span>
            </router-link>
          </template>
        </template>
      </div>
    </nav>
  </aside>

  <!-- Mobile / Tablet Slide-Over Drawer (Full navigation & admin directory) -->
  <transition name="s2-drawer-fade">
    <div
      v-if="mobileOpen"
      class="fixed inset-0 z-40 xl:hidden"
      style="background: var(--s2-shade); backdrop-filter: blur(4px);"
      @click="closeMobile"
    ></div>
  </transition>

  <aside
    class="s2-mobile-drawer fixed inset-y-0 left-0 z-50 flex w-72 flex-col xl:hidden"
    :class="mobileOpen ? 'translate-x-0' : '-translate-x-full'"
    :aria-hidden="!mobileOpen"
  >
    <div class="sidebar-header flex items-center justify-between px-5">
      <div class="flex min-w-0 items-center gap-2.5">
        <router-link
          :to="homePath"
          class="sidebar-logo flex h-8 w-8 items-center justify-center overflow-hidden rounded-xl"
          @click="handleMenuItemClick(homePath)"
        >
          <img v-if="settingsLoaded" :src="siteLogo || '/logo.svg'" alt="Logo" class="h-full w-full object-contain" />
        </router-link>
        <div class="sidebar-brand">
          <router-link
            :to="homePath"
            class="sidebar-brand-title text-base font-semibold"
            style="color: var(--s2-ink);"
            @click="handleMenuItemClick(homePath)"
          >
            {{ siteName }}
          </router-link>
          <VersionBadge :version="siteVersion" />
        </div>
      </div>
      <button
        type="button"
        class="btn-ghost btn-icon"
        :aria-label="t('common.close')"
        @click="closeMobile"
      >
        <Icon name="x" size="sm" />
      </button>
    </div>

    <nav class="flex-1 overflow-y-auto px-3 py-3 scrollbar-hide">
      <!-- Admin section -->
      <template v-if="isAdmin">
        <div class="mb-5 space-y-1">
          <div class="px-3 pb-1 text-xs font-medium" style="color: var(--s2-sub);">
            {{ t('nav.adminConsole') }}
          </div>
          <template v-for="item in adminNavItems" :key="item.path">
            <template v-if="item.children?.length">
              <button
                type="button"
                class="s2-drawer-link w-full"
                :class="{ 'is-active': isGroupActive(item) && !isGroupExpanded(item) }"
                @click="handleGroupClick(item)"
              >
                <component :is="item.icon" class="h-4 w-4 flex-shrink-0" />
                <span class="min-w-0 flex-1 truncate text-left">{{ item.label }}</span>
                <ChevronDownIcon
                  class="h-4 w-4 flex-shrink-0 transition-transform"
                  :class="isGroupExpanded(item) ? 'rotate-180' : ''"
                />
              </button>
              <div v-if="isGroupExpanded(item)" class="ml-4 space-y-0.5 pl-2">
                <router-link
                  v-for="child in item.children"
                  :key="child.path"
                  :to="child.path"
                  class="s2-drawer-link"
                  :class="{ 'is-active': route.path === child.path }"
                  @click="handleMenuItemClick(child.path)"
                >
                  <component :is="child.icon" class="h-4 w-4 flex-shrink-0" />
                  <span class="truncate">{{ child.label }}</span>
                </router-link>
              </div>
            </template>
            <router-link
              v-else
              :to="item.path"
              class="s2-drawer-link"
              :class="{ 'is-active': isActive(item.path) }"
              @click="handleMenuItemClick(item.path)"
            >
              <span v-if="item.iconSvg" class="sidebar-svg-icon h-4 w-4 flex-shrink-0" v-html="sanitizeSvg(item.iconSvg)"></span>
              <component v-else :is="item.icon" class="h-4 w-4 flex-shrink-0" />
              <span class="truncate">{{ item.label }}</span>
            </router-link>
          </template>
        </div>

        <div v-if="!authStore.isSimpleMode" class="space-y-1">
          <div class="px-3 pb-1 text-xs font-medium" style="color: var(--s2-sub);">
            {{ t('nav.myAccount') }}
          </div>
          <router-link
            v-for="item in personalNavItems"
            :key="item.path"
            :to="item.path"
            class="s2-drawer-link"
            :class="{ 'is-active': isActive(item.path) }"
            @click="handleMenuItemClick(item.path)"
          >
            <span v-if="item.iconSvg" class="sidebar-svg-icon h-4 w-4 flex-shrink-0" v-html="sanitizeSvg(item.iconSvg)"></span>
            <component v-else :is="item.icon" class="h-4 w-4 flex-shrink-0" />
            <span class="truncate">{{ item.label }}</span>
          </router-link>
        </div>
      </template>

      <!-- Regular User section -->
      <template v-else-if="!appStore.backendModeEnabled">
        <div class="space-y-1">
          <router-link
            v-for="item in userNavItems"
            :key="item.path"
            :to="item.path"
            class="s2-drawer-link"
            :class="{ 'is-active': isActive(item.path) }"
            @click="handleMenuItemClick(item.path)"
          >
            <span v-if="item.iconSvg" class="sidebar-svg-icon h-4 w-4 flex-shrink-0" v-html="sanitizeSvg(item.iconSvg)"></span>
            <component v-else :is="item.icon" class="h-4 w-4 flex-shrink-0" />
            <span class="truncate">{{ item.label }}</span>
          </router-link>
        </div>
      </template>
    </nav>

    <div class="flex items-center justify-between px-4 py-3" style="border-top: 1px solid var(--s2-hair);">
      <span class="text-xs font-medium" style="color: var(--s2-sub);">{{ t('nav.theme') }}</span>
      <ThemeAppearanceSwitcher compact />
    </div>
  </aside>

  <!-- Mobile Bottom Floating Glass Dock -->
  <nav
    v-if="!appStore.backendModeEnabled && mobileDockEntries.length > 0"
    class="s2-mobile-dock lg:hidden"
    :aria-label="t('nav.dashboard')"
  >
    <div class="s2-mobile-dock-slab">
      <router-link
        v-for="entry in mobileDockEntries"
        :key="entry.key"
        :to="entry.to"
        class="s2-mobile-dock-item"
        :aria-current="entry.key === activeRailEntry?.key ? 'page' : undefined"
        :aria-label="entry.label"
        :title="entry.label"
      >
        <svg v-if="entry.iconType === 'home'" viewBox="0 0 24 24" aria-hidden="true">
          <path class="n-b" d="M5 10.6 12 5l7 5.6V19a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2z" />
          <path d="M3 11.2 12 4l9 7.2-1.3 1.6L12 6.6 4.3 12.8z" />
        </svg>
        <svg v-else-if="entry.iconType === 'keys'" viewBox="0 0 24 24" aria-hidden="true">
          <circle class="n-b" cx="8.5" cy="12" r="4.8" />
          <path d="M12.6 10.9h7.9a1.1 1.1 0 0 1 0 2.2h-1.8v2a1 1 0 0 1-2 0v-2h-1.4v1.4a1 1 0 0 1-2 0v-1.4h-.7z" />
        </svg>
        <svg v-else-if="entry.iconType === 'dedicated'" viewBox="0 0 24 24" aria-hidden="true">
          <path class="n-b" d="M12 3 5 6v5.8c0 4.6 3 8 7 9.2 4-1.2 7-4.6 7-9.2V6l-7-3z" />
          <path d="m9.2 12.1 2 2 3.8-4" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" />
        </svg>
        <svg v-else-if="entry.iconType === 'usage'" viewBox="0 0 24 24" aria-hidden="true">
          <rect class="n-b" x="4" y="13" width="4" height="7" rx="1.5" />
          <rect x="10" y="9" width="4" height="11" rx="1.5" />
          <rect class="n-b" x="16" y="5" width="4" height="15" rx="1.5" />
        </svg>
        <svg v-else viewBox="0 0 24 24" aria-hidden="true">
          <circle class="n-b" cx="12" cy="12" r="4.2" />
          <path d="M12 2v3M12 19v3M2 12h3M19 12h3" fill="none" stroke="currentColor" stroke-width="2.1" stroke-linecap="round" />
        </svg>
      </router-link>
    </div>
  </nav>
</template>

<script setup lang="ts">
import { computed, h, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useAdminSettingsStore, useAppStore, useAuthStore, useOnboardingStore } from '@/stores'
import VersionBadge from '@/components/common/VersionBadge.vue'
import ThemeAppearanceSwitcher from '@/components/common/ThemeAppearanceSwitcher.vue'
import Icon from '@/components/icons/Icon.vue'
import { sanitizeSvg } from '@/utils/sanitize'
import { sanitizeUrl } from '@/utils/url'
import { FeatureFlags, makeSidebarFlag } from '@/utils/featureFlags'
import { resolveSiteBillingMode } from '@/utils/siteBillingMode'
import { useBatchImageAccess } from '@/composables/useBatchImageAccess'

interface NavItem {
  path: string
  label: string
  icon: unknown
  iconSvg?: string
  hideInSimpleMode?: boolean
  children?: NavItem[]
  expandOnly?: boolean
  featureFlag?: () => boolean | undefined
}

interface RailEntry {
  key: string
  label: string
  to: string
  iconType: 'home' | 'keys' | 'dedicated' | 'channels' | 'usage' | 'assets' | 'extensions' | 'admin'
  matchPaths: string[]
  isAdminEntry?: boolean
}

function applyFeatureFlags(items: NavItem[]): NavItem[] {
  const out: NavItem[] = []
  for (const item of items) {
    if (item.featureFlag && item.featureFlag() === false) continue
    if (item.children) {
      out.push({ ...item, children: applyFeatureFlags(item.children) })
    } else {
      out.push(item)
    }
  }
  return out
}

const { t } = useI18n()

const route = useRoute()
const router = useRouter()
const appStore = useAppStore()
const authStore = useAuthStore()
const onboardingStore = useOnboardingStore()
const adminSettingsStore = useAdminSettingsStore()
const { canUseBatchImage, refreshBatchImageAccess } = useBatchImageAccess()

const mobileOpen = computed(() => appStore.mobileOpen)
const isAdmin = computed(() => authStore.isAdmin)
const sidebarNavRef = ref<HTMLElement | null>(null)
const railHovered = ref(false)
const hitKey = ref<string | null>(null)
const prevRailIndex = ref<number>(-1)
const railMoveDir = ref<'down' | 'up'>('down')

const homePath = computed(() => (isAdmin.value ? '/admin/dashboard' : '/dashboard'))
const isAdminRoute = computed(() => route.path.startsWith('/admin'))
const showAdminDirectory = computed(() => isAdmin.value && isAdminRoute.value)

const groupExpandOverrides = ref<Map<string, boolean>>(new Map())

const siteName = computed(() => appStore.siteName)
const siteLogo = computed(() => sanitizeUrl(appStore.siteLogo || '', { allowRelative: true, allowDataUrl: true }))
const siteVersion = computed(() => appStore.siteVersion)
const settingsLoaded = computed(() => appStore.publicSettingsLoaded)

// Icon render helpers (preserved for drawer & existing nav declarations)
const DashboardIcon = { render: () => h(Icon, { name: 'grid', size: 'sm' }) }
const KeyIcon = { render: () => h(Icon, { name: 'key', size: 'sm' }) }
const DedicatedAccountIcon = { render: () => h(Icon, { name: 'shield', size: 'sm' }) }
const BatchImageIcon = { render: () => h(Icon, { name: 'sparkles', size: 'sm' }) }
const ChartIcon = { render: () => h(Icon, { name: 'chart', size: 'sm' }) }
const GiftIcon = { render: () => h(Icon, { name: 'gift', size: 'sm' }) }
const UserIcon = { render: () => h(Icon, { name: 'user', size: 'sm' }) }
const UsersIcon = { render: () => h(Icon, { name: 'users', size: 'sm' }) }
const FolderIcon = { render: () => h(Icon, { name: 'inbox', size: 'sm' }) }
const GlobeIcon = { render: () => h(Icon, { name: 'globe', size: 'sm' }) }
const ServerIcon = { render: () => h(Icon, { name: 'server', size: 'sm' }) }
const TicketIcon = { render: () => h(Icon, { name: 'gift', size: 'sm' }) }
const CogIcon = { render: () => h(Icon, { name: 'cog', size: 'sm' }) }
const CreditCardIcon = { render: () => h(Icon, { name: 'creditCard', size: 'sm' }) }
const RechargeSubscriptionIcon = { render: () => h(Icon, { name: 'creditCard', size: 'sm' }) }
const OrderListIcon = { render: () => h(Icon, { name: 'document', size: 'sm' }) }
const OrderIcon = { render: () => h(Icon, { name: 'document', size: 'sm' }) }
const BellIcon = { render: () => h(Icon, { name: 'bell', size: 'sm' }) }
const ChannelIcon = { render: () => h(Icon, { name: 'grid', size: 'sm' }) }
const PluginIcon = { render: () => h(Icon, { name: 'cube', size: 'sm' }) }
const SignalIcon = { render: () => h(Icon, { name: 'bolt', size: 'sm' }) }
const ShieldIcon = { render: () => h(Icon, { name: 'shield', size: 'sm' }) }
const PriceTagIcon = { render: () => h(Icon, { name: 'dollar', size: 'sm' }) }
const MCPIcon = { render: () => h(Icon, { name: 'mcp' }) }
const ChevronDownIcon = { render: () => h(Icon, { name: 'chevronDown', size: 'sm' }) }

const flagChannelMonitor = makeSidebarFlag(FeatureFlags.channelMonitor)
const flagPayment = makeSidebarFlag(FeatureFlags.payment)
const flagAvailableChannels = makeSidebarFlag(FeatureFlags.availableChannels)
const flagSubscription = makeSidebarFlag(FeatureFlags.subscription)
const flagModelPlaza = makeSidebarFlag(FeatureFlags.modelPlaza)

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
const flagAffiliate = makeSidebarFlag(FeatureFlags.affiliate)
const flagRiskControl = makeSidebarFlag(FeatureFlags.riskControl)
const flagPluginManagement = makeSidebarFlag(FeatureFlags.pluginManagement)
const flagMCP = makeSidebarFlag(FeatureFlags.mcp)
const flagOpsMonitoring = () => adminSettingsStore.opsMonitoringEnabled
const flagAdminPayment = () => adminSettingsStore.paymentEnabled
const flagBatchImageAccess = () => canUseBatchImage.value

const customMenuItemsForUser = computed(() => {
  const items = appStore.cachedPublicSettings?.custom_menu_items ?? []
  return items
    .filter((item) => item.visibility === 'user')
    .sort((a, b) => a.sort_order - b.sort_order)
})

const customMenuItemsForAdmin = computed(() => {
  return adminSettingsStore.customMenuItems
    .filter((item) => item.visibility === 'admin')
    .sort((a, b) => a.sort_order - b.sort_order)
})

function buildSelfNavItems(withDashboard: boolean): NavItem[] {
  const items: NavItem[] = []
  if (withDashboard) {
    items.push({ path: '/dashboard', label: t('nav.dashboard'), icon: DashboardIcon })
  }
  items.push(
    { path: '/keys', label: t('nav.apiKeys'), icon: KeyIcon },
    { path: '/dedicated-accounts', label: t('nav.dedicatedAccounts'), icon: DedicatedAccountIcon, hideInSimpleMode: true },
    { path: '/batch-image', label: t('nav.batchImage'), icon: BatchImageIcon, hideInSimpleMode: true, featureFlag: flagBatchImageAccess },
    { path: '/usage', label: t('nav.usage'), icon: ChartIcon, hideInSimpleMode: true },
    { path: '/available-channels', label: t('nav.availableChannels'), icon: ChannelIcon, hideInSimpleMode: true, featureFlag: flagAvailableChannels },
    { path: '/monitor', label: t('nav.channelStatus'), icon: SignalIcon, featureFlag: flagChannelMonitor },
    { path: '/subscriptions', label: t('nav.mySubscriptions'), icon: CreditCardIcon, hideInSimpleMode: true, featureFlag: flagSubscription },
    { path: '/purchase', label: purchaseNavLabel.value, icon: RechargeSubscriptionIcon, hideInSimpleMode: true, featureFlag: flagPayment },
    { path: '/orders', label: t('nav.myOrders'), icon: OrderListIcon, hideInSimpleMode: true, featureFlag: flagPayment },
    { path: '/redeem', label: t('nav.redeem'), icon: GiftIcon, hideInSimpleMode: true },
    { path: '/affiliate', label: t('nav.affiliate'), icon: UsersIcon, hideInSimpleMode: true, featureFlag: flagAffiliate },
    { path: '/profile', label: t('nav.profile'), icon: UserIcon },
    { path: '/settings/mcp', label: t('mcp.title'), icon: MCPIcon, featureFlag: flagMCP },
    ...customMenuItemsForUser.value.map((item): NavItem => ({
      path: `/custom/${item.id}`,
      label: item.label,
      icon: null,
      iconSvg: item.icon_svg,
    })),
  )
  return items
}

function finalizeNav(items: NavItem[]): NavItem[] {
  const visible = applyFeatureFlags(items)
  return authStore.isSimpleMode ? visible.filter((item) => !item.hideInSimpleMode) : visible
}

const userNavItems = computed((): NavItem[] => finalizeNav(buildSelfNavItems(true)))
const personalNavItems = computed((): NavItem[] => finalizeNav(buildSelfNavItems(false)))

const adminNavItems = computed((): NavItem[] => {
  const baseItems: NavItem[] = [
    { path: '/admin/dashboard', label: t('nav.dashboard'), icon: DashboardIcon },
    { path: '/admin/ops', label: t('nav.ops'), icon: ChartIcon, featureFlag: flagOpsMonitoring },
    { path: '/admin/users', label: t('nav.users'), icon: UsersIcon, hideInSimpleMode: true },
    { path: '/admin/groups', label: t('nav.groups'), icon: FolderIcon },
    {
      path: '/admin/channels',
      label: t('nav.channelManagement'),
      icon: ChannelIcon,
      hideInSimpleMode: true,
      expandOnly: true,
      children: [
        { path: '/admin/channels/pricing', label: t('nav.channelPricing'), icon: PriceTagIcon },
        { path: '/admin/channels/monitor', label: t('nav.channelMonitor'), icon: SignalIcon, featureFlag: flagChannelMonitor },
      ],
    },
    { path: '/admin/subscriptions', label: t('nav.subscriptions'), icon: CreditCardIcon, hideInSimpleMode: true, featureFlag: flagSubscription },
    { path: '/admin/accounts', label: t('nav.accounts'), icon: GlobeIcon },
    { path: '/admin/benchmarks', label: t('nav.benchmarks', '评测画廊'), icon: ChartIcon },
    { path: '/admin/plugins', label: t('nav.plugins'), icon: PluginIcon, featureFlag: flagPluginManagement },
    { path: '/admin/announcements', label: t('nav.announcements'), icon: BellIcon },
    { path: '/admin/proxies', label: t('nav.proxies'), icon: ServerIcon },
    {
      path: '/admin/security-audit',
      label: t('nav.securityAudit'),
      icon: ShieldIcon,
      expandOnly: true,
      featureFlag: flagRiskControl,
      children: [
        { path: '/admin/risk-control', label: t('nav.contentModeration'), icon: ShieldIcon },
        { path: '/admin/prompt-audit', label: t('nav.promptAudit'), icon: ShieldIcon },
      ],
    },
    { path: '/admin/redeem', label: t('nav.redeemCodes'), icon: TicketIcon, hideInSimpleMode: true },
    { path: '/admin/promo-codes', label: t('nav.promoCodes'), icon: GiftIcon, hideInSimpleMode: true },
    {
      path: '/admin/affiliates',
      label: t('nav.affiliateManagement'),
      icon: UsersIcon,
      hideInSimpleMode: true,
      expandOnly: true,
      featureFlag: flagAffiliate,
      children: [
        { path: '/admin/affiliates/invites', label: t('nav.affiliateInviteRecords'), icon: UsersIcon },
        { path: '/admin/affiliates/rebates', label: t('nav.affiliateRebateRecords'), icon: OrderIcon },
        { path: '/admin/affiliates/transfers', label: t('nav.affiliateTransferRecords'), icon: CreditCardIcon },
      ],
    },
    {
      path: '/admin/orders',
      label: t('nav.orderManagement'),
      icon: OrderIcon,
      hideInSimpleMode: true,
      expandOnly: true,
      featureFlag: flagAdminPayment,
      children: [
        { path: '/admin/orders/dashboard', label: t('nav.paymentDashboard'), icon: ChartIcon },
        { path: '/admin/orders', label: t('nav.orderManagement'), icon: OrderIcon },
        { path: '/admin/orders/plans', label: t('nav.paymentPlans'), icon: CreditCardIcon },
      ],
    },
    { path: '/admin/usage', label: t('nav.usage'), icon: ChartIcon },
    { path: '/admin/audit-logs', label: t('nav.auditLogs'), icon: ShieldIcon, hideInSimpleMode: true }
  ]

  const visible = applyFeatureFlags(baseItems)

  if (authStore.isSimpleMode) {
    const filtered = visible.filter((item) => !item.hideInSimpleMode)
    filtered.push({ path: '/keys', label: t('nav.apiKeys'), icon: KeyIcon })
    if (flagMCP()) filtered.push({ path: '/settings/mcp', label: t('mcp.title'), icon: MCPIcon })
    filtered.push({ path: '/admin/settings', label: t('nav.settings'), icon: CogIcon })
    for (const cm of customMenuItemsForAdmin.value) {
      filtered.push({ path: `/custom/${cm.id}`, label: cm.label, icon: null, iconSvg: cm.icon_svg })
    }
    return filtered
  }

  visible.push({ path: '/admin/settings', label: t('nav.settings'), icon: CogIcon })
  for (const cm of customMenuItemsForAdmin.value) {
    visible.push({ path: `/custom/${cm.id}`, label: cm.label, icon: null, iconSvg: cm.icon_svg })
  }
  return visible
})

// Semantic grouping for Borderless Admin Directory (#directory)
const adminDirectoryGroups = computed(() => {
  const byPath = new Map(adminNavItems.value.map((i) => [i.path, i]))
  const pick = (paths: string[]) => paths.map((p) => byPath.get(p)).filter((x): x is NavItem => Boolean(x))
  const knownPaths = new Set([
    '/admin/dashboard',
    '/admin/ops',
    '/admin/usage',
    '/admin/users',
    '/admin/groups',
    '/admin/subscriptions',
    '/admin/accounts',
    '/admin/benchmarks',
    '/admin/channels',
    '/admin/proxies',
    '/admin/plugins',
    '/admin/orders',
    '/admin/redeem',
    '/admin/promo-codes',
    '/admin/affiliates',
    '/admin/security-audit',
    '/admin/audit-logs',
    '/admin/announcements',
    '/admin/settings',
    '/keys',
    '/settings/mcp'
  ])

  const customItems = adminNavItems.value.filter((i) => !knownPaths.has(i.path))
  const groups = [
    { key: 'overview', label: t('nav.dirGroups.overview'), items: pick(['/admin/dashboard', '/admin/ops', '/admin/usage']) },
    { key: 'users', label: t('nav.dirGroups.users'), items: pick(['/admin/users', '/admin/groups', '/admin/subscriptions']) },
    { key: 'resources', label: t('nav.dirGroups.resources'), items: pick(['/admin/accounts', '/admin/benchmarks', '/admin/channels', '/admin/proxies', '/admin/plugins', '/keys', '/settings/mcp']) },
    { key: 'commerce', label: t('nav.dirGroups.commerce'), items: pick(['/admin/orders', '/admin/redeem', '/admin/promo-codes', '/admin/affiliates']) },
    { key: 'system', label: t('nav.dirGroups.system'), items: pick(['/admin/security-audit', '/admin/audit-logs', '/admin/announcements', '/admin/settings']) },
    { key: 'custom', label: t('nav.dirGroups.custom'), items: customItems }
  ]

  return groups.filter((g) => g.items.length > 0)
})

// Compact, C-end-friendly Floating Glass-Slab Rail entries (6-7 core entries + Admin entry)
const railEntries = computed<RailEntry[]>(() => {
  const entries: RailEntry[] = []
  const selfItems = isAdmin.value ? personalNavItems.value : userNavItems.value
  const hasPath = (p: string) => selfItems.some((item) => item.path === p)

  if (!appStore.backendModeEnabled && !(isAdmin.value && authStore.isSimpleMode)) {
    entries.push({
      key: 'dashboard',
      label: t('nav.dashboard'),
      to: '/dashboard',
      iconType: 'home',
      matchPaths: ['/dashboard']
    })

    if (hasPath('/keys')) {
      entries.push({
        key: 'keys',
        label: t('nav.apiKeys'),
        to: '/keys',
        iconType: 'keys',
        matchPaths: ['/keys']
      })
    }

    if (hasPath('/dedicated-accounts')) {
      entries.push({
        key: 'dedicated',
        label: t('nav.dedicatedAccounts'),
        to: '/dedicated-accounts',
        iconType: 'dedicated',
        matchPaths: ['/dedicated-accounts']
      })
    }

    // Channels & Models group
    const channelPaths: string[] = []
    if (hasPath('/available-channels')) channelPaths.push('/available-channels')
    if (hasPath('/monitor')) channelPaths.push('/monitor')
    if (flagModelPlaza() !== false) channelPaths.push('/model-plaza')
    if (channelPaths.length > 0) {
      const target = channelPaths[0] === '/model-plaza' ? '/model-plaza?embedded=1' : channelPaths[0]
      entries.push({
        key: 'channels',
        label: channelPaths.length === 1 && channelPaths[0] === '/monitor' ? t('nav.channelStatus') : t('nav.channelsAndModels'),
        to: target,
        iconType: 'channels',
        matchPaths: channelPaths
      })
    }

    // Usage & Billing group
    const usagePaths = ['/usage', '/subscriptions', '/orders'].filter(hasPath)
    if (usagePaths.length > 0) {
      entries.push({
        key: 'usage',
        label: usagePaths.length === 1 ? t('nav.usage') : t('nav.usageAndBilling'),
        to: usagePaths[0],
        iconType: 'usage',
        matchPaths: usagePaths
      })
    }

    // Assets & Benefits group
    const assetPaths = ['/purchase', '/redeem', '/affiliate'].filter(hasPath)
    if (assetPaths.length > 0) {
      entries.push({
        key: 'assets',
        label: assetPaths.length === 1 ? purchaseNavLabel.value : t('nav.assetsAndBenefits'),
        to: assetPaths[0],
        iconType: 'assets',
        matchPaths: assetPaths
      })
    }

    // Extensions & MCP group
    const extPaths = [
      ...['/settings/mcp', '/batch-image'].filter(hasPath),
      ...customMenuItemsForUser.value.map((c) => `/custom/${c.id}`)
    ]
    if (extPaths.length > 0) {
      entries.push({
        key: 'extensions',
        label: extPaths.length === 1 && extPaths[0] === '/settings/mcp' ? t('mcp.title') : t('nav.extensions'),
        to: extPaths[0],
        iconType: 'extensions',
        matchPaths: extPaths
      })
    }
  }

  if (isAdmin.value) {
    entries.push({
      key: 'admin',
      label: t('nav.adminConsole'),
      to: '/admin/dashboard',
      iconType: 'admin',
      matchPaths: ['/admin'],
      isAdminEntry: true
    })
  }

  return entries
})

const activeRailIndex = computed(() => {
  const path = route.path
  return railEntries.value.findIndex((entry) =>
    entry.matchPaths.some((mp) => path === mp || path.startsWith(mp + '/'))
  )
})

const activeRailEntry = computed(() =>
  activeRailIndex.value >= 0 ? railEntries.value[activeRailIndex.value] : null
)

watch(activeRailIndex, (next, prev) => {
  if (prev >= 0 && next >= 0 && next !== prev) {
    railMoveDir.value = next > prev ? 'down' : 'up'
  }
  prevRailIndex.value = next
})

const railIndicatorStyle = computed(() => {
  const idx = activeRailIndex.value
  if (idx < 0) return {}
  const entries = railEntries.value
  const hasAdminBefore = entries.slice(0, idx + 1).some((e) => e.isAdminEntry)
  const adminGap = hasAdminBefore ? 14 : 0
  const total = entries.length
  const totalAdminGap = entries.some((e) => e.isAdminEntry) ? 14 : 0
  const cellStep = 'calc(var(--nav-cell) + var(--s2-half))'
  return {
    '--t': `calc(var(--nav-inset) + ${idx} * ${cellStep} + ${adminGap}px)`,
    '--b': `calc(var(--nav-inset) + ${total - 1 - idx} * ${cellStep} + ${totalAdminGap - adminGap}px)`
  }
})

const mobileDockEntries = computed(() => {
  const preferred = ['dashboard', 'keys', 'dedicated', 'usage', 'admin']
  const list = preferred
    .map((k) => railEntries.value.find((e) => e.key === k))
    .filter((e): e is RailEntry => Boolean(e))
  return list.slice(0, 5)
})

function resolveTourId(path: string): string | undefined {
  if (path === '/admin/accounts') return 'sidebar-channel-manage'
  if (path === '/admin/groups') return 'sidebar-group-manage'
  if (path === '/admin/redeem') return 'sidebar-wallet'
  return undefined
}

function onRailClick(entry: RailEntry) {
  hitKey.value = entry.key
  setTimeout(() => {
    if (hitKey.value === entry.key) hitKey.value = null
  }, 450)
  handleMenuItemClick(entry.to)
}

function onRailFocusOut(event: FocusEvent) {
  const current = event.currentTarget as HTMLElement | null
  if (current && !current.contains(event.relatedTarget as Node | null)) {
    railHovered.value = false
  }
}

function closeMobile() {
  appStore.setMobileOpen(false)
}

function handleMenuItemClick(itemPath: string) {
  if (mobileOpen.value) {
    setTimeout(() => {
      appStore.setMobileOpen(false)
    }, 150)
  }

  const pathToSelector: Record<string, string> = {
    '/admin/groups': '#sidebar-group-manage',
    '/admin/accounts': '#sidebar-channel-manage',
    '/keys': '[data-tour="sidebar-my-keys"]'
  }

  const selector = pathToSelector[itemPath]
  if (selector && onboardingStore.isCurrentStep(selector)) {
    onboardingStore.nextStep(500)
  }
}

function isActive(path: string): boolean {
  return route.path === path || route.path.startsWith(path + '/')
}

function isGroupActive(item: NavItem): boolean {
  if (!item.children) return false
  return item.children.some((child) => route.path === child.path)
}

function isGroupExpanded(item: NavItem): boolean {
  const override = groupExpandOverrides.value.get(item.path)
  if (override !== undefined) return override
  return isGroupActive(item)
}

function toggleGroup(item: NavItem) {
  groupExpandOverrides.value.set(item.path, !isGroupExpanded(item))
}

function handleGroupClick(item: NavItem) {
  if (item.expandOnly) {
    toggleGroup(item)
    return
  }
  if (route.path !== item.path) {
    router.push(item.path)
  }
  groupExpandOverrides.value.set(item.path, true)
}

watch(
  isAdmin,
  (v) => {
    if (v) {
      adminSettingsStore.fetch()
    }
  },
  { immediate: true }
)

onMounted(() => {
  void refreshBatchImageAccess()
  if (isAdmin.value) {
    adminSettingsStore.fetch()
  }
  if (appStore.sidebarScrollTop > 0 && sidebarNavRef.value) {
    void nextTick(() => {
      if (sidebarNavRef.value) {
        sidebarNavRef.value.scrollTop = appStore.sidebarScrollTop
      }
    })
  }
})

onBeforeUnmount(() => {
  if (sidebarNavRef.value) {
    appStore.sidebarScrollTop = sidebarNavRef.value.scrollTop
  }
})
</script>

<style scoped>
/* ==========================================================================
   Floating Glass-Slab Left Rail
   ========================================================================== */
.s2-rail {
  position: fixed;
  left: var(--nav-edge);
  top: var(--nav-axis);
  transform: translateY(-50%);
  z-index: 35;
}

.s2-rail-slab {
  position: relative;
  display: grid;
  gap: var(--s2-half);
  padding: var(--nav-inset);
  background: var(--slab);
  backdrop-filter: blur(20px) saturate(1.4);
  box-shadow: var(--slab-shadow);
  border-radius: calc(var(--s2-radius-tool) + var(--nav-inset));
}

.s2-rail-light {
  position: absolute;
  inset: 0;
  border-radius: inherit;
  overflow: hidden;
  pointer-events: none;
}

.s2-rail-light::after {
  content: '';
  position: absolute;
  left: -30%;
  right: -30%;
  top: 0;
  height: calc(var(--nav-cell) * 2.6);
  transform: translateY(calc(var(--t, 0px) - var(--nav-cell) * 0.8));
  background: radial-gradient(closest-side, var(--nav-beam), transparent);
  transition: transform var(--s2-glide) calc(var(--s2-beat) * 2);
}

.s2-rail-tile {
  position: absolute;
  inset: var(--t, 6px) var(--nav-inset) var(--b, 6px);
  border-radius: var(--s2-radius-tool);
  background: var(--nav-thumb);
  box-shadow: var(--nav-thumb-shadow);
  pointer-events: none;
}

.s2-rail-tile.down {
  transition: bottom var(--s2-glide), top var(--s2-glide) calc(var(--s2-beat) * 3);
}

.s2-rail-tile.up {
  transition: top var(--s2-glide), bottom var(--s2-glide) calc(var(--s2-beat) * 3);
}

.s2-rail-item {
  position: relative;
  z-index: 1;
  display: grid;
  place-items: center;
  width: var(--nav-cell);
  height: var(--nav-cell);
  border-radius: var(--s2-radius-tool);
  color: var(--s2-body);
  text-decoration: none;
  transition: color var(--s2-tap), background-color var(--s2-tap);
}

.s2-rail-item:hover {
  color: var(--s2-ink);
}

.s2-rail-item:not([aria-current]):hover {
  background: var(--nav-hover);
}

.s2-rail-item[aria-current] {
  color: var(--s2-active);
}

.s2-rail-admin {
  margin-top: 14px;
}

.s2-rail-admin::before {
  content: '';
  position: absolute;
  left: 50%;
  top: -8px;
  width: 20px;
  height: 1px;
  transform: translate(-50%, -50%);
  background: color-mix(in srgb, var(--s2-ink) 14%, transparent);
  pointer-events: none;
}

/* Hover-reveal labels over right-fading masked haze */
.s2-rail::before {
  content: '';
  position: absolute;
  z-index: -1;
  inset: -40px auto -40px calc(-1 * var(--nav-edge));
  width: calc(var(--nav-edge) + 230px);
  background: var(--nav-haze);
  backdrop-filter: blur(12px);
  pointer-events: none;
  opacity: 0;
  transition: opacity var(--s2-out);
  mask:
    linear-gradient(90deg, var(--s2-ink) 70%, transparent),
    linear-gradient(transparent, var(--s2-ink) 14%, var(--s2-ink) 86%, transparent);
  mask-composite: intersect;
}

.s2-rail.open::before {
  opacity: 1;
  transition: opacity var(--s2-glide);
}

.s2-rail.open::after {
  content: '';
  position: absolute;
  z-index: -1;
  inset: 0 -128px 0 100%;
}

.s2-rail-label {
  position: absolute;
  left: 100%;
  top: 0;
  height: calc(100% + var(--s2-half));
  min-width: 120px;
  padding-left: calc(var(--nav-inset) + var(--s2-s4));
  display: flex;
  align-items: center;
  font: var(--s2-text);
  font-weight: 500;
  white-space: nowrap;
  color: var(--s2-sub);
  opacity: 0;
  transform: translateX(-6px);
  pointer-events: none;
  transition: opacity var(--s2-out), transform var(--s2-out), color var(--s2-tap);
}

.s2-rail.open .s2-rail-label {
  opacity: 1;
  transform: translateX(0);
  pointer-events: auto;
  transition:
    opacity var(--s2-glide) calc(var(--s2-beat) * var(--i, 0)),
    transform var(--s2-glide) calc(var(--s2-beat) * var(--i, 0)),
    color var(--s2-tap);
}

.s2-rail-item:is(:hover, :focus-visible) .s2-rail-label {
  color: var(--s2-ink);
}

.s2-rail-item[aria-current] .s2-rail-label {
  color: var(--s2-active-text);
}

/* ==========================================================================
   Animated Duotone Icons (Prepare on hover, land on click, calm when active)
   ========================================================================== */
.s2-rail-item svg {
  width: var(--nav-glyph);
  height: var(--nav-glyph);
  fill: currentColor;
  overflow: visible;
  transition: scale var(--s2-pop);
}

.s2-rail-item:active svg {
  scale: 0.86;
}

.s2-rail-item svg * {
  transform-box: fill-box;
  transform-origin: 50% 50%;
  transition: translate var(--s2-pop), rotate var(--s2-pop), scale var(--s2-pop);
}

.s2-rail-item .n-scene {
  fill: var(--s2-panel);
  transition: none;
}

.s2-rail-item .n-b {
  opacity: 0.44;
  transition: opacity var(--s2-tap), color var(--s2-tap);
}

.s2-rail-item[aria-current] .n-b {
  opacity: 1;
  color: color-mix(in srgb, var(--s2-active) 16%, var(--s2-tag-7));
}

:global(.dark) .s2-rail-item[aria-current] .n-b,
:global([data-theme='dark']) .s2-rail-item[aria-current] .n-b {
  color: color-mix(in srgb, var(--s2-active) 50%, var(--s2-tag-7));
}

/* Home */
.s2-rail-item .i-home :is(.n-wall, .n-door) { transform-origin: 50% 100%; }
.s2-rail-item:not([aria-current]):hover .n-roof { translate: 0 -1.8px; }
.s2-rail-item:not([aria-current]):hover .n-door { scale: 1.12 1.24; }
.s2-rail-item.hit .n-roof { animation: s2-roof var(--s2-land); }
@keyframes s2-roof { from { translate: 0 -4px; } }

/* Keys */
.s2-rail-item:not([aria-current]):hover .n-ring { rotate: -14deg; }
.s2-rail-item:not([aria-current]):hover .n-shaft { translate: 1.2px 0; }
.s2-rail-item.hit .n-ring { animation: s2-key-turn var(--s2-land); }
@keyframes s2-key-turn { from { rotate: -32deg; } }

/* Dedicated Shield */
.s2-rail-item:not([aria-current]):hover .n-plate { scale: 1.08; }
.s2-rail-item.hit .n-plate { animation: s2-shield-land var(--s2-land); }
@keyframes s2-shield-land { from { scale: 0.86; } }

/* Signal */
.s2-rail-item:not([aria-current]):hover .n-arc-outer { scale: 1.1; }
.s2-rail-item:not([aria-current]):hover .n-core { scale: 1.18; }

/* Bars */
.s2-rail-item .i-bars rect { transform-origin: 50% 100%; }
.s2-rail-item:not([aria-current]):hover .n-bar2 { scale: 1 1.2; }
.s2-rail-item:not([aria-current]):hover .n-bar3 { scale: 1 1.12; }

/* Wallet / Assets */
.s2-rail-item:not([aria-current]):hover .n-front { rotate: 18deg; scale: 1.15; }

/* Plug */
.s2-rail-item:not([aria-current]):hover .n-pins { translate: 0 -1.4px; }
.s2-rail-item:not([aria-current]):hover :is(.n-head, .n-cord) { translate: 0 1px; }

/* Gear */
.s2-rail-item .n-teeth,
.s2-rail-item .n-teeth * { transform-box: view-box; transform-origin: 12px 12px; }
.s2-rail-item:not([aria-current]):hover .n-teeth { rotate: 22.5deg; }
.s2-rail-item:not([aria-current]):hover .n-hub { scale: 0.85; }
.s2-rail-item.hit .n-teeth { animation: s2-gear-turn var(--s2-land); }
@keyframes s2-gear-turn { from { rotate: -22.5deg; } }

/* ==========================================================================
   Borderless Admin Surface Directory (#directory)
   ========================================================================== */
.s2-directory {
  position: fixed;
  z-index: 20;
  left: calc(var(--nav-line) - var(--dir-bleed));
  top: var(--nav-top);
  bottom: 0;
  width: calc(var(--dir-width) + var(--dir-bleed));
  padding: var(--s2-s2) 0 var(--s2-s6);
}

.s2-dir-scroll {
  padding-inline: 2px;
}

.s2-dir-list {
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.s2-dir-heading {
  padding: var(--s2-s4) var(--dir-bleed) var(--s2-s1);
  font: var(--s2-caption);
  color: var(--s2-sub);
}

.s2-dir-heading:first-child {
  padding-top: var(--s2-s1);
}

.s2-dir-link {
  display: flex;
  align-items: center;
  gap: var(--s2-s2);
  height: var(--s2-compact);
  padding-inline: var(--dir-bleed);
  border-radius: var(--s2-radius);
  font: var(--s2-label);
  color: var(--s2-body);
  text-decoration: none;
  cursor: pointer;
  transition: color var(--s2-tap), background-color var(--s2-tap);
}

.s2-dir-link:hover {
  background: var(--s2-fill);
  color: var(--s2-ink);
}

.s2-dir-link[aria-current='page'],
.s2-dir-link.is-active {
  background: var(--s2-panel);
  color: var(--s2-active-text);
  box-shadow: 0 1px 2px color-mix(in srgb, var(--s2-ink) 5%, transparent);
}

:global(.dark) .s2-dir-link[aria-current='page'],
:global([data-theme='dark']) .s2-dir-link[aria-current='page'],
:global(.dark) .s2-dir-link.is-active,
:global([data-theme='dark']) .s2-dir-link.is-active {
  background: var(--s2-raised);
  box-shadow: none;
}

.s2-dir-children {
  display: flex;
  flex-direction: column;
  gap: 2px;
  padding-left: var(--s2-s3);
}

.s2-dir-child {
  font-size: 12.5px;
  height: 30px;
}

/* ==========================================================================
   Mobile Slide-Over Drawer & Bottom Glass Dock
   ========================================================================== */
.s2-mobile-drawer {
  background: var(--s2-raised);
  box-shadow: var(--s2-overlay);
  transition: transform var(--s2-glide);
}

.s2-drawer-fade-enter-active {
  transition: opacity var(--s2-tap);
}

.s2-drawer-fade-leave-active {
  transition: opacity var(--s2-out);
}

.s2-drawer-fade-enter-from,
.s2-drawer-fade-leave-to {
  opacity: 0;
}

.s2-drawer-link {
  display: flex;
  align-items: center;
  gap: var(--s2-s3);
  height: 38px;
  padding-inline: var(--s2-s3);
  border-radius: var(--s2-radius);
  font: var(--s2-label);
  color: var(--s2-body);
  text-decoration: none;
  transition: background-color var(--s2-tap), color var(--s2-tap);
}

.s2-drawer-link:hover {
  background: var(--s2-hover);
  color: var(--s2-ink);
}

.s2-drawer-link.is-active {
  background: var(--s2-selected);
  color: var(--s2-active-text);
}

.s2-mobile-dock {
  position: fixed;
  left: 50%;
  bottom: max(12px, env(safe-area-inset-bottom));
  transform: translateX(-50%);
  z-index: 32;
}

.s2-mobile-dock-slab {
  display: flex;
  align-items: center;
  gap: 4px;
  padding: 5px;
  border-radius: var(--s2-pill);
  background: var(--slab);
  backdrop-filter: blur(20px) saturate(1.4);
  box-shadow: var(--slab-shadow);
}

.s2-mobile-dock-item {
  display: grid;
  place-items: center;
  width: 42px;
  height: 40px;
  border-radius: var(--s2-pill);
  color: var(--s2-body);
  transition: background-color var(--s2-tap), color var(--s2-tap);
}

.s2-mobile-dock-item[aria-current='page'] {
  background: var(--nav-thumb);
  color: var(--s2-active);
  box-shadow: var(--nav-thumb-shadow);
}

.s2-mobile-dock-item svg {
  width: 20px;
  height: 20px;
  fill: currentColor;
}

.s2-mobile-dock-item .n-b {
  opacity: 0.44;
}

.s2-mobile-dock-item[aria-current='page'] .n-b {
  opacity: 1;
}

/* Preserved contract styles (required by AppSidebar.spec.ts) */
.sidebar-logo {
  flex: 0 0 2rem;
  min-width: 2rem;
}

.sidebar-brand {
  min-width: 0;
  flex: 1 1 auto;
  white-space: nowrap;
}

.sidebar-brand-title {
  display: block;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.sidebar-svg-icon {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  color: currentColor;
}

.sidebar-svg-icon :deep(svg) {
  width: 100%;
  height: 100%;
  display: block;
}
</style>
