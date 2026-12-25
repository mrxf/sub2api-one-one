<template>
  <div class="s2-search-pill relative w-full">
    <div class="s2-search-icon pointer-events-none absolute inset-y-0 left-0 flex items-center pl-3.5">
      <Icon name="search" size="sm" />
    </div>
    <input
      v-model="searchValue"
      type="text"
      class="s2-search-input"
      :placeholder="placeholder"
    />
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useDebounceFn } from '@vueuse/core'
import Icon from '@/components/icons/Icon.vue'

const props = withDefaults(defineProps<{
  modelValue: string
  placeholder?: string
  debounceMs?: number
}>(), {
  placeholder: 'Search...',
  debounceMs: 300
})

const emit = defineEmits<{
  (e: 'update:modelValue', value: string): void
  (e: 'search', value: string): void
}>()

const debouncedEmitSearch = useDebounceFn((value: string) => {
  emit('search', value)
}, props.debounceMs)

const searchValue = computed({
  get: () => props.modelValue,
  set: (value: string) => {
    emit('update:modelValue', value)
    debouncedEmitSearch(value)
  }
})
</script>

<style scoped>
.s2-search-icon {
  color: var(--s2-sub);
  transition: color var(--s2-tap);
}

.s2-search-pill:focus-within .s2-search-icon {
  color: var(--s2-active-text);
}

.s2-search-input {
  width: 100%;
  height: var(--s2-button);
  padding: 0 var(--s2-s4) 0 36px;
  border-radius: var(--s2-pill);
  border: 1px solid transparent;
  background: var(--s2-fill);
  color: var(--s2-ink);
  font: var(--s2-label);
  outline: none;
  transition:
    background-color var(--s2-tap),
    border-color var(--s2-tap),
    color var(--s2-tap);
}

.s2-search-input::placeholder {
  color: var(--s2-sub);
  opacity: 1;
}

.s2-search-input:hover:not(:focus) {
  background: var(--s2-fill-on);
}

.s2-search-input:focus {
  background: var(--s2-selected);
  border-color: color-mix(in srgb, var(--s2-active) 28%, transparent);
}
</style>
