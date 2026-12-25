<template>
  <header class="s2-topbar sticky top-0 z-30">
    <div class="s2-topbar-inner">
      <!-- Left: Mobile/Directory Menu Button + Brand Mark aligned to rail center -->
      <div class="flex min-w-0 items-center gap-2.5">
        <button
          type="button"
          class="btn-ghost btn-icon"
          :class="showAdminDirectory ? 'xl:hidden' : 'lg:hidden'"
          :aria-label="t('common.toggleMenu')"
          @click="toggleMobileSidebar"
        >
          <Icon name="menu" size="sm" />
        </button>

        <router-link :to="homePath" class="s2-brand-link">
          <span class="s2-brand-mark">
            <img
              v-if="settingsLoaded"
              :src="siteLogo || '/logo.svg'"
              alt="Logo"
              class="h-full w-full object-contain"
            />
          </span>
          <span class="s2-brand-name">{{ siteName }}</span>
        </router-link>

        <div class="hidden sm:block">
          <VersionBadge :version="siteVersion" />
        </div>
      </div>

      <!-- Right: Minimal Commercial Utility Cluster -->
      <div class="flex min-w-0 items-center gap-1.5 sm:gap-2">
        <!-- Model Plaza quick pill -->
        <router-link
          v-if="user && modelPlazaEnabled"
          :to="{ path: '/model-plaza', query: { embedded: '1' } }"
          :title="t('nav.modelPlaza')"
          :aria-label="t('nav.modelPlaza')"
          class="s2-top-pill hidden md:inline-flex"
        >
          <Icon name="grid" size="sm" />
          <span>{{ t('nav.modelPlaza') }}</span>
        </router-link>

        <!-- Docs subtle icon -->
        <a
          v-if="docUrl"
          :href="docUrl"
          target="_blank"
          rel="noopener noreferrer"
          :title="t('nav.docs')"
          :aria-label="t('nav.docs')"
          class="s2-top-icon hidden sm:inline-flex"
        >
          <Icon name="book" size="sm" />
        </a>

        <!-- Subscription Progress -->
        <SubscriptionProgressMini v-if="user && subscriptionFeatureEnabled" />

        <!-- Balance Pill with Floating Breakdown -->
        <div
          v-if="user"
          class="s2-balance-pill group relative hidden sm:inline-flex"
        >
          <span class="s2-balance-dot" aria-hidden="true"></span>
          <span class="font-semibold tabular-nums" style="color: var(--s2-ink);">
            {{ formatHeaderMoney(availableBalance) }}
          </span>
          <span v-if="frozenBalance > 0" class="s2-frozen-chip">
            {{ balanceFrozenLabel }}
          </span>

          <div class="s2-balance-pop pointer-events-none hidden group-hover:block">
            <div class="flex items-center justify-between gap-4">
              <span style="color: var(--s2-sub);">{{ balanceAvailableText }}</span>
              <span class="font-medium tabular-nums" style="color: var(--s2-ink);">{{ formatHeaderMoney(availableBalance) }}</span>
            </div>
            <div class="mt-2 flex items-center justify-between gap-4">
              <span style="color: var(--s2-sub);">{{ balanceFrozenText }}</span>
              <span class="font-medium tabular-nums" style="color: var(--s2-wait);">{{ formatHeaderMoney(frozenBalance) }}</span>
            </div>
            <div class="mt-2.5 pt-2.5" style="border-top: 1px solid var(--s2-hair);">
              <div class="flex items-center justify-between gap-4">
                <span style="color: var(--s2-sub);">{{ balanceTotalText }}</span>
                <span class="font-semibold tabular-nums" style="color: var(--s2-ink);">{{ formatHeaderMoney(totalBalance) }}</span>
              </div>
            </div>
          </div>
        </div>

        <!-- Announcement Bell -->
        <AnnouncementBell v-if="user" />

        <!-- Language Switcher (Compact) -->
        <div class="hidden sm:block">
          <LocaleSwitcher />
        </div>

        <!-- Unified Account & Appearance Popover Trigger -->
        <div v-if="user" ref="dropdownRef" class="relative">
          <button
            type="button"
            class="s2-avatar-btn"
            :aria-label="t('common.userMenu')"
            :aria-expanded="dropdownOpen"
            aria-haspopup="menu"
            @click="toggleDropdown"
          >
            <img
              v-if="avatarUrl"
              :src="avatarUrl"
              :alt="displayName"
              class="h-full w-full object-cover"
            />
            <span v-else>{{ userInitials }}</span>
          </button>

          <transition name="s2-pop">
            <div v-if="dropdownOpen" class="s2-account-pop">
              <!-- Identity -->
              <div class="flex items-center gap-3 px-2.5 pb-3 pt-1.5">
                <span class="s2-account-face">
                  <img
                    v-if="avatarUrl"
                    :src="avatarUrl"
                    :alt="displayName"
                    class="h-full w-full object-cover"
                  />
                  <span v-else>{{ userInitials }}</span>
                </span>
                <div class="min-w-0 flex-1">
                  <div class="truncate text-sm font-semibold" style="color: var(--s2-ink);">
                    {{ displayName }}
                  </div>
                  <div class="truncate text-xs" style="color: var(--s2-sub);">
                    {{ user.email || t('admin.users.roles.' + user.role) }}
                  </div>
                </div>
              </div>

              <!-- Mobile Balance -->
              <div
                class="mx-1 mb-2 rounded-xl px-3 py-2 sm:hidden"
                style="background: var(--s2-fill);"
              >
                <div class="text-xs" style="color: var(--s2-sub);">{{ t('common.balance') }}</div>
                <div class="mt-0.5 text-sm font-semibold tabular-nums" style="color: var(--s2-ink);">
                  {{ formatHeaderMoney(availableBalance) }}
                </div>
                <div v-if="frozenBalance > 0" class="mt-0.5 text-xs" style="color: var(--s2-wait);">
                  {{ balanceFrozenText }} {{ formatHeaderMoney(frozenBalance) }}
                </div>
              </div>

              <!-- Menu Actions -->
              <div role="menu" class="space-y-0.5">
                <router-link to="/profile" class="dropdown-item" @click="closeDropdown">
                  <Icon name="user" size="sm" />
                  <span>{{ t('nav.profile') }}</span>
                </router-link>

                <router-link to="/keys" class="dropdown-item" @click="closeDropdown">
                  <Icon name="key" size="sm" />
                  <span>{{ t('nav.apiKeys') }}</span>
                </router-link>

                <a
                  v-if="authStore.isAdmin"
                  href="https://github.com/Wei-Shaw/sub2api"
                  target="_blank"
                  rel="noopener noreferrer"
                  class="dropdown-item"
                  @click="closeDropdown"
                >
                  <svg class="h-4 w-4" fill="currentColor" viewBox="0 0 24 24">
                    <path
                      fill-rule="evenodd"
                      clip-rule="evenodd"
                      d="M12 2C6.477 2 2 6.477 2 12c0 4.42 2.865 8.17 6.839 9.49.5.092.682-.217.682-.482 0-.237-.008-.866-.013-1.7-2.782.604-3.369-1.34-3.369-1.34-.454-1.156-1.11-1.464-1.11-1.464-.908-.62.069-.608.069-.608 1.003.07 1.531 1.03 1.531 1.03.892 1.529 2.341 1.087 2.91.831.092-.646.35-1.086.636-1.336-2.22-.253-4.555-1.11-4.555-4.943 0-1.091.39-1.984 1.029-2.683-.103-.253-.446-1.27.098-2.647 0 0 .84-.269 2.75 1.025A9.578 9.578 0 0112 6.836c.85.004 1.705.114 2.504.336 1.909-1.294 2.747-1.025 2.747-1.025.546 1.377.203 2.394.1 2.647.64.699 1.028 1.592 1.028 2.683 0 3.842-2.339 4.687-4.566 4.935.359.309.678.919.678 1.852 0 1.336-.012 2.415-.012 2.743 0 .267.18.578.688.48C19.138 20.167 22 16.418 22 12c0-5.523-4.477-10-10-10z"
                    />
                  </svg>
                  <span>{{ t('nav.github') }}</span>
                </a>

                <button
                  v-if="showOnboardingButton"
                  type="button"
                  class="dropdown-item"
                  @click="handleReplayGuide"
                >
                  <Icon name="questionCircle" size="sm" />
                  <span>{{ $t('onboarding.restartTour') }}</span>
                </button>
              </div>

              <!-- Contact Support -->
              <div
                v-if="contactInfo"
                class="mt-2 px-2.5 pt-2 text-xs"
                style="border-top: 1px solid var(--s2-hair); color: var(--s2-sub);"
              >
                <span>{{ t('common.contactSupport') }}:</span>
                <span class="ml-1 font-medium" style="color: var(--s2-ink);">{{ contactInfo }}</span>
              </div>

              <!-- Appearance Switcher Row (ArtBuddy-style inside account menu) -->
              <div
                class="mt-2 flex items-center justify-between px-2.5 pt-2.5"
                style="border-top: 1px solid var(--s2-hair);"
              >
                <span class="text-xs font-medium" style="color: var(--s2-sub);">
                  {{ t('nav.theme') }}
                </span>
                <ThemeAppearanceSwitcher compact />
              </div>

              <!-- Mobile Locale Switcher -->
              <div class="mt-2 flex items-center justify-between px-2.5 sm:hidden">
                <span class="text-xs font-medium" style="color: var(--s2-sub);">Language</span>
                <LocaleSwitcher />
              </div>

              <!-- Logout -->
              <div class="mt-2 pt-1.5" style="border-top: 1px solid var(--s2-hair);">
                <button
                  type="button"
                  class="dropdown-item s2-logout-item"
                  @click="handleLogout"
                >
                  <svg class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.7">
                    <path stroke-linecap="round" stroke-linejoin="round" d="m16 17 5-5-5-5M21 12H9M9 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h4" />
                  </svg>
                  <span>{{ t('nav.logout') }}</span>
                </button>
              </div>
            </div>
          </transition>
        </div>
      </div>
    </div>
  </header>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onBeforeUnmount } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useAppStore, useAuthStore, useOnboardingStore } from '@/stores'
