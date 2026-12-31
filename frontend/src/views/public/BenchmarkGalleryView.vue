<template>
  <div class="min-h-screen bg-gray-50 text-gray-900 dark:bg-dark-950 dark:text-gray-100">
    <!-- Top Header -->
    <header
      class="sticky top-0 z-20 border-b border-gray-200/80 bg-white/85 backdrop-blur-md dark:border-dark-800 dark:bg-dark-900/85"
    >
      <div class="mx-auto flex max-w-7xl flex-wrap items-center justify-between gap-3 px-4 py-3.5 sm:px-6">
        <div class="flex items-center gap-3">
          <div
            class="flex h-9 w-9 items-center justify-center rounded-xl bg-gradient-to-br from-primary-500 to-indigo-600 text-white shadow-sm"
          >
            <svg class="h-5 w-5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8">
              <path
                stroke-linecap="round"
                stroke-linejoin="round"
                d="M9.75 3.104v5.714a2.25 2.25 0 01-.659 1.591L5 14.5M9.75 3.104c-.251.023-.501.05-.75.082m.75-.082a24.301 24.301 0 014.5 0m0 0v5.714c0 .597.237 1.17.659 1.591L19.8 15.3M14.25 3.104c.251.023.501.05.75.082M19.8 15.3l-1.57.393A9.065 9.065 0 0112 15a9.065 9.065 0 00-6.23-.693L5 14.5m14.8.8l1.402 1.402c1.232 1.232.65 3.318-1.067 3.611A48.309 48.309 0 0112 21c-2.773 0-5.491-.235-8.135-.687-1.718-.293-2.3-2.379-1.067-3.61L5 14.5"
              />
            </svg>
          </div>
          <div>
            <h1 class="text-base font-semibold tracking-tight sm:text-lg">
              {{ t('benchmarkGallery.title', '模型视觉评测画廊') }}
            </h1>
            <p class="text-xs text-gray-500 dark:text-gray-400">
              {{
                t(
                  'benchmarkGallery.subtitle',
                  '定时自动运行各账号的 HTML / SVG 能力测试（如鹈鹕骑车测试），直观追踪模型表现与降智波动'
                )
              }}
            </p>
          </div>
        </div>

        <div class="flex items-center gap-2">
          <button
            type="button"
            class="inline-flex items-center gap-1.5 rounded-lg border border-gray-200 bg-white px-3 py-1.5 text-xs font-medium text-gray-700 shadow-sm transition hover:bg-gray-50 dark:border-dark-700 dark:bg-dark-800 dark:text-gray-200 dark:hover:bg-dark-700"
            :disabled="loading"
            @click="loadGallery"
          >
            <svg
              class="h-3.5 w-3.5"
              :class="{ 'animate-spin': loading }"
              fill="none"
              viewBox="0 0 24 24"
              stroke="currentColor"
              stroke-width="2"
            >
              <path
                stroke-linecap="round"
                stroke-linejoin="round"
                d="M16.023 9.348h4.992v-.001M2.985 19.644v-4.992m0 0h4.992m-4.993 0l3.181 3.183a8.25 8.25 0 0013.803-3.7M4.031 9.865a8.25 8.25 0 0113.803-3.7l3.181 3.182m0-4.991v4.99"
              />
            </svg>
            {{ t('common.refresh', '刷新') }}
          </button>
          <router-link
            to="/home"
            class="inline-flex items-center rounded-lg border border-gray-200 bg-white px-3 py-1.5 text-xs font-medium text-gray-700 transition hover:bg-gray-50 dark:border-dark-700 dark:bg-dark-800 dark:text-gray-200 dark:hover:bg-dark-700"
          >
            {{ t('common.home', '返回首页') }}
          </router-link>
        </div>
      </div>
    </header>

    <main class="mx-auto max-w-7xl px-4 py-6 sm:px-6">
      <!-- Filter Bar -->
      <div
        class="mb-6 flex flex-col gap-3 rounded-2xl border border-gray-200/80 bg-white p-4 shadow-sm dark:border-dark-800 dark:bg-dark-900 sm:flex-row sm:items-center sm:justify-between"
      >
        <div class="flex flex-wrap items-center gap-2">
          <span class="text-xs font-medium text-gray-500 dark:text-gray-400">
            {{ t('benchmarkGallery.filterAccount', '账号分组：') }}
          </span>
          <button
            type="button"
            class="rounded-full px-3 py-1 text-xs font-medium transition"
            :class="
              selectedAccountAlias === 'ALL'
                ? 'bg-primary-600 text-white shadow-sm'
                : 'bg-gray-100 text-gray-600 hover:bg-gray-200 dark:bg-dark-800 dark:text-gray-300 dark:hover:bg-dark-700'
            "
            @click="selectedAccountAlias = 'ALL'"
          >
            {{ t('common.all', '全部') }} ({{ tasks.length }})
          </button>
          <button
            v-for="alias in accountAliases"
            :key="alias"
            type="button"
            class="rounded-full px-3 py-1 text-xs font-medium transition"
            :class="
              selectedAccountAlias === alias
                ? 'bg-primary-600 text-white shadow-sm'
                : 'bg-gray-100 text-gray-600 hover:bg-gray-200 dark:bg-dark-800 dark:text-gray-300 dark:hover:bg-dark-700'
            "
            @click="selectedAccountAlias = alias"
          >
            {{ alias }} ({{ countByAlias(alias) }})
          </button>
        </div>

        <div class="flex items-center gap-2">
          <input
            v-model="searchQuery"
            type="text"
            :placeholder="t('benchmarkGallery.searchPlaceholder', '搜索任务名 / 模型 / 账号...')"
            class="w-full rounded-lg border border-gray-200 bg-gray-50 px-3 py-1.5 text-xs text-gray-800 placeholder-gray-400 focus:border-primary-500 focus:bg-white focus:outline-none dark:border-dark-700 dark:bg-dark-800 dark:text-gray-100 sm:w-56"
          />
        </div>
      </div>

      <!-- Loading -->
      <div v-if="loading && tasks.length === 0" class="grid grid-cols-1 gap-6 md:grid-cols-2">
        <div
          v-for="n in 4"
          :key="n"
          class="h-96 animate-pulse rounded-2xl border border-gray-200 bg-white p-5 dark:border-dark-800 dark:bg-dark-900"
        />
      </div>

      <!-- Error -->
      <div
        v-else-if="errorMsg"
        class="rounded-2xl border border-red-200 bg-red-50 p-6 text-center text-sm text-red-600 dark:border-red-900/50 dark:bg-red-950/30 dark:text-red-400"
      >
        {{ errorMsg }}
      </div>

      <!-- Empty -->
      <div
        v-else-if="filteredTasks.length === 0"
        class="rounded-2xl border border-dashed border-gray-300 bg-white p-12 text-center dark:border-dark-700 dark:bg-dark-900"
      >
        <p class="text-sm font-medium text-gray-700 dark:text-gray-200">
          {{ t('benchmarkGallery.empty', '暂无公开的评测作品') }}
        </p>
        <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">
          {{ t('benchmarkGallery.emptyHint', '管理员可在后台「评测画廊」中添加账号并开启定时评测任务。') }}
        </p>
      </div>

      <!-- Gallery Grid -->
      <div v-else class="grid grid-cols-1 gap-6 lg:grid-cols-2">
        <article
          v-for="task in filteredTasks"
          :key="task.id"
          class="flex flex-col overflow-hidden rounded-2xl border border-gray-200/90 bg-white shadow-sm transition hover:shadow-md dark:border-dark-800 dark:bg-dark-900"
        >
          <!-- Card Header -->
          <div class="flex flex-wrap items-start justify-between gap-2 border-b border-gray-100 px-5 py-3.5 dark:border-dark-800">
            <div class="min-w-0">
              <div class="flex flex-wrap items-center gap-2">
                <span
                  class="inline-flex items-center rounded-md bg-primary-50 px-2 py-0.5 text-xs font-semibold text-primary-700 dark:bg-primary-900/30 dark:text-primary-300"
                >
                  {{ task.account_alias }}
                </span>
                <h2 class="truncate text-sm font-semibold text-gray-900 dark:text-white">
                  {{ task.name }}
                </h2>
              </div>
              <div class="mt-1.5 flex flex-wrap items-center gap-1.5 text-[11px] text-gray-500 dark:text-gray-400">
                <span class="rounded bg-gray-100 px-1.5 py-0.5 font-mono dark:bg-dark-800">
                  {{ task.model_id }}
                </span>
                <span
                  v-if="task.reasoning_effort"
                  class="rounded bg-amber-50 px-1.5 py-0.5 font-medium text-amber-700 dark:bg-amber-900/30 dark:text-amber-300"
                >
                  effort: {{ task.reasoning_effort }}
                </span>
                <span class="rounded bg-gray-100 px-1.5 py-0.5 font-mono dark:bg-dark-800">
                  {{ task.cron_expression }}
                </span>
              </div>
            </div>

            <div class="flex items-center gap-1.5">
              <button
                v-if="activeResult(task)"
                type="button"
                class="rounded-lg border border-gray-200 px-2.5 py-1 text-xs font-medium text-gray-700 transition hover:bg-gray-50 dark:border-dark-700 dark:text-gray-200 dark:hover:bg-dark-800"
                @click="openInspectModal(task, activeResult(task)!)"
              >
                {{ t('benchmarkGallery.inspectCompare', '放大 / 对比') }}
              </button>
            </div>
          </div>

          <!-- Sandboxed Preview Frame -->
          <div class="relative h-80 w-full bg-white dark:bg-dark-950">
            <template v-if="activeResult(task)">
              <div
                v-if="activeResult(task)!.status !== 'success'"
                class="flex h-full flex-col items-center justify-center p-6 text-center"
              >
                <span class="rounded-full bg-red-100 px-2.5 py-1 text-xs font-semibold text-red-700 dark:bg-red-900/40 dark:text-red-300">
                  {{ t('benchmarkGallery.runFailed', '本次运行失败') }}
                </span>
                <p class="mt-2 max-w-md break-words font-mono text-xs text-red-600 dark:text-red-400">
                  {{ activeResult(task)!.error_message || 'Unknown error' }}
                </p>
              </div>
              <iframe
                v-else
                :key="`${task.id}-${activeResult(task)!.id}`"
                :srcdoc="activeResult(task)!.rendered_html"
                :sandbox="sandboxAttr(activeResult(task)!.artifact_kind)"
                referrerpolicy="no-referrer"
                loading="lazy"
                class="h-full w-full border-0 bg-white"
                :title="`${task.account_alias} - ${task.name}`"
              />
            </template>
            <div v-else class="flex h-full items-center justify-center text-xs text-gray-400">
              {{ t('benchmarkGallery.noRunYet', '尚未执行，等待下次定时触发') }}
            </div>

            <!-- Loading overlay when switching timeline item -->
            <div
              v-if="loadingResultTaskId === task.id"
              class="absolute inset-0 flex items-center justify-center bg-white/70 backdrop-blur-[1px] dark:bg-dark-900/70"
            >
              <span class="text-xs font-medium text-gray-600 dark:text-gray-300">
                {{ t('common.loading', '加载中...') }}
              </span>
            </div>
          </div>

          <!-- Metrics & Timeline Footer -->
          <div class="border-t border-gray-100 bg-gray-50/70 px-5 py-3 dark:border-dark-800 dark:bg-dark-950/60">
            <div v-if="activeResult(task)" class="flex flex-wrap items-center gap-x-4 gap-y-1 text-[11px] text-gray-600 dark:text-gray-400">
              <span>
                <strong class="font-medium text-gray-800 dark:text-gray-200">{{ formatTime(activeResult(task)!.created_at) }}</strong>
              </span>
              <span>
                耗时: <strong class="font-mono text-gray-800 dark:text-gray-200">{{ formatLatency(activeResult(task)!.latency_ms) }}</strong>
              </span>
              <span v-if="activeResult(task)!.output_tokens > 0">
                Output: <strong class="font-mono text-gray-800 dark:text-gray-200">{{ activeResult(task)!.output_tokens }}</strong>
              </span>
              <span v-if="activeResult(task)!.reasoning_tokens > 0" class="text-indigo-600 dark:text-indigo-400">
                Reasoning: <strong class="font-mono">{{ activeResult(task)!.reasoning_tokens }}</strong>
              </span>
              <span v-if="activeResult(task)!.artifact_bytes > 0">
                {{ activeResult(task)!.artifact_kind.toUpperCase() }}:
                <strong class="font-mono text-gray-800 dark:text-gray-200">{{ formatBytes(activeResult(task)!.artifact_bytes) }}</strong>
              </span>
              <span
                v-if="activeResult(task)!.actual_model && activeResult(task)!.actual_model !== task.model_id"
                class="rounded bg-rose-100 px-1.5 py-0.5 font-mono text-rose-700 dark:bg-rose-900/40 dark:text-rose-300"
                title="上游实际返回模型与配置模型不一致"
              >
                actual: {{ activeResult(task)!.actual_model }}
              </span>
            </div>

            <!-- Timeline Pills -->
            <div v-if="task.recent_history && task.recent_history.length > 1" class="mt-2.5 flex items-center gap-1.5 overflow-x-auto pb-0.5">
              <span class="shrink-0 text-[11px] text-gray-400">历史快照:</span>
              <button
                v-for="item in task.recent_history.slice(0, 10)"
                :key="item.id"
                type="button"
                class="shrink-0 rounded-md border px-2 py-0.5 text-[11px] font-mono transition"
                :class="
                  activeResult(task)?.id === item.id
                    ? 'border-primary-500 bg-primary-50 text-primary-700 dark:bg-primary-900/40 dark:text-primary-300'
                    : item.status === 'success'
                      ? 'border-gray-200 bg-white text-gray-600 hover:border-gray-300 dark:border-dark-700 dark:bg-dark-800 dark:text-gray-300'
                      : 'border-red-200 bg-red-50 text-red-600 dark:border-red-900/40 dark:bg-red-950/30 dark:text-red-400'
                "
                @click="selectHistoryResult(task, item.id)"
              >
                {{ formatShortTime(item.created_at) }}
              </button>
            </div>
          </div>
        </article>
      </div>
    </main>

    <!-- Fullscreen Inspect & Side-by-Side Compare Modal -->
    <div
      v-if="inspectTask && inspectPrimary"
      class="fixed inset-0 z-50 flex items-center justify-center bg-black/60 p-3 backdrop-blur-sm sm:p-6"
      @click.self="closeInspectModal"
    >
      <div
        class="flex h-[90vh] w-full max-w-6xl flex-col overflow-hidden rounded-2xl bg-white shadow-2xl dark:bg-dark-900"
      >
        <div class="flex flex-wrap items-center justify-between gap-2 border-b border-gray-200 px-5 py-3.5 dark:border-dark-800">
          <div class="flex flex-wrap items-center gap-2">
            <span class="rounded-md bg-primary-50 px-2 py-0.5 text-xs font-semibold text-primary-700 dark:bg-primary-900/30 dark:text-primary-300">
              {{ inspectTask.account_alias }}
            </span>
            <h3 class="text-sm font-semibold text-gray-900 dark:text-white">{{ inspectTask.name }}</h3>
            <span class="rounded bg-gray-100 px-1.5 py-0.5 font-mono text-xs text-gray-600 dark:bg-dark-800 dark:text-gray-300">
              {{ inspectTask.model_id }}
            </span>
          </div>

          <div class="flex flex-wrap items-center gap-2">
            <button
              v-if="inspectTask.recent_history && inspectTask.recent_history.length > 1"
              type="button"
              class="rounded-lg border px-2.5 py-1 text-xs font-medium transition"
              :class="
                compareMode
                  ? 'border-primary-500 bg-primary-50 text-primary-700 dark:bg-primary-900/40 dark:text-primary-300'
                  : 'border-gray-200 text-gray-700 hover:bg-gray-50 dark:border-dark-700 dark:text-gray-200 dark:hover:bg-dark-800'
              "
              @click="toggleCompareMode"
            >
              {{ compareMode ? '退出左右对比' : '左右对比历史' }}
            </button>
            <button
              type="button"
              class="rounded-lg border px-2.5 py-1 text-xs font-medium transition"
              :class="
                showSourceTab
                  ? 'border-primary-500 bg-primary-50 text-primary-700 dark:bg-primary-900/40 dark:text-primary-300'
                  : 'border-gray-200 text-gray-700 hover:bg-gray-50 dark:border-dark-700 dark:text-gray-200 dark:hover:bg-dark-800'
              "
              @click="showSourceTab = !showSourceTab"
            >
              {{ showSourceTab ? '返回渲染视图' : '查看 Prompt & 源码' }}
            </button>
            <button
              type="button"
              class="rounded-lg p-1 text-gray-400 hover:bg-gray-100 hover:text-gray-700 dark:hover:bg-dark-800 dark:hover:text-gray-200"
              @click="closeInspectModal"
            >
              ✕
            </button>
          </div>
        </div>

        <!-- Source & Prompt Tab -->
        <div v-if="showSourceTab" class="flex-1 space-y-4 overflow-y-auto p-5">
          <div>
            <h4 class="mb-1.5 text-xs font-semibold uppercase tracking-wider text-gray-500">Prompt</h4>
            <pre
              class="whitespace-pre-wrap rounded-xl border border-gray-200 bg-gray-50 p-3.5 font-mono text-xs text-gray-800 dark:border-dark-700 dark:bg-dark-950 dark:text-gray-200"
            >{{ inspectTask.prompt }}</pre>
          </div>
          <div>
            <h4 class="mb-1.5 text-xs font-semibold uppercase tracking-wider text-gray-500">
              Extracted HTML / SVG ({{ formatBytes(inspectPrimary.artifact_bytes) }})
            </h4>
            <pre
              class="max-h-[45vh] overflow-auto whitespace-pre-wrap rounded-xl border border-gray-200 bg-gray-50 p-3.5 font-mono text-xs text-gray-800 dark:border-dark-700 dark:bg-dark-950 dark:text-gray-200"
            >{{ inspectPrimary.rendered_html || inspectPrimary.response_text }}</pre>
          </div>
        </div>

        <!-- Render / Compare View -->
        <div
          v-else
          class="grid flex-1 gap-3 overflow-hidden bg-gray-100 p-3 dark:bg-dark-950"
          :class="compareMode ? 'grid-cols-1 md:grid-cols-2' : 'grid-cols-1'"
        >
          <!-- Primary Pane -->
          <div class="flex flex-col overflow-hidden rounded-xl border border-gray-200 bg-white dark:border-dark-800 dark:bg-dark-900">
            <div class="flex items-center justify-between gap-2 border-b border-gray-100 px-3 py-2 text-xs dark:border-dark-800">
              <select
                :value="inspectPrimary.id"
                class="rounded border border-gray-200 bg-white px-2 py-1 text-xs font-mono dark:border-dark-700 dark:bg-dark-800"
                @change="onSelectInspectPrimary(Number(($event.target as HTMLSelectElement).value))"
              >
                <option v-for="h in inspectTask.recent_history || []" :key="h.id" :value="h.id">
                  {{ formatTime(h.created_at) }} · {{ h.status }} · {{ formatLatency(h.latency_ms) }}
                </option>
              </select>
              <span class="font-mono text-[11px] text-gray-500">
                out: {{ inspectPrimary.output_tokens }} / reason: {{ inspectPrimary.reasoning_tokens }}
              </span>
            </div>
            <iframe
              v-if="inspectPrimary.status === 'success'"
              :key="`primary-${inspectPrimary.id}`"
              :srcdoc="inspectPrimary.rendered_html"
              :sandbox="sandboxAttr(inspectPrimary.artifact_kind)"
              referrerpolicy="no-referrer"
              class="flex-1 border-0 bg-white"
            />
            <div v-else class="flex flex-1 items-center justify-center p-6 text-xs text-red-500">
              {{ inspectPrimary.error_message || 'Failed' }}
            </div>
          </div>

          <!-- Secondary Compare Pane -->
          <div
            v-if="compareMode"
            class="flex flex-col overflow-hidden rounded-xl border border-gray-200 bg-white dark:border-dark-800 dark:bg-dark-900"
          >
            <div class="flex items-center justify-between gap-2 border-b border-gray-100 px-3 py-2 text-xs dark:border-dark-800">
              <select
                :value="inspectSecondary?.id"
                class="rounded border border-gray-200 bg-white px-2 py-1 text-xs font-mono dark:border-dark-700 dark:bg-dark-800"
                @change="onSelectInspectSecondary(Number(($event.target as HTMLSelectElement).value))"
              >
                <option v-for="h in inspectTask.recent_history || []" :key="h.id" :value="h.id">
                  {{ formatTime(h.created_at) }} · {{ h.status }} · {{ formatLatency(h.latency_ms) }}
                </option>
              </select>
              <span v-if="inspectSecondary" class="font-mono text-[11px] text-gray-500">
                out: {{ inspectSecondary.output_tokens }} / reason: {{ inspectSecondary.reasoning_tokens }}
              </span>
            </div>
            <iframe
              v-if="inspectSecondary && inspectSecondary.status === 'success'"
              :key="`secondary-${inspectSecondary.id}`"
              :srcdoc="inspectSecondary.rendered_html"
              :sandbox="sandboxAttr(inspectSecondary.artifact_kind)"
              referrerpolicy="no-referrer"
              class="flex-1 border-0 bg-white"
            />
            <div v-else class="flex flex-1 items-center justify-center p-6 text-xs text-gray-400">
              {{ inspectSecondary?.error_message || '请选择历史快照进行对比' }}
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  getPublicBenchmarkGallery,
  getPublicBenchmarkResult,
  type PublicBenchmarkResult,
  type PublicBenchmarkTask
} from '@/api/benchmarks'

