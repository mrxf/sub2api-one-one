<template>
  <AppLayout>
    <div class="space-y-6">
      <!-- Top Action Bar -->
      <div class="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1 class="text-xl font-semibold text-gray-900 dark:text-white">
            {{ t('admin.benchmarks.title', '公开评测画廊') }}
          </h1>
          <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">
            {{
              t(
                'admin.benchmarks.description',
                '配置定时 HTML/SVG 能力测试（如鹈鹕骑车测试），追踪不同账号的模型表现并公开展示。'
              )
            }}
          </p>
        </div>

        <div class="flex flex-wrap items-center gap-2">
          <a
            href="/gallery"
            target="_blank"
            rel="noopener noreferrer"
            class="inline-flex items-center gap-1.5 rounded-lg border border-gray-200 bg-white px-3.5 py-2 text-sm font-medium text-gray-700 shadow-sm transition hover:bg-gray-50 dark:border-dark-700 dark:bg-dark-800 dark:text-gray-200 dark:hover:bg-dark-700"
          >
            <span>{{ t('admin.benchmarks.openGallery', '打开公开画廊') }}</span>
            <span class="text-xs">↗</span>
          </a>
          <button
            type="button"
            class="inline-flex items-center gap-1.5 rounded-lg bg-primary-600 px-4 py-2 text-sm font-medium text-white shadow-sm transition hover:bg-primary-700"
            @click="openCreateModal"
          >
            + {{ t('admin.benchmarks.createTask', '新建评测任务') }}
          </button>
        </div>
      </div>

      <!-- Tasks Table Card -->
      <div class="overflow-hidden rounded-2xl border border-gray-200 bg-white shadow-sm dark:border-dark-800 dark:bg-dark-900">
        <div v-if="loading" class="p-8 text-center text-sm text-gray-500">
          {{ t('common.loading', '加载中...') }}
        </div>

        <div v-else-if="tasks.length === 0" class="p-12 text-center">
          <p class="text-sm font-medium text-gray-700 dark:text-gray-200">
            {{ t('admin.benchmarks.empty', '还没有配置评测任务') }}
          </p>
          <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">
            {{ t('admin.benchmarks.emptyHint', '点击右上角「新建评测任务」，选择一个 GPT 账号并套用鹈鹕测试模板即可开始。') }}
          </p>
        </div>

        <div v-else class="overflow-x-auto">
          <table class="min-w-full divide-y divide-gray-200 text-sm dark:divide-dark-800">
            <thead class="bg-gray-50 dark:bg-dark-950/60">
              <tr>
                <th class="px-4 py-3 text-left text-xs font-semibold uppercase tracking-wider text-gray-500">任务 / 公开别名</th>
                <th class="px-4 py-3 text-left text-xs font-semibold uppercase tracking-wider text-gray-500">绑定账号</th>
                <th class="px-4 py-3 text-left text-xs font-semibold uppercase tracking-wider text-gray-500">模型 / Effort</th>
                <th class="px-4 py-3 text-left text-xs font-semibold uppercase tracking-wider text-gray-500">计划 / 上次运行</th>
                <th class="px-4 py-3 text-left text-xs font-semibold uppercase tracking-wider text-gray-500">状态</th>
                <th class="px-4 py-3 text-right text-xs font-semibold uppercase tracking-wider text-gray-500">操作</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-gray-100 dark:divide-dark-800">
              <tr v-for="task in tasks" :key="task.id" class="hover:bg-gray-50/70 dark:hover:bg-dark-800/40">
                <td class="px-4 py-3.5">
                  <div class="font-medium text-gray-900 dark:text-white">{{ task.name }}</div>
                  <div class="mt-0.5 flex items-center gap-1.5 text-xs text-gray-500">
                    <span class="rounded bg-primary-50 px-1.5 py-0.5 font-medium text-primary-700 dark:bg-primary-900/30 dark:text-primary-300">
                      {{ task.account_alias }}
                    </span>
                    <span class="uppercase text-[11px] text-gray-400">{{ task.output_type }}</span>
                  </div>
                </td>
                <td class="px-4 py-3.5 text-xs text-gray-700 dark:text-gray-300">
                  <div>#{{ task.account_id }} {{ task.account_name || '-' }}</div>
                  <div class="mt-0.5 text-[11px] text-gray-400">{{ task.account_platform || '-' }}</div>
                </td>
                <td class="px-4 py-3.5 text-xs">
                  <div class="font-mono text-gray-800 dark:text-gray-200">{{ task.model_id }}</div>
                  <div v-if="task.reasoning_effort" class="mt-0.5 text-[11px] text-amber-600 dark:text-amber-400">
                    effort: {{ task.reasoning_effort }}
                  </div>
                </td>
                <td class="px-4 py-3.5 text-xs text-gray-600 dark:text-gray-400">
                  <div class="font-mono">{{ task.cron_expression }}</div>
                  <div class="mt-0.5 text-[11px]">
                    上次: {{ formatTime(task.last_run_at) }}
                  </div>
                  <div class="text-[11px] text-gray-400">
                    下次: {{ formatTime(task.next_run_at) }}
                  </div>
                </td>
                <td class="px-4 py-3.5 text-xs">
                  <div class="flex flex-col gap-1.5">
                    <button
                      type="button"
                      class="inline-flex w-fit items-center rounded-full px-2.5 py-0.5 text-[11px] font-medium transition"
                      :class="
                        task.enabled
                          ? 'bg-emerald-100 text-emerald-700 dark:bg-emerald-900/40 dark:text-emerald-300'
                          : 'bg-gray-100 text-gray-500 dark:bg-dark-800 dark:text-gray-400'
                      "
                      @click="toggleField(task, 'enabled')"
                    >
                      {{ task.enabled ? '定时已启用' : '定时已暂停' }}
                    </button>
                    <button
                      type="button"
                      class="inline-flex w-fit items-center rounded-full px-2.5 py-0.5 text-[11px] font-medium transition"
                      :class="
                        task.is_public
                          ? 'bg-blue-100 text-blue-700 dark:bg-blue-900/40 dark:text-blue-300'
                          : 'bg-gray-100 text-gray-500 dark:bg-dark-800 dark:text-gray-400'
                      "
                      @click="toggleField(task, 'is_public')"
                    >
                      {{ task.is_public ? '公开展示' : '仅后台可见' }}
                    </button>
                  </div>
                </td>
                <td class="px-4 py-3.5 text-right text-xs">
                  <div class="flex flex-wrap justify-end gap-1.5">
                    <button
                      type="button"
                      class="rounded-md bg-indigo-50 px-2.5 py-1 font-medium text-indigo-700 transition hover:bg-indigo-100 disabled:opacity-50 dark:bg-indigo-900/30 dark:text-indigo-300"
                      :disabled="runningTaskId === task.id"
                      @click="handleRunNow(task)"
                    >
                      {{ runningTaskId === task.id ? '运行中...' : '立即运行' }}
                    </button>
                    <button
                      type="button"
                      class="rounded-md border border-gray-200 px-2.5 py-1 font-medium text-gray-700 hover:bg-gray-50 dark:border-dark-700 dark:text-gray-200 dark:hover:bg-dark-800"
                      @click="openHistoryModal(task)"
                    >
                      历史
                    </button>
                    <button
                      type="button"
                      class="rounded-md border border-gray-200 px-2.5 py-1 font-medium text-gray-700 hover:bg-gray-50 dark:border-dark-700 dark:text-gray-200 dark:hover:bg-dark-800"
                      @click="openEditModal(task)"
                    >
                      编辑
                    </button>
                    <button
                      type="button"
                      class="rounded-md border border-red-200 px-2.5 py-1 font-medium text-red-600 hover:bg-red-50 dark:border-red-900/40 dark:text-red-400 dark:hover:bg-red-950/30"
                      @click="handleDelete(task)"
                    >
                      删除
                    </button>
                  </div>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
    </div>

    <!-- Create / Edit Task Modal -->
    <div
      v-if="showFormModal"
      class="fixed inset-0 z-50 flex items-center justify-center bg-black/50 p-4 backdrop-blur-sm"
      @click.self="showFormModal = false"
    >
      <div class="max-h-[90vh] w-full max-w-2xl overflow-y-auto rounded-2xl bg-white p-6 shadow-2xl dark:bg-dark-900">
        <div class="mb-4 flex items-center justify-between">
          <h2 class="text-base font-semibold text-gray-900 dark:text-white">
            {{ editingTaskId ? '编辑评测任务' : '新建评测任务' }}
          </h2>
          <button type="button" class="text-gray-400 hover:text-gray-600" @click="showFormModal = false">✕</button>
        </div>

        <form class="space-y-4" @submit.prevent="handleSave">
          <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
            <div>
              <label class="mb-1 block text-xs font-medium text-gray-700 dark:text-gray-300">任务名称 *</label>
              <input
                v-model="form.name"
                type="text"
                required
                placeholder="例如：鹈鹕骑自行车 SVG"
                class="w-full rounded-lg border border-gray-300 bg-white px-3 py-2 text-sm dark:border-dark-700 dark:bg-dark-800 dark:text-white"
              />
            </div>

            <div>
              <label class="mb-1 block text-xs font-medium text-gray-700 dark:text-gray-300">
                公开账号别名 *（展示给访客，避免泄露真实账号）
              </label>
              <input
                v-model="form.account_alias"
                type="text"
                required
                placeholder="例如：GPT-Pro 账号 A"
                class="w-full rounded-lg border border-gray-300 bg-white px-3 py-2 text-sm dark:border-dark-700 dark:bg-dark-800 dark:text-white"
              />
            </div>
          </div>

          <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
            <div>
              <label class="mb-1 block text-xs font-medium text-gray-700 dark:text-gray-300">选择账号 *</label>
              <select
                v-model.number="form.account_id"
                required
                class="w-full rounded-lg border border-gray-300 bg-white px-3 py-2 text-sm dark:border-dark-700 dark:bg-dark-800 dark:text-white"
                @change="onAccountSelectChange"
              >
                <option :value="0" disabled>请选择账号...</option>
                <option v-for="acc in accounts" :key="acc.id" :value="acc.id">
                  #{{ acc.id }} [{{ acc.platform }}] {{ acc.name }}
                </option>
              </select>
            </div>

            <div>
              <label class="mb-1 block text-xs font-medium text-gray-700 dark:text-gray-300">模型 ID *</label>
              <input
                v-model="form.model_id"
                type="text"
                required
                placeholder="例如：gpt-5.4 或 gpt-5.3-codex"
                class="w-full rounded-lg border border-gray-300 bg-white px-3 py-2 font-mono text-sm dark:border-dark-700 dark:bg-dark-800 dark:text-white"
              />
            </div>
          </div>

          <div class="grid grid-cols-1 gap-4 sm:grid-cols-3">
            <div>
              <label class="mb-1 block text-xs font-medium text-gray-700 dark:text-gray-300">Reasoning Effort</label>
              <select
                v-model="form.reasoning_effort"
                class="w-full rounded-lg border border-gray-300 bg-white px-3 py-2 text-sm dark:border-dark-700 dark:bg-dark-800 dark:text-white"
              >
                <option value="">默认（不强制指定）</option>
                <option value="low">low</option>
                <option value="medium">medium</option>
                <option value="high">high</option>
                <option value="xhigh">xhigh</option>
              </select>
            </div>

            <div>
              <label class="mb-1 block text-xs font-medium text-gray-700 dark:text-gray-300">输出格式</label>
              <select
                v-model="form.output_type"
                class="w-full rounded-lg border border-gray-300 bg-white px-3 py-2 text-sm dark:border-dark-700 dark:bg-dark-800 dark:text-white"
              >
                <option value="auto">自动识别 (HTML / SVG)</option>
                <option value="svg">纯 SVG</option>
                <option value="html">完整 HTML</option>
              </select>
            </div>

            <div>
              <label class="mb-1 block text-xs font-medium text-gray-700 dark:text-gray-300">保留历史条数</label>
              <input
                v-model.number="form.max_results"
                type="number"
                min="1"
                max="200"
                class="w-full rounded-lg border border-gray-300 bg-white px-3 py-2 text-sm dark:border-dark-700 dark:bg-dark-800 dark:text-white"
              />
            </div>
          </div>

          <div>
            <div class="mb-1 flex flex-wrap items-center justify-between gap-2">
              <label class="text-xs font-medium text-gray-700 dark:text-gray-300">Cron 调度表达式 *</label>
              <div class="flex flex-wrap gap-1">
                <button
                  v-for="preset in cronPresets"
                  :key="preset.expr"
                  type="button"
                  class="rounded bg-gray-100 px-2 py-0.5 text-[11px] text-gray-600 hover:bg-gray-200 dark:bg-dark-800 dark:text-gray-300"
                  @click="form.cron_expression = preset.expr"
                >
                  {{ preset.label }}
                </button>
              </div>
            </div>
            <input
              v-model="form.cron_expression"
              type="text"
              required
              placeholder="0 */8 * * *"
              class="w-full rounded-lg border border-gray-300 bg-white px-3 py-2 font-mono text-sm dark:border-dark-700 dark:bg-dark-800 dark:text-white"
            />
          </div>

          <div>
            <div class="mb-1 flex flex-wrap items-center justify-between gap-2">
              <label class="text-xs font-medium text-gray-700 dark:text-gray-300">评测提示词 (Prompt) *</label>
              <div class="flex flex-wrap gap-1">
                <button
                  v-for="tpl in promptTemplates"
                  :key="tpl.key"
                  type="button"
                  class="rounded bg-primary-50 px-2 py-0.5 text-[11px] font-medium text-primary-700 hover:bg-primary-100 dark:bg-primary-900/30 dark:text-primary-300"
                  @click="applyTemplate(tpl)"
                >
                  模板：{{ tpl.label }}
                </button>
              </div>
            </div>
            <textarea
              v-model="form.prompt"
              rows="6"
              required
              placeholder="输入要求模型输出完整 SVG 或单文件 HTML 的提示词..."
              class="w-full rounded-lg border border-gray-300 bg-white px-3 py-2 font-mono text-xs leading-relaxed dark:border-dark-700 dark:bg-dark-800 dark:text-white"
            />
          </div>

          <div class="flex flex-wrap items-center gap-6 pt-1">
            <label class="inline-flex items-center gap-2 text-xs text-gray-700 dark:text-gray-300">
              <input v-model="form.enabled" type="checkbox" class="rounded border-gray-300" />
              启用定时执行
            </label>
            <label class="inline-flex items-center gap-2 text-xs text-gray-700 dark:text-gray-300">
              <input v-model="form.is_public" type="checkbox" class="rounded border-gray-300" />
              在公开画廊 (/gallery) 展示
            </label>
            <div class="flex items-center gap-2 text-xs text-gray-700 dark:text-gray-300">
              <span>排序权重:</span>
              <input
                v-model.number="form.sort_order"
                type="number"
                class="w-20 rounded border border-gray-300 px-2 py-1 text-xs dark:border-dark-700 dark:bg-dark-800"
              />
            </div>
          </div>

          <div class="flex justify-end gap-2 border-t border-gray-100 pt-4 dark:border-dark-800">
            <button
              type="button"
              class="rounded-lg border border-gray-200 px-4 py-2 text-xs font-medium text-gray-700 hover:bg-gray-50 dark:border-dark-700 dark:text-gray-300"
              @click="showFormModal = false"
            >
              取消
            </button>
            <button
              type="submit"
              :disabled="saving"
              class="rounded-lg bg-primary-600 px-4 py-2 text-xs font-medium text-white hover:bg-primary-700 disabled:opacity-50"
            >
              {{ saving ? '保存中...' : '保存任务' }}
            </button>
          </div>
        </form>
      </div>
    </div>

    <!-- History Results Modal -->
    <div
      v-if="historyTask"
      class="fixed inset-0 z-50 flex items-center justify-center bg-black/50 p-4 backdrop-blur-sm"
      @click.self="historyTask = null"
    >
      <div class="flex h-[85vh] w-full max-w-5xl flex-col overflow-hidden rounded-2xl bg-white shadow-2xl dark:bg-dark-900">
        <div class="flex items-center justify-between border-b border-gray-200 px-5 py-3.5 dark:border-dark-800">
          <div>
            <h3 class="text-sm font-semibold text-gray-900 dark:text-white">
              {{ historyTask.name }} · 执行历史 ({{ historyResults.length }})
            </h3>
            <p class="text-xs text-gray-500">{{ historyTask.account_alias }} · {{ historyTask.model_id }}</p>
          </div>
          <button type="button" class="text-gray-400 hover:text-gray-600" @click="historyTask = null">✕</button>
        </div>

        <div v-if="historyLoading" class="flex flex-1 items-center justify-center text-sm text-gray-500">
          加载历史记录中...
        </div>

        <div v-else-if="historyResults.length === 0" class="flex flex-1 items-center justify-center text-sm text-gray-400">
          暂无执行记录
        </div>

        <div v-else class="grid flex-1 grid-cols-1 overflow-hidden md:grid-cols-3">
          <!-- Left List -->
          <div class="divide-y divide-gray-100 overflow-y-auto border-r border-gray-200 dark:divide-dark-800 dark:border-dark-800">
            <div
              v-for="item in historyResults"
              :key="item.id"
              class="cursor-pointer p-3.5 transition"
              :class="
                selectedHistoryResult?.id === item.id
                  ? 'bg-primary-50/70 dark:bg-primary-900/20'
                  : 'hover:bg-gray-50 dark:hover:bg-dark-800/40'
              "
              @click="selectedHistoryResult = item"
            >
              <div class="flex items-center justify-between gap-2">
                <span
                  class="rounded-full px-2 py-0.5 text-[11px] font-medium"
                  :class="
                    item.status === 'success'
                      ? 'bg-emerald-100 text-emerald-700 dark:bg-emerald-900/40 dark:text-emerald-300'
                      : 'bg-red-100 text-red-700 dark:bg-red-900/40 dark:text-red-300'
                  "
                >
                  {{ item.status }}
                </span>
                <button
                  type="button"
                  class="text-[11px] text-red-500 hover:underline"
                  @click.stop="handleDeleteResult(item.id)"
                >
                  删除
                </button>
              </div>
              <div class="mt-1.5 font-mono text-xs text-gray-800 dark:text-gray-200">
                {{ formatTime(item.created_at) }}
              </div>
              <div class="mt-1 flex flex-wrap gap-2 text-[11px] text-gray-500">
                <span>{{ formatLatency(item.latency_ms) }}</span>
                <span v-if="item.output_tokens > 0">out: {{ item.output_tokens }}</span>
                <span v-if="item.reasoning_tokens > 0">reason: {{ item.reasoning_tokens }}</span>
              </div>
            </div>
          </div>

          <!-- Right Preview -->
          <div class="col-span-2 flex flex-col overflow-hidden bg-gray-50 dark:bg-dark-950">
            <template v-if="selectedHistoryResult">
              <div
                v-if="selectedHistoryResult.status !== 'success'"
                class="flex flex-1 flex-col items-center justify-center p-6 text-center"
              >
                <p class="font-mono text-xs text-red-600 dark:text-red-400">
                  {{ selectedHistoryResult.error_message || 'Execution failed' }}
                </p>
              </div>
              <iframe
                v-else
                :key="selectedHistoryResult.id"
                :srcdoc="selectedHistoryResult.rendered_html || ''"
                :sandbox="selectedHistoryResult.artifact_kind === 'svg' ? '' : 'allow-scripts'"
                referrerpolicy="no-referrer"
                class="flex-1 border-0 bg-white"
              />
            </template>
          </div>
        </div>
      </div>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import AppLayout from '@/components/layout/AppLayout.vue'