import LocaleSwitcher from '@/components/common/LocaleSwitcher.vue'
import SubscriptionProgressMini from '@/components/common/SubscriptionProgressMini.vue'
import AnnouncementBell from '@/components/common/AnnouncementBell.vue'
import ThemeAppearanceSwitcher from '@/components/common/ThemeAppearanceSwitcher.vue'
import VersionBadge from '@/components/common/VersionBadge.vue'
import Icon from '@/components/icons/Icon.vue'
import { sanitizeUrl } from '@/utils/url'
import { FeatureFlags, isFeatureFlagEnabled } from '@/utils/featureFlags'

const router = useRouter()
const route = useRoute()
const { t } = useI18n()
const appStore = useAppStore()
const authStore = useAuthStore()
const onboardingStore = useOnboardingStore()

const user = computed(() => authStore.user)
const dropdownOpen = ref(false)
const dropdownRef = ref<HTMLElement | null>(null)
const contactInfo = computed(() => appStore.contactInfo)
const docUrl = computed(() => sanitizeUrl(appStore.docUrl))
const modelPlazaEnabled = computed(() => isFeatureFlagEnabled(FeatureFlags.modelPlaza))
const avatarUrl = computed(() => user.value?.avatar_url?.trim() || '')
const availableBalance = computed(() => Number(user.value?.balance || 0))
const frozenBalance = computed(() => Number(user.value?.frozen_balance || 0))
const totalBalance = computed(() => availableBalance.value + frozenBalance.value)
const balanceAvailableText = computed(() =>
  t('common.availableBalance') === 'common.availableBalance' ? '可用余额' : t('common.availableBalance')
)
const balanceFrozenText = computed(() =>
  t('common.frozenBalance') === 'common.frozenBalance' ? '冻结金额' : t('common.frozenBalance')
)
const balanceTotalText = computed(() =>
  t('common.totalBalance') === 'common.totalBalance' ? '总余额' : t('common.totalBalance')
)
const balanceFrozenLabel = computed(() => `${balanceFrozenText.value} ${formatHeaderMoney(frozenBalance.value)}`)

