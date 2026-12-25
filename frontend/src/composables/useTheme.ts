/**
 * Unified Theme Engine · Light / Dark / System
 * - Persists preference in localStorage('theme') for backward compatibility
 * - Syncs both `html.dark` (Tailwind) and `html[data-theme="dark"|"light"]` (Design Tokens)
 * - Performs View Transitions circular "lights on / lights off" sweep from click coordinates
 */

import { computed, ref } from 'vue'

export type ThemeMode = 'light' | 'dark' | 'system'
export type ResolvedTheme = 'light' | 'dark'

export interface ThemeTransitionOrigin {
  x: number
  y: number
}

const STORAGE_KEY = 'theme'
const VALID_MODES: readonly ThemeMode[] = ['light', 'dark', 'system']

const themeMode = ref<ThemeMode>('system')
const systemPrefersDark = ref<boolean>(false)
let initialized = false

function isValidMode(value: unknown): value is ThemeMode {
  return typeof value === 'string' && VALID_MODES.includes(value as ThemeMode)
}

function readStoredMode(): ThemeMode | null {
  if (typeof window === 'undefined') return null
  try {
    const raw = window.localStorage.getItem(STORAGE_KEY)
    return isValidMode(raw) ? raw : null
  } catch {
    return null
  }
}

function writeStoredMode(mode: ThemeMode): void {
  if (typeof window === 'undefined') return
  try {
    window.localStorage.setItem(STORAGE_KEY, mode)
  } catch {
    // Ignore storage quota or private browsing errors
  }
}

function querySystemDark(): boolean {
  if (typeof window === 'undefined' || typeof window.matchMedia !== 'function') return false
  return window.matchMedia('(prefers-color-scheme: dark)').matches
}

function prefersReducedMotion(): boolean {
  if (typeof window === 'undefined' || typeof window.matchMedia !== 'function') return false
  return window.matchMedia('(prefers-reduced-motion: reduce)').matches
}

function resolveTheme(mode: ThemeMode): ResolvedTheme {
  if (mode === 'system') {
    return systemPrefersDark.value ? 'dark' : 'light'
  }
  return mode
}

function applyResolvedTheme(resolved: ResolvedTheme): void {
  if (typeof document === 'undefined') return
  const root = document.documentElement
  const prev = root.dataset.theme
  root.dataset.theme = resolved
  root.classList.toggle('dark', resolved === 'dark')
  if (prev !== resolved && typeof window !== 'undefined') {
    window.dispatchEvent(new CustomEvent('theme-changed', { detail: { theme: resolved } }))
  }
}

export function initTheme(): ResolvedTheme {
  systemPrefersDark.value = querySystemDark()
  const stored = readStoredMode()
  themeMode.value = stored ?? 'system'
  const resolved = resolveTheme(themeMode.value)
  applyResolvedTheme(resolved)

  if (!initialized && typeof window !== 'undefined') {
    initialized = true
    if (typeof window.matchMedia === 'function') {
      const media = window.matchMedia('(prefers-color-scheme: dark)')
      const onMediaChange = (e: MediaQueryListEvent) => {
        systemPrefersDark.value = e.matches
        if (themeMode.value === 'system') {
          applyResolvedTheme(resolveTheme('system'))
        }
      }
      media.addEventListener?.('change', onMediaChange)
    }

    window.addEventListener('storage', (e) => {
      if (e.key !== STORAGE_KEY) return
      themeMode.value = readStoredMode() ?? 'system'
      applyResolvedTheme(resolveTheme(themeMode.value))
    })
  }

  return resolved
}

export function setThemeMode(next: ThemeMode, origin?: ThemeTransitionOrigin): void {
  if (!isValidMode(next)) return
  const currentResolved = resolveTheme(themeMode.value)
  themeMode.value = next
  writeStoredMode(next)
  const nextResolved = resolveTheme(next)

  if (
    typeof document === 'undefined' ||
    nextResolved === currentResolved ||
    !origin ||
    typeof document.startViewTransition !== 'function' ||
    prefersReducedMotion()
  ) {
    applyResolvedTheme(nextResolved)
    return
  }

  const root = document.documentElement
  const far = Math.hypot(
    Math.max(origin.x, window.innerWidth - origin.x),
    Math.max(origin.y, window.innerHeight - origin.y)
  )
  root.style.setProperty('--lx', `${origin.x}px`)
  root.style.setProperty('--ly', `${origin.y}px`)
  root.style.setProperty('--lr', `${far}px`)
  root.dataset.lights = nextResolved === 'dark' ? 'off' : 'on'

  const transition = document.startViewTransition(() => {
    applyResolvedTheme(nextResolved)
  })
  transition.ready.catch(() => {})
  transition.finished.finally(() => {
    delete root.dataset.lights
  })
}

export function getOriginFromEvent(event?: Event): ThemeTransitionOrigin | undefined {
  if (!event) return undefined
  if (event instanceof MouseEvent && (event.clientX !== 0 || event.clientY !== 0)) {
    return { x: event.clientX, y: event.clientY }
  }
  const target = event.currentTarget
  if (target instanceof HTMLElement) {
    const rect = target.getBoundingClientRect()
    return { x: rect.left + rect.width / 2, y: rect.top + rect.height / 2 }
  }
  return undefined
}

export function useTheme() {
  if (!initialized && typeof document !== 'undefined') {
    initTheme()
  }

  const resolvedTheme = computed<ResolvedTheme>(() => resolveTheme(themeMode.value))
  const isDark = computed<boolean>(() => resolvedTheme.value === 'dark')

  function setMode(next: ThemeMode, eventOrOrigin?: Event | ThemeTransitionOrigin): void {
    const origin =
      eventOrOrigin && 'x' in eventOrOrigin && 'y' in eventOrOrigin
        ? eventOrOrigin
        : getOriginFromEvent(eventOrOrigin as Event | undefined)
    setThemeMode(next, origin)
  }

  function toggleTheme(event?: Event): void {
    const next: ThemeMode = isDark.value ? 'light' : 'dark'
    setMode(next, event)
  }

  return {
    mode: themeMode,
    resolvedTheme,
    isDark,
    setMode,
    toggleTheme
  }
}