import { adminAPI } from '@/api/admin'
import type { BenchmarkResult, BenchmarkTask, SaveBenchmarkTaskRequest } from '@/api/admin/benchmarks'
import { useAppStore } from '@/stores/app'

const { t } = useI18n()
const appStore = useAppStore()

const loading = ref(false)
const saving = ref(false)
const tasks = ref<BenchmarkTask[]>([])
const accounts = ref<Array<{ id: number; name: string; platform: string }>>([])
const runningTaskId = ref<number | null>(null)

const showFormModal = ref(false)
const editingTaskId = ref<number | null>(null)

const historyTask = ref<BenchmarkTask | null>(null)
const historyLoading = ref(false)
const historyResults = ref<BenchmarkResult[]>([])
const selectedHistoryResult = ref<BenchmarkResult | null>(null)

const cronPresets = [
  { label: '每4小时', expr: '0 */4 * * *' },
  { label: '每8小时', expr: '0 */8 * * *' },
  { label: '每12小时', expr: '0 */12 * * *' },
  { label: '每天 09:00', expr: '0 9 * * *' }
]

const promptTemplates = [
  {
    key: 'pelican',
    label: '鹈鹕骑自行车 (SVG)',
    name: '鹈鹕骑自行车 SVG',
    output_type: 'svg' as const,
    prompt:
      'Generate a clean, detailed SVG illustration of a pelican riding a bicycle. Output ONLY a single ```svg ... ``` code block with a proper viewBox and no extra explanation.'
  },
  {
    key: 'bouncing-balls',
    label: '旋转六边形弹球 (HTML)',
    name: '旋转六边形物理弹球',
    output_type: 'html' as const,
    prompt:
      'Create a single self-contained HTML file with HTML5 Canvas simulating 12 colorful balls bouncing with gravity and friction inside a slowly rotating hexagon. Output ONLY a single ```html ... ``` code block with no external dependencies and no explanation.'
  },
  {
    key: 'city-skyline',
    label: '赛博夜景画布 (HTML)',
    name: '动态城市夜景画布',
    output_type: 'html' as const,
    prompt:
      'Create a single self-contained HTML file rendering an animated twilight city skyline with glowing windows, moving clouds, and reflections on water using SVG or Canvas. Output ONLY a single ```html ... ``` code block with no external dependencies.'
  }
]

