<template>
  <div
    class="s2-appearance"
    :class="{ 'is-compact': compact }"
    role="radiogroup"
    :aria-label="t('nav.theme')"
    :style="{ '--at': activeIndex }"
  >
    <span class="s2-appearance-thumb" aria-hidden="true"></span>
    <button
      v-for="(item, index) in options"
      :key="item.mode"
      type="button"
      role="radio"
      class="s2-appearance-btn"
      :aria-checked="mode === item.mode"
      :aria-label="item.title"
      :title="item.title"
      :tabindex="mode === item.mode ? 0 : -1"
      @click="selectMode(item.mode, $event)"
      @keydown="onKeydown($event, index)"
    >
      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" aria-hidden="true">
        <template v-if="item.mode === 'light'">
          <circle cx="12" cy="12" r="4" />
          <path d="M12 2v2M12 20v2M4.93 4.93l1.41 1.41M17.66 17.66l1.41 1.41M2 12h2M20 12h2M6.34 17.66l-1.41 1.41M19.07 4.93l-1.41 1.41" />
        </template>
        <template v-else-if="item.mode === 'dark'">
          <path d="M20.985 12.486a9 9 0 1 1-9.473-9.472c.405-.022.617.46.402.803a6 6 0 0 0 8.268 8.268c.344-.215.825-.004.803.401" />
        </template>
        <template v-else>
          <rect width="20" height="14" x="2" y="3" rx="2" />
          <path d="M8 21h8M12 17v4" />
        </template>
      </svg>
      <span v-if="!compact" class="s2-appearance-label">{{ item.shortLabel }}</span>
    </button>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useTheme, type ThemeMode } from '@/composables/useTheme'

withDefaults(
  defineProps<{
    compact?: boolean
  }>(),
  {
    compact: false
  }
)

const { t } = useI18n()
const { mode, setMode } = useTheme()

const options = computed(() => [
  { mode: 'light' as ThemeMode, title: t('nav.lightMode'), shortLabel: t('nav.lightShort') },
  { mode: 'dark' as ThemeMode, title: t('nav.darkMode'), shortLabel: t('nav.darkShort') },
  { mode: 'system' as ThemeMode, title: t('nav.systemMode'), shortLabel: t('nav.systemShort') }
])

const activeIndex = computed(() => {
  const idx = options.value.findIndex((o) => o.mode === mode.value)
  return idx >= 0 ? idx : 2
})

function selectMode(next: ThemeMode, event: Event) {
  setMode(next, event)
}

function onKeydown(event: KeyboardEvent, index: number) {
  const keyMap: Record<string, number> = {
    ArrowLeft: index - 1,
    ArrowUp: index - 1,
    ArrowRight: index + 1,
    ArrowDown: index + 1,
    Home: 0,
    End: 2
  }
  const target = keyMap[event.key]
  if (target === undefined) return
  event.preventDefault()
  event.stopPropagation()
  const nextIndex = (target + 3) % 3
  const nextOption = options.value[nextIndex]
  const container = (event.currentTarget as HTMLElement | null)?.parentElement
  const buttons = container?.querySelectorAll<HTMLButtonElement>('button[role="radio"]')
  const nextBtn = buttons?.[nextIndex]
  nextBtn?.focus()
  if (nextBtn) {
    const rect = nextBtn.getBoundingClientRect()
    setMode(nextOption.mode, { x: rect.left + rect.width / 2, y: rect.top + rect.height / 2 })
  } else {
    setMode(nextOption.mode)
  }
}
</script>

<style scoped>
.s2-appearance {
  position: relative;
  display: inline-grid;
  grid-template-columns: repeat(3, 1fr);
  padding: var(--s2-half);
  border-radius: var(--s2-pill);
  background: color-mix(in srgb, var(--s2-ink) 6%, transparent);
}

.s2-appearance-thumb {
  position: absolute;
  inset: var(--s2-half) auto var(--s2-half) var(--s2-half);
  width: calc((100% - 2 * var(--s2-half)) / 3);
  border-radius: var(--s2-pill);
  background: var(--s2-panel);
  box-shadow: var(--s2-float);
  transform: translateX(calc(100% * var(--at, 0)));
  transition: transform var(--s2-glide);
  pointer-events: none;
}

:global(.dark) .s2-appearance-thumb,
:global([data-theme='dark']) .s2-appearance-thumb {
  background: color-mix(in srgb, var(--s2-ink) 16%, var(--s2-panel));
  box-shadow: none;
}

.s2-appearance-btn {
  position: relative;
  z-index: 1;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: var(--s2-six);
  height: var(--s2-mini);
  padding: 0 var(--s2-s3);
  border: 0;
  border-radius: var(--s2-pill);
  background: transparent;
  color: var(--s2-sub);
  font: var(--s2-caption);
  font-weight: 500;
  white-space: nowrap;
  cursor: pointer;
  transition: color var(--s2-tap);
}

.s2-appearance.is-compact .s2-appearance-btn {
  width: var(--s2-compact);
  padding: 0;
}

.s2-appearance-btn:hover,
.s2-appearance-btn[aria-checked='true'] {
  color: var(--s2-ink);
}

.s2-appearance-btn svg {
  width: var(--s2-icon-sm);
  height: var(--s2-icon-sm);
  stroke-width: var(--s2-icon-stroke);
  stroke-linecap: round;
  stroke-linejoin: round;
}
</style>