const siteName = computed(() => appStore.siteName)
const siteLogo = computed(() => sanitizeUrl(appStore.siteLogo || '', { allowRelative: true, allowDataUrl: true }))
const siteVersion = computed(() => appStore.siteVersion)
const settingsLoaded = computed(() => appStore.publicSettingsLoaded)
const homePath = computed(() => (authStore.isAdmin ? '/admin/dashboard' : '/dashboard'))
const showAdminDirectory = computed(() => authStore.isAdmin && route.path.startsWith('/admin'))

const showOnboardingButton = computed(() => {
  return !authStore.isSimpleMode && user.value?.role === 'admin'
})

const userInitials = computed(() => {
  if (!user.value) return ''
  if (user.value.username) {
    return user.value.username.substring(0, 2).toUpperCase()
  }
  if (user.value.email) {
    const localPart = user.value.email.split('@')[0]
    return localPart.substring(0, 2).toUpperCase()
  }
  return ''
})

const displayName = computed(() => {
  if (!user.value) return ''
  return user.value.username || user.value.email?.split('@')[0] || ''
})

const subscriptionFeatureEnabled = computed(() => isFeatureFlagEnabled(FeatureFlags.subscription))

function toggleMobileSidebar() {
  appStore.toggleMobileSidebar()
}

