<template>
  <Teleport to="body">
    <!-- Lightweight centered bottom pills for simple success/info confirmations -->
    <div
      class="pointer-events-none fixed bottom-7 left-1/2 z-[9999] flex -translate-x-1/2 flex-col items-center gap-2"
      aria-live="polite"
      aria-atomic="true"
    >
      <TransitionGroup name="s2-pill-toast">
        <div
          v-for="toast in pillToasts"
          :key="toast.id"
          class="s2-pill-note pointer-events-auto"
        >
          <span class="s2-pill-dot" :class="`is-${toast.type}`" aria-hidden="true"></span>
          <span>{{ toast.message }}</span>
          <button
            type="button"
            class="ml-1 opacity-60 transition-opacity hover:opacity-100"
            aria-label="Close notification"
            @click="removeToast(toast.id)"
          >
            <Icon name="x" size="xs" />
          </button>
        </div>
      </TransitionGroup>
    </div>

    <!-- Floating borderless cards for errors, warnings, or titled notifications -->
    <div
      class="pointer-events-none fixed right-4 top-4 z-[9999] space-y-2.5"
      aria-live="assertive"
      aria-atomic="true"
    >
      <TransitionGroup name="s2-card-toast">
        <div
          v-for="toast in cardToasts"
          :key="toast.id"
          class="s2-toast-card pointer-events-auto min-w-[300px] max-w-md"
        >
          <div class="flex items-start gap-3 p-3.5">
            <span class="s2-toast-badge" :class="`is-${toast.type}`" aria-hidden="true">
              <Icon :name="getToastIconName(toast.type)" size="sm" />
            </span>

            <div class="min-w-0 flex-1">
              <p v-if="toast.title" class="text-sm font-semibold" style="color: var(--s2-ink);">
                {{ toast.title }}
              </p>
              <p
                class="text-sm leading-relaxed"
                :class="toast.title ? 'mt-0.5' : ''"
                :style="{ color: toast.title ? 'var(--s2-body)' : 'var(--s2-ink)' }"
              >
                {{ toast.message }}
              </p>
            </div>

            <button
              type="button"
              class="btn-ghost btn-icon -mr-1 -mt-1 flex-shrink-0"
              aria-label="Close notification"
              @click="removeToast(toast.id)"
            >
              <Icon name="x" size="xs" />
            </button>
          </div>
        </div>
      </TransitionGroup>
    </div>
  </Teleport>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import Icon from '@/components/icons/Icon.vue'
import { useAppStore } from '@/stores/app'

const appStore = useAppStore()

const toasts = computed(() => appStore.toasts)

const pillToasts = computed(() =>
  toasts.value.filter((t) => !t.title && (t.type === 'success' || t.type === 'info'))
)

const cardToasts = computed(() =>
  toasts.value.filter((t) => Boolean(t.title) || t.type === 'error' || t.type === 'warning')
)

const getToastIconName = (
  type: string
): 'checkCircle' | 'xCircle' | 'exclamationTriangle' | 'infoCircle' => {
  switch (type) {
    case 'success':
      return 'checkCircle'
    case 'error':
      return 'xCircle'
    case 'warning':
      return 'exclamationTriangle'
    case 'info':
    default:
      return 'infoCircle'
  }
}

const removeToast = (id: string) => {
  appStore.hideToast(id)
}
</script>

<style scoped>
.s2-pill-note {
  display: inline-flex;
  align-items: center;
  gap: var(--s2-s2);
  max-width: min(92vw, 460px);
  padding: var(--s2-s2) var(--s2-s4);
  border-radius: var(--s2-pill);
  background: var(--s2-ink);
  color: var(--s2-panel);
  font: var(--s2-label);
  box-shadow: var(--s2-overlay);
}

:global(.dark) .s2-pill-note,
:global([data-theme='dark']) .s2-pill-note {
  color: var(--s2-surface);
}

.s2-pill-dot {
  width: 7px;
  height: 7px;
  flex-shrink: 0;
  border-radius: var(--s2-pill);
}

.s2-pill-dot.is-success {
  background: var(--s2-positive);
}

.s2-pill-dot.is-info {
  background: var(--s2-active);
}

.s2-toast-card {
  border-radius: var(--s2-radius-tool);
  background: var(--s2-raised);
  box-shadow: var(--s2-overlay);
}

.s2-toast-badge {
  display: grid;
  place-items: center;
  flex-shrink: 0;
  width: 28px;
  height: 28px;
  border-radius: var(--s2-pill);
}

.s2-toast-badge.is-success {
  background: var(--s2-positive-surface);
  color: var(--s2-positive);
}

.s2-toast-badge.is-warning {
  background: var(--s2-wait-surface);
  color: var(--s2-wait);
}

.s2-toast-badge.is-error {
  background: var(--s2-error-surface);
  color: var(--s2-error);
}

.s2-toast-badge.is-info {
  background: var(--s2-selected);
  color: var(--s2-active-text);
}

.s2-pill-toast-enter-active {
  transition: transform var(--s2-pop), opacity var(--s2-tap);
}

.s2-pill-toast-leave-active {
  transition: transform var(--s2-out), opacity var(--s2-out);
}

.s2-pill-toast-enter-from,
.s2-pill-toast-leave-to {
  opacity: 0;
  transform: translateY(12px) scale(0.95);
}

.s2-card-toast-enter-active {
  transition: transform var(--s2-pop), opacity var(--s2-tap);
}

.s2-card-toast-leave-active {
  transition: transform var(--s2-out), opacity var(--s2-out);
}

.s2-card-toast-enter-from,
.s2-card-toast-leave-to {
  opacity: 0;
  transform: translateX(20px) scale(0.96);
}
</style>