const form = reactive<SaveBenchmarkTaskRequest>({
  name: '',
  account_id: 0,
  account_alias: '',
  model_id: 'gpt-5.4',
  reasoning_effort: 'high',
  prompt: promptTemplates[0].prompt,
  output_type: 'auto',
  cron_expression: '0 */8 * * *',
  enabled: true,
  is_public: true,
  max_results: 30,
  sort_order: 0
})

async function loadTasks() {
  loading.value = true
  try {
    tasks.value = await adminAPI.benchmarks.listTasks()
  } catch (err: any) {
    appStore.showError(err?.message || '加载评测任务失败')
  } finally {
    loading.value = false
  }
}

async function loadAccounts() {
  try {
    const res = await adminAPI.accounts.list(1, 200, { lite: '1' })
    accounts.value = (res.items || []).map((a) => ({
      id: a.id,
      name: a.name,
      platform: a.platform
    }))
  } catch (err) {
    console.error('Failed to load accounts:', err)
  }
}

function openCreateModal() {
  editingTaskId.value = null
  Object.assign(form, {
    name: promptTemplates[0].name,
    account_id: accounts.value[0]?.id ?? 0,
    account_alias: accounts.value[0] ? `${accounts.value[0].platform.toUpperCase()} #${accounts.value[0].id}` : '',
    model_id: 'gpt-5.4',
    reasoning_effort: 'high',
    prompt: promptTemplates[0].prompt,
    output_type: 'auto',
    cron_expression: '0 */8 * * *',
    enabled: true,
    is_public: true,
    max_results: 30,
    sort_order: 0
  })
  showFormModal.value = true
}