const { t } = useI18n()

const loading = ref(false)
const errorMsg = ref('')
const tasks = ref<PublicBenchmarkTask[]>([])
const selectedAccountAlias = ref('ALL')
const searchQuery = ref('')

// Cache fetched full results by resultId and selected result per task card
const resultCache = reactive<Record<number, PublicBenchmarkResult>>({})
const selectedResultByTask = reactive<Record<number, PublicBenchmarkResult>>({})
const loadingResultTaskId = ref<number | null>(null)

// Inspect / Compare modal state
const inspectTask = ref<PublicBenchmarkTask | null>(null)
const inspectPrimary = ref<PublicBenchmarkResult | null>(null)
const inspectSecondary = ref<PublicBenchmarkResult | null>(null)
const compareMode = ref(false)
const showSourceTab = ref(false)

const accountAliases = computed(() => {
  const set = new Set<string>()
  for (const task of tasks.value) {
    if (task.account_alias) set.add(task.account_alias)
  }
  return Array.from(set)
})

const filteredTasks = computed(() => {
  const q = searchQuery.value.trim().toLowerCase()
  return tasks.value.filter((task) => {
    if (selectedAccountAlias.value !== 'ALL' && task.account_alias !== selectedAccountAlias.value) {
      return false
    }
    if (!q) return true
    return (
      task.name.toLowerCase().includes(q) ||
      task.account_alias.toLowerCase().includes(q) ||
      task.model_id.toLowerCase().includes(q)
    )
  })
})

