<template>
  <button
    type="button"
    @click="toggle"
    class="s2-toggle"
    :class="{ 'is-on': modelValue }"
    role="switch"
    :aria-checked="modelValue"
  >
    <span class="s2-toggle-knob" />
  </button>
</template>

<script setup lang="ts">
const props = defineProps<{
  modelValue: boolean
}>()

const emit = defineEmits<{
  (e: 'update:modelValue', value: boolean): void
}>()

function toggle() {
  emit('update:modelValue', !props.modelValue)
}
</script>

<style scoped>
.s2-toggle {
  position: relative;
  display: inline-flex;
  align-items: center;
  width: 38px;
  height: 22px;
  flex-shrink: 0;
  cursor: pointer;
  border-radius: var(--s2-pill);
  background: var(--s2-edge);
  transition: background-color var(--s2-tap);
}

.s2-toggle.is-on {
  background: var(--s2-active);
}

.s2-toggle-knob {
  position: absolute;
  top: 2px;
  left: 2px;
  width: 18px;
  height: 18px;
  border-radius: var(--s2-pill);
  background: #ffffff;
  box-shadow: var(--s2-float);
  pointer-events: none;
  transition: translate var(--s2-pop), width var(--s2-tap);
}

.s2-toggle:active .s2-toggle-knob {
  width: 22px;
}

.s2-toggle.is-on .s2-toggle-knob {
  translate: 16px 0;
}

.s2-toggle.is-on:active .s2-toggle-knob {
  translate: 12px 0;
}
</style>