function openEditModal(task: BenchmarkTask) {
  editingTaskId.value = task.id
  Object.assign(form, {
    name: task.name,
    account_id: task.account_id,
    account_alias: task.account_alias,
    model_id: task.model_id,
    reasoning_effort: task.reasoning_effort || '',
    prompt: task.prompt,
    output_type: task.output_type || 'auto',
    cron_expression: task.cron_expression || '0 */8 * * *',
    enabled: task.enabled,
    is_public: task.is_public,
    max_results: task.max_results || 30,
    sort_order: task.sort_order || 0
  })
  showFormModal.value = true
}

function onAccountSelectChange() {
  if (!editingTaskId.value && !form.account_alias.trim()) {
    const acc = accounts.value.find((a) => a.id === form.account_id)
    if (acc) {
      form.account_alias = `${acc.platform.toUpperCase()} #${acc.id}`
    }
  }
}

function applyTemplate(tpl: (typeof promptTemplates)[number]) {
  form.prompt = tpl.prompt
  form.output_type = tpl.output_type
  if (!form.name.trim()) {
    form.name = tpl.name
  }
}

async function handleSave() {
  saving.value = true
  try {
    if (editingTaskId.value) {
      await adminAPI.benchmarks.updateTask(editingTaskId.value, { ...form })
      appStore.showSuccess('评测任务已更新')
    } else {
      await adminAPI.benchmarks.createTask({ ...form })
      appStore.showSuccess('评测任务已创建')
    }
    showFormModal.value = false
    await loadTasks()
  } catch (err: any) {
    appStore.showError(err?.message || '保存失败')
  } finally {
    saving.value = false
  }
}

