<template>
  <div class="relative" ref="dropdownRef">
    <button
      @click="toggleDropdown"
      :disabled="switching"
      class="s2-locale-btn"
      :title="currentLocale?.name"
    >
      <span class="text-sm">{{ currentLocale?.flag }}</span>
      <span class="hidden sm:inline">{{ currentLocale?.code.toUpperCase() }}</span>
      <Icon
        name="chevronDown"
        size="xs"
        class="opacity-60 transition-transform"
        :class="{ 'rotate-180': isOpen }"
      />
    </button>

    <transition name="dropdown">
      <div v-if="isOpen" class="s2-locale-pop">
        <button
          v-for="locale in availableLocales"
          :key="locale.code"
          :disabled="switching"
          @click="selectLocale(locale.code)"
          class="s2-locale-item"
          :class="{ 'is-active': locale.code === currentLocaleCode }"
        >
          <span class="text-sm">{{ locale.flag }}</span>
          <span>{{ locale.name }}</span>
          <Icon
            v-if="locale.code === currentLocaleCode"
            name="check"
            size="sm"
            class="ml-auto"
            style="color: var(--s2-active);"
          />
        </button>
      </div>
    </transition>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onBeforeUnmount } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import { setLocale, availableLocales } from '@/i18n'

const { locale } = useI18n()

const isOpen = ref(false)
const dropdownRef = ref<HTMLElement | null>(null)
const switching = ref(false)

const currentLocaleCode = computed(() => locale.value)
const currentLocale = computed(() => availableLocales.find((l) => l.code === locale.value))

function toggleDropdown() {
  isOpen.value = !isOpen.value
}

async function selectLocale(code: string) {
  if (switching.value || code === currentLocaleCode.value) {
    isOpen.value = false
    return
  }
  switching.value = true
  try {
    await setLocale(code)
    isOpen.value = false
    // 分组名称等内容由后端按请求语言返回，整页刷新让已加载的数据换成新语言
    window.location.reload()
  } finally {
    switching.value = false
  }
}

function handleClickOutside(event: MouseEvent) {
  if (dropdownRef.value && !dropdownRef.value.contains(event.target as Node)) {
    isOpen.value = false
  }
}

onMounted(() => {
  document.addEventListener('click', handleClickOutside)
})

onBeforeUnmount(() => {
  document.removeEventListener('click', handleClickOutside)
})
</script>

<style scoped>
.s2-locale-btn {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  height: var(--s2-compact);
  padding-inline: var(--s2-s2);
  border-radius: var(--s2-pill);
  font: var(--s2-label);
  color: var(--s2-sub);
  transition: background-color var(--s2-tap), color var(--s2-tap);
}

.s2-locale-btn:hover {
  background: var(--nav-veil);
  color: var(--s2-ink);
}

.s2-locale-pop {
  position: absolute;
  right: 0;
  z-index: 60;
  margin-top: 6px;
  width: 140px;
  padding: var(--s2-six);
  border-radius: var(--s2-radius-tool);
  background: var(--s2-raised);
  box-shadow: var(--s2-overlay);
  transform-origin: top right;
}

.s2-locale-item {
  display: flex;
  width: 100%;
  align-items: center;
  gap: var(--s2-s2);
  height: var(--s2-compact);
  padding-inline: var(--s2-s2);
  border-radius: var(--s2-radius);
  font: var(--s2-label);
  color: var(--s2-body);
  transition: background-color var(--s2-tap), color var(--s2-tap);
}

.s2-locale-item:hover {
  background: var(--s2-hover);
  color: var(--s2-ink);
}

.s2-locale-item.is-active {
  background: var(--s2-selected);
  color: var(--s2-active-text);
}

.dropdown-enter-active {
  transition: transform var(--s2-pop), opacity var(--s2-tap);
}

.dropdown-leave-active {
  transition: transform var(--s2-out), opacity var(--s2-out);
}

.dropdown-enter-from,
.dropdown-leave-to {
  opacity: 0;
  transform: scale(0.94);
}
</style>
