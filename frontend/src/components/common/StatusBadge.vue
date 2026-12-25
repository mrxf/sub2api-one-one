<template>
  <span :class="['s2-status', variantClass]">
    <span v-if="isNormal" class="s2-status-dot" aria-hidden="true"></span>
    <span>{{ label }}</span>
  </span>
</template>

<script setup lang="ts">
import { computed } from 'vue'

const props = defineProps<{
  status: string
  label: string
}>()

const isNormal = computed(() => props.status === 'active' || props.status === 'success')

const variantClass = computed(() => {
  switch (props.status) {
    case 'active':
    case 'success':
      return 'is-positive'
    case 'disabled':
    case 'inactive':
    case 'warning':
      return 'is-wait'
    case 'error':
    case 'danger':
      return 'is-error'
    default:
      return 'is-neutral'
  }
})
</script>

<style scoped>
/* 正常态克制显示文字+柔和微点；需要关注的异常/警告才赋予语义底色胶囊 */
.s2-status {
  display: inline-flex;
  align-items: center;
  gap: var(--s2-six);
  font: var(--s2-caption);
  font-weight: 500;
  white-space: nowrap;
}

.s2-status.is-positive {
  color: var(--s2-body);
}

.s2-status-dot {
  width: 6px;
  height: 6px;
  border-radius: var(--s2-pill);
  background: var(--s2-positive);
}

.s2-status.is-wait {
  height: 22px;
  padding-inline: var(--s2-s2);
  border-radius: var(--s2-pill);
  background: var(--s2-wait-surface);
  color: var(--s2-wait);
}

.s2-status.is-error {
  height: 22px;
  padding-inline: var(--s2-s2);
  border-radius: var(--s2-pill);
  background: var(--s2-error-surface);
  color: var(--s2-error);
}

.s2-status.is-neutral {
  height: 22px;
  padding-inline: var(--s2-s2);
  border-radius: var(--s2-pill);
  background: var(--s2-hover);
  color: var(--s2-sub);
}
</style>