async function toggleField(task: BenchmarkTask, field: 'enabled' | 'is_public') {
  try {
    await adminAPI.benchmarks.updateTask(task.id, { [field]: !task[field] })
    task[field] = !task[field]
  } catch (err: any) {
    appStore.showError(err?.message || '更新状态失败')
  }
}

async function handleRunNow(task: BenchmarkTask) {
  runningTaskId.value = task.id
  try {
    const res = await adminAPI.benchmarks.runTaskNow(task.id)
    if (res.status === 'success') {
      appStore.showSuccess(`执行完成 (${formatLatency(res.latency_ms)}, ${res.artifact_kind.toUpperCase()})`)
    } else {
      appStore.showError(`执行失败: ${res.error_message || 'Unknown error'}`)
    }
    await loadTasks()
  } catch (err: any) {
    appStore.showError(err?.message || '执行失败')
  } finally {
    runningTaskId.value = null
  }
}

async function handleDelete(task: BenchmarkTask) {
  if (!window.confirm(`确定要删除评测任务「${task.name}」及其所有历史记录吗？`)) {
    return
  }
  try {
    await adminAPI.benchmarks.deleteTask(task.id)
    appStore.showSuccess('已删除')
    await loadTasks()
  } catch (err: any) {
    appStore.showError(err?.message || '删除失败')
  }
}

