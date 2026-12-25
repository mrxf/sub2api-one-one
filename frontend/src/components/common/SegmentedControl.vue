<template>
  <div
    class="s2-seg"
    :class="{ 'is-compact': size === 'sm', 'is-full': block }"
    :data-back="movingBack ? '' : undefined"
    :style="{ '--n': options.length, '--i': activeIndex }"
    role="tablist"
  >
    <button
      v-for="(option, index) in options"
      :key="String(option.value)"
      type="button"
      role="tab"
      :aria-selected="option.value === modelValue"
      :aria-pressed="option.value === modelValue"
      :data-testid="option.testId"
      :disabled="option.disabled"
      class="s2-seg-btn"
      @click="select(option.value, index)"
    >
      <slot name="option" :option="option" :active="option.value === modelValue">
        <span>{{ option.label }}</span>
        <span v-if="option.badge !== undefined" class="s2-seg-badge">{{ option.badge }}</span>
      </slot>
    </button>
  </div>
</template>

<script setup lang="ts" generic="T extends string | number">
import { computed, ref, watch } from 'vue'

export interface SegmentedOption<V = string | number> {
  value: V
  label: string
  badge?: string | number
  disabled?: boolean
  testId?: string
}

const props = withDefaults(
  defineProps<{
    modelValue: T
    options: SegmentedOption<T>[]
    size?: 'sm' | 'md'
    block?: boolean
  }>(),
  {
    size: 'md',
    block: false
  }
)

const emit = defineEmits<{
  (e: 'update:modelValue', value: T): void
  (e: 'change', value: T): void
}>()

const activeIndex = computed(() => {
  const idx = props.options.findIndex((o) => o.value === props.modelValue)
  return idx >= 0 ? idx : 0
})

const movingBack = ref(false)
watch(activeIndex, (next, prev) => {
  movingBack.value = next < prev
})

function select(value: T, index: number) {
  if (value === props.modelValue) return
  movingBack.value = index < activeIndex.value
  emit('update:modelValue', value)
  emit('change', value)
}
</script>

<style scoped>
.s2-seg {
  position: relative;
  isolation: isolate;
  display: inline-grid;
  grid-auto-flow: column;
  grid-auto-columns: 1fr;
  padding: var(--s2-half);
  border-radius: var(--s2-pill);
  background: color-mix(in srgb, var(--s2-ink) 6%, transparent);
}

.s2-seg.is-full {
  display: grid;
  width: 100%;
}

.s2-seg::before {
  content: '';
  position: absolute;
  z-index: -1;
  inset-block: var(--s2-half);
  --step: calc((100% - 2 * var(--s2-half)) / var(--n, 2));
  left: calc(var(--s2-half) + var(--step) * var(--i, 0));
  right: calc(var(--s2-half) + var(--step) * (var(--n, 2) - 1 - var(--i, 0)));
  border-radius: var(--s2-pill);
  background: var(--s2-panel);
  box-shadow: var(--s2-float);
  transition: left var(--s2-glide) calc(2 * var(--s2-beat)), right var(--s2-glide);
}

.s2-seg[data-back]::before {
  transition: left var(--s2-glide), right var(--s2-glide) calc(2 * var(--s2-beat));
}

:global(.dark) .s2-seg::before,
:global([data-theme='dark']) .s2-seg::before {
  background: color-mix(in srgb, var(--s2-ink) 16%, var(--s2-panel));
  box-shadow: none;
}

.s2-seg-btn {
  position: relative;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: var(--s2-six);
  height: var(--s2-compact);
  padding-inline: var(--s2-s4);
  border-radius: var(--s2-pill);
  font: var(--s2-label);
  color: var(--s2-sub);
  white-space: nowrap;
  cursor: pointer;
  transition: color var(--s2-tap);
}

.s2-seg.is-compact .s2-seg-btn {
  height: var(--s2-mini);
  padding-inline: var(--s2-s3);
  font-size: 12.5px;
}

.s2-seg-btn:hover,
.s2-seg-btn[aria-selected='true'] {
  color: var(--s2-ink);
}

.s2-seg-btn:disabled {
  opacity: 0.45;
  cursor: not-allowed;
}

.s2-seg-badge {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-width: 18px;
  height: 18px;
  padding-inline: 5px;
  border-radius: var(--s2-pill);
  background: color-mix(in srgb, var(--s2-ink) 7%, transparent);
  font-size: 11px;
  font-weight: 600;
  font-variant-numeric: tabular-nums;
  color: var(--s2-sub);
}

.s2-seg-btn[aria-selected='true'] .s2-seg-badge {
  background: var(--s2-selected);
  color: var(--s2-active-text);
}

@media (prefers-reduced-motion: reduce) {
  .s2-seg::before {
    transition: none !important;
  }
}
</style>
