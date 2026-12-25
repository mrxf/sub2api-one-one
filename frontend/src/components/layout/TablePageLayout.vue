<template>
  <div class="table-page-layout" :class="{ 'mobile-mode': isMobile }">
    <!-- 固定区域：操作按钮 -->
    <div v-if="$slots.actions" class="layout-section-fixed">
      <slot name="actions" />
    </div>

    <!-- 固定区域：搜索和过滤器 -->
    <div v-if="$slots.filters" class="layout-section-fixed">
      <slot name="filters" />
    </div>

    <!-- 滚动区域：表格（表头落在工作面，表体落在圆角白纸上） -->
    <div class="layout-section-scrollable">
      <div class="table-scroll-container">
        <slot name="table" />
      </div>
    </div>

    <!-- 固定区域：分页器 -->
    <div v-if="$slots.pagination" class="layout-section-fixed">
      <slot name="pagination" />
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onUnmounted } from 'vue'

const isMobile = ref(false)

const checkMobile = () => {
  isMobile.value = window.innerWidth < 1024
}

onMounted(() => {
  checkMobile()
  window.addEventListener('resize', checkMobile)
})

onUnmounted(() => {
  window.removeEventListener('resize', checkMobile)
})
</script>

<style scoped>
/* 桌面端：Flexbox 布局 */
.table-page-layout {
  @apply flex flex-col gap-4;
  min-height: calc(100vh - 180px);
}

.layout-section-fixed {
  @apply flex-shrink-0;
}

.layout-section-scrollable {
  @apply flex min-h-0 flex-1 flex-col;
}

/* 表格滚动容器 - 无外框，表头融于工作面，表体自成圆角白纸 */
.table-scroll-container {
  @apply flex h-full flex-col overflow-hidden;
  background: transparent;
  border: 0;
  box-shadow: none;
}

.table-scroll-container :deep(.table-wrapper) {
  @apply flex-1 overflow-x-auto overflow-y-auto;
  scrollbar-gutter: stable;
}

.table-scroll-container :deep(table) {
  @apply w-full;
  min-width: max-content;
  display: table;
  border-collapse: separate;
  border-spacing: 0;
}

.table-scroll-container :deep(thead) {
  background: var(--s2-surface);
}

.table-scroll-container :deep(th) {
  height: var(--s2-touch);
  padding: 0 var(--s2-s3);
  text-align: left;
  font: var(--s2-caption);
  color: var(--s2-sub);
  background: var(--s2-surface);
  border-bottom: 0;
  text-transform: none;
  letter-spacing: 0;
}

.table-scroll-container :deep(td) {
  padding: var(--s2-s3);
  font: var(--s2-text);
  color: var(--s2-body);
  background: var(--s2-panel);
  border-bottom: 0;
  transition: background-color var(--s2-tap);
}

.table-scroll-container :deep(th:first-child),
.table-scroll-container :deep(td:first-child) {
  padding-left: var(--s2-s4);
}

.table-scroll-container :deep(th:last-child),
.table-scroll-container :deep(td:last-child) {
  padding-right: var(--s2-s4);
}

.table-scroll-container :deep(tbody tr + tr td) {
  box-shadow: inset 0 1px 0 var(--s2-hair);
}

.table-scroll-container :deep(tbody tr:first-child td:first-child) {
  border-top-left-radius: var(--s2-radius-tool);
}

.table-scroll-container :deep(tbody tr:first-child td:last-child) {
  border-top-right-radius: var(--s2-radius-tool);
}

.table-scroll-container :deep(tbody tr:last-child td:first-child) {
  border-bottom-left-radius: var(--s2-radius-tool);
}

.table-scroll-container :deep(tbody tr:last-child td:last-child) {
  border-bottom-right-radius: var(--s2-radius-tool);
}

.table-scroll-container :deep(tbody tr:hover td) {
  background: color-mix(in srgb, var(--s2-hover) 58%, var(--s2-panel));
}

/* 移动端：恢复自然流式滚动 */
.table-page-layout.mobile-mode {
  min-height: auto;
}

.table-page-layout.mobile-mode .table-scroll-container {
  @apply h-auto border-none bg-transparent shadow-none;
}

.table-page-layout.mobile-mode .layout-section-scrollable {
  @apply min-h-fit flex-none;
}

.table-page-layout.mobile-mode .table-scroll-container :deep(table) {
  @apply flex-none;
  display: table;
  min-width: 100%;
}
</style>