function toggleDropdown() {
  dropdownOpen.value = !dropdownOpen.value
}

function closeDropdown() {
  dropdownOpen.value = false
}

async function handleLogout() {
  closeDropdown()
  try {
    await authStore.logout()
  } catch (error) {
    console.error('Logout error:', error)
  }
  await router.push('/login')
}

function handleReplayGuide() {
  closeDropdown()
  onboardingStore.replay()
}

function formatHeaderMoney(value: number) {
  if (!Number.isFinite(value)) return '$0.00'
  return `$${value.toFixed(2)}`
}

function handleClickOutside(event: MouseEvent) {
  if (dropdownRef.value && !dropdownRef.value.contains(event.target as Node)) {
    closeDropdown()
  }
}

function handleKeydown(event: KeyboardEvent) {
  if (event.key === 'Escape' && dropdownOpen.value) {
    closeDropdown()
  }
}

onMounted(() => {
  document.addEventListener('click', handleClickOutside)
  document.addEventListener('keydown', handleKeydown)
})

onBeforeUnmount(() => {
  document.removeEventListener('click', handleClickOutside)
  document.removeEventListener('keydown', handleKeydown)
})
</script>

<style scoped>
.s2-topbar {
  height: var(--nav-top);
  background: linear-gradient(
    180deg,
    color-mix(in srgb, var(--s2-surface) 78%, transparent) 0%,
    color-mix(in srgb, var(--s2-surface) 38%, transparent) 68%,
    transparent 100%
  );
  backdrop-filter: blur(12px) saturate(1.2);
}

.s2-topbar-inner {
  display: flex;
  height: 100%;
  align-items: center;
  justify-content: space-between;
  gap: var(--s2-s3);
  padding-left: var(--s2-s4);
  padding-right: var(--nav-end);
}

@media (min-width: 1024px) {
  .s2-topbar-inner {
    padding-left: calc(var(--nav-center) - var(--nav-logo) / 2);
  }
}

.s2-brand-link {
  display: inline-flex;
  align-items: center;
  gap: var(--s2-s2);
  min-width: 0;
  border-radius: var(--s2-radius);
  text-decoration: none;
}

.s2-brand-mark {
  display: flex;
  align-items: center;
  justify-content: center;
  width: var(--nav-logo);
  height: var(--nav-logo);
  flex-shrink: 0;
  border-radius: var(--s2-radius);
  overflow: hidden;
  transition: rotate var(--s2-pop);
}