async function openHistoryModal(task: BenchmarkTask) {
  historyTask.value = task
  historyLoading.value = true
  historyResults.value = []
  selectedHistoryResult.value = null
  try {
    const list = await adminAPI.benchmarks.listTaskResults(task.id, 30, true)
    historyResults.value = list
    selectedHistoryResult.value = list[0] ?? null
  } catch (err: any) {
    appStore.showError(err?.message || '加载历史记录失败')
  } finally {
    historyLoading.value = false
  }
}

async function handleDeleteResult(resultId: number) {
  try {
    await adminAPI.benchmarks.deleteResult(resultId)
    historyResults.value = historyResults.value.filter((r) => r.id !== resultId)
    if (selectedHistoryResult.value?.id === resultId) {
      selectedHistoryResult.value = historyResults.value[0] ?? null
    }
  } catch (err: any) {
    appStore.showError(err?.message || '删除记录失败')
  }
}

function formatTime(iso?: string | null): string {
  if (!iso) return '-'
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return iso
  return d.toLocaleString()
}

function formatLatency(ms: number): string {
  if (!ms) return '-'
  if (ms < 1000) return `${ms}ms`
  return `${(ms / 1000).toFixed(1)}s`
}

onMounted(() => {
  loadTasks()
  loadAccounts()
})
</script>