function countByAlias(alias: string): number {
  return tasks.value.filter((t) => t.account_alias === alias).length
}

function activeResult(task: PublicBenchmarkTask): PublicBenchmarkResult | null {
  return selectedResultByTask[task.id] ?? task.latest_result ?? null
}

// Never include allow-same-origin so untrusted LLM HTML/JS cannot access host cookies/storage.
function sandboxAttr(kind: string): string {
  return kind === 'svg' ? '' : 'allow-scripts'
}

async function fetchResultCached(resultId: number): Promise<PublicBenchmarkResult> {
  if (resultCache[resultId]) {
    return resultCache[resultId]
  }
  const full = await getPublicBenchmarkResult(resultId)
  resultCache[resultId] = full
  return full
}

async function selectHistoryResult(task: PublicBenchmarkTask, resultId: number) {
  if (activeResult(task)?.id === resultId) return
  loadingResultTaskId.value = task.id
  try {
    const full = await fetchResultCached(resultId)
    selectedResultByTask[task.id] = full
  } catch (err) {
    console.error('Failed to load benchmark result:', err)
  } finally {
    loadingResultTaskId.value = null
  }
}

async function openInspectModal(task: PublicBenchmarkTask, result: PublicBenchmarkResult) {
  inspectTask.value = task
  inspectPrimary.value = result
  inspectSecondary.value = null
  compareMode.value = false
  showSourceTab.value = false
}