.s2-brand-link:hover .s2-brand-mark {
  rotate: -8deg;
}

.s2-brand-name {
  font: var(--s2-heading);
  color: var(--s2-ink);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.s2-top-pill {
  align-items: center;
  gap: var(--s2-six);
  height: var(--s2-compact);
  padding-inline: var(--s2-s3);
  border-radius: var(--s2-pill);
  font: var(--s2-label);
  color: var(--s2-sub);
  transition: background-color var(--s2-tap), color var(--s2-tap);
}

.s2-top-pill:hover {
  background: var(--nav-veil);
  color: var(--s2-ink);
}

.s2-top-icon {
  align-items: center;
  justify-content: center;
  width: var(--s2-compact);
  height: var(--s2-compact);
  border-radius: var(--s2-pill);
  color: var(--s2-sub);
  transition: background-color var(--s2-tap), color var(--s2-tap);
}

.s2-top-icon:hover {
  background: var(--nav-veil);
  color: var(--s2-ink);
}

.s2-balance-pill {
  align-items: center;
  gap: var(--s2-six);
  height: var(--s2-compact);
  padding-inline: var(--s2-s3);
  border-radius: var(--s2-pill);
  background: var(--nav-veil);
  font: var(--s2-label);
  transition: background-color var(--s2-tap);
}

.s2-balance-pill:hover {
  background: var(--s2-fill-on);
}

.s2-balance-dot {
  width: 6px;
  height: 6px;
  border-radius: var(--s2-pill);
  background: var(--s2-positive);
}

.s2-frozen-chip {
  padding: 1px 6px;
  border-radius: var(--s2-pill);
  background: var(--s2-wait-surface);
  color: var(--s2-wait);
  font: var(--s2-caption);
  font-weight: 500;
}

.s2-balance-pop {
  position: absolute;
  right: 0;
  top: calc(100% + 8px);
  width: 224px;
  padding: var(--s2-s3);
  border-radius: var(--s2-radius-tool);
  background: var(--s2-raised);
  box-shadow: var(--s2-overlay);
  font: var(--s2-caption);
}

.s2-avatar-btn {
  display: grid;
  place-items: center;
  width: var(--s2-compact);
  height: var(--s2-compact);
  border-radius: var(--s2-pill);
  overflow: hidden;
  background: var(--s2-selected);
  color: var(--s2-active-text);
  font: var(--s2-label);
  font-weight: 600;
  cursor: pointer;
  transition: background-color var(--s2-tap), scale var(--s2-pop);
}

.s2-avatar-btn:hover {
  background: color-mix(in srgb, var(--s2-active) 16%, var(--s2-selected));
}

.s2-avatar-btn:active {
  scale: 0.92;
  transition: scale var(--s2-tap);
}

.s2-account-pop {
  position: absolute;
  right: 0;
  top: calc(100% + 8px);
  width: 248px;
  padding: var(--s2-s2);
  border-radius: var(--s2-radius-tool);
  background: var(--s2-raised);
  box-shadow: var(--s2-overlay);
  transform-origin: top right;
  z-index: 60;
}

.s2-account-face {
  display: grid;
  place-items: center;
  flex-shrink: 0;
  width: var(--s2-button);
  height: var(--s2-button);
  border-radius: var(--s2-pill);
  overflow: hidden;
  background: var(--s2-selected);
  color: var(--s2-active-text);
  font: var(--s2-label);
  font-weight: 600;
}

.s2-logout-item {
  color: var(--s2-error) !important;
}

.s2-logout-item:hover {
  background: var(--s2-error-surface) !important;
  color: var(--s2-error) !important;
}

.s2-pop-enter-active {
  transition: transform var(--s2-pop), opacity var(--s2-tap);
}

.s2-pop-leave-active {
  transition: transform var(--s2-out), opacity var(--s2-out);
}

.s2-pop-enter-from,
.s2-pop-leave-to {
  opacity: 0;
  transform: scale(0.94);
}
</style>