function closeInspectModal() {
  inspectTask.value = null
  inspectPrimary.value = null
  inspectSecondary.value = null
  compareMode.value = false
  showSourceTab.value = false
}

async function toggleCompareMode() {
  compareMode.value = !compareMode.value
  if (compareMode.value && inspectTask.value && !inspectSecondary.value) {
    const history = inspectTask.value.recent_history || []
    const other = history.find((h) => h.id !== inspectPrimary.value?.id) ?? history[0]
    if (other) {
      inspectSecondary.value = await fetchResultCached(other.id)
    }
  }
}

async function onSelectInspectPrimary(resultId: number) {
  if (!resultId) return
  inspectPrimary.value = await fetchResultCached(resultId)
}

async function onSelectInspectSecondary(resultId: number) {
  if (!resultId) return
  inspectSecondary.value = await fetchResultCached(resultId)
}

async function loadGallery() {
  loading.value = true
  errorMsg.value = ''
  try {
    const list = await getPublicBenchmarkGallery()
    tasks.value = list
    for (const task of list) {
      if (task.latest_result) {
        resultCache[task.latest_result.id] = task.latest_result
      }
    }
  } catch (err: any) {
    errorMsg.value = err?.message || '加载评测画廊失败'
  } finally {
    loading.value = false
  }
}

function formatTime(iso?: string | null): string {
  if (!iso) return '-'
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return iso
  return d.toLocaleString()
}

function formatShortTime(iso?: string | null): string {
  if (!iso) return '-'
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return iso
  const mm = String(d.getMonth() + 1).padStart(2, '0')
  const dd = String(d.getDate()).padStart(2, '0')
  const hh = String(d.getHours()).padStart(2, '0')
  const mi = String(d.getMinutes()).padStart(2, '0')
  return `${mm}-${dd} ${hh}:${mi}`
}

function formatLatency(ms: number): string {
  if (!ms) return '-'
  if (ms < 1000) return `${ms}ms`
  return `${(ms / 1000).toFixed(1)}s`
}

function formatBytes(bytes: number): string {
  if (!bytes) return '0 B'
  if (bytes < 1024) return `${bytes} B`
  return `${(bytes / 1024).toFixed(1)} KB`
}

onMounted(() => {
  loadGallery()
})
</script>
