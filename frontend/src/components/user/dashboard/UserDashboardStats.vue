<template>
  <!-- Top Summary: Balance/Cost Hero + Unified Metrics Matrix -->
  <div class="grid grid-cols-1 gap-5 lg:grid-cols-12">
    <!-- Left Hero Card: Available Balance & Spend Overview -->
    <div
      v-if="!isSimple"
      class="card flex flex-col justify-between p-6 lg:col-span-5"
    >
      <div>
        <div class="flex items-center justify-between gap-2">
          <span class="text-xs font-medium text-[var(--s2-ink-2)]">
            {{ t('dashboard.balance') }}
          </span>
          <span class="inline-flex items-center gap-1.5 text-xs font-medium text-emerald-600 dark:text-emerald-400">
            <span class="h-1.5 w-1.5 rounded-full bg-emerald-500"></span>
            {{ t('common.available') }}
          </span>
        </div>
        <p class="mt-2 font-mono text-[32px] font-semibold leading-tight tracking-tight tabular-nums text-[var(--s2-ink)]">
          ${{ formatBalance(balance) }}
        </p>
      </div>

      <div class="mt-6 grid grid-cols-2 gap-4 border-t border-[var(--s2-hair)] pt-4">
        <div>
          <p class="text-[11px] font-medium text-[var(--s2-ink-3)]">{{ t('dashboard.todayCost') }}</p>
          <p class="mt-1 font-mono text-base font-semibold tabular-nums text-[var(--s2-ink)]">
            <span class="text-[var(--s2-accent)]" :title="t('dashboard.actual')">${{ formatCost(stats?.today_actual_cost || 0) }}</span>
          </p>
          <p class="mt-0.5 font-mono text-[11px] tabular-nums text-[var(--s2-ink-3)]" :title="t('dashboard.standard')">
            / ${{ formatCost(stats?.today_cost || 0) }}
          </p>
        </div>
        <div>
          <p class="text-[11px] font-medium text-[var(--s2-ink-3)]">{{ t('common.total') }}</p>
          <p class="mt-1 font-mono text-base font-semibold tabular-nums text-[var(--s2-ink)]">
            <span :title="t('dashboard.actual')">${{ formatCost(stats?.total_actual_cost || 0) }}</span>
          </p>
          <p class="mt-0.5 font-mono text-[11px] tabular-nums text-[var(--s2-ink-3)]" :title="t('dashboard.standard')">
            / ${{ formatCost(stats?.total_cost || 0) }}
          </p>
        </div>
      </div>
    </div>

    <!-- Right Unified Metrics Strip -->
    <div :class="['card p-5', !isSimple ? 'lg:col-span-7' : 'lg:col-span-12']">
      <div class="grid grid-cols-2 gap-x-5 gap-y-5 sm:grid-cols-3">
        <!-- API Keys -->
        <div class="min-w-0">
          <div class="flex items-center gap-1.5 text-xs font-medium text-[var(--s2-ink-2)]">
            <Icon name="key" size="xs" class="text-[var(--s2-ink-3)]" />
            <span class="truncate">{{ t('dashboard.apiKeys') }}</span>
          </div>
          <p class="mt-1.5 font-mono text-xl font-semibold tabular-nums text-[var(--s2-ink)]">
            {{ stats?.total_api_keys || 0 }}
          </p>
          <p class="mt-0.5 inline-flex items-center gap-1.5 text-xs text-[var(--s2-ink-2)]">
            <span class="h-1.5 w-1.5 rounded-full bg-emerald-500"></span>
            <span class="tabular-nums">{{ stats?.active_api_keys || 0 }} {{ t('common.active') }}</span>
          </p>
        </div>

        <!-- Today Requests -->
        <div class="min-w-0">
          <div class="flex items-center gap-1.5 text-xs font-medium text-[var(--s2-ink-2)]">
            <Icon name="chart" size="xs" class="text-[var(--s2-ink-3)]" />
            <span class="truncate">{{ t('dashboard.todayRequests') }}</span>
          </div>
          <p class="mt-1.5 font-mono text-xl font-semibold tabular-nums text-[var(--s2-ink)]">
            {{ formatNumber(stats?.today_requests || 0) }}
          </p>
          <p class="mt-0.5 truncate text-xs tabular-nums text-[var(--s2-ink-3)]">
            {{ t('common.total') }}: {{ formatNumber(stats?.total_requests || 0) }}
          </p>
        </div>

        <!-- Performance (RPM/TPM) -->
        <div class="min-w-0">
          <div class="flex items-center gap-1.5 text-xs font-medium text-[var(--s2-ink-2)]">
            <Icon name="bolt" size="xs" class="text-[var(--s2-ink-3)]" />
            <span class="truncate">{{ t('dashboard.performance') }}</span>
          </div>
          <div class="mt-1.5 flex items-baseline gap-1.5">
            <span class="font-mono text-xl font-semibold tabular-nums text-[var(--s2-ink)]">
              {{ formatTokens(stats?.rpm || 0) }}
            </span>
            <span class="text-[11px] font-medium text-[var(--s2-ink-3)]">RPM</span>
          </div>
          <p class="mt-0.5 font-mono text-xs tabular-nums text-[var(--s2-accent)]">
            {{ formatTokens(stats?.tpm || 0) }}
            <span class="font-sans text-[var(--s2-ink-3)]">TPM</span>
          </p>
        </div>

        <!-- Today Tokens -->
        <div class="min-w-0">
          <div class="flex items-center gap-1.5 text-xs font-medium text-[var(--s2-ink-2)]">
            <Icon name="cube" size="xs" class="text-[var(--s2-ink-3)]" />
            <span class="truncate">{{ t('dashboard.todayTokens') }}</span>
          </div>
          <p class="mt-1.5 font-mono text-xl font-semibold tabular-nums text-[var(--s2-ink)]">
            {{ formatTokens(stats?.today_tokens || 0) }}
          </p>
          <p class="mt-0.5 text-[11px] leading-relaxed tabular-nums text-[var(--s2-ink-3)]" :title="`${t('dashboard.input')}: ${formatTokens(stats?.today_input_tokens || 0)} / ${t('dashboard.output')}: ${formatTokens(stats?.today_output_tokens || 0)} / ${t('dashboard.cache')}: ${formatTokens((stats?.today_cache_creation_tokens || 0) + (stats?.today_cache_read_tokens || 0))}`">
            {{ t('dashboard.input') }} {{ formatTokens(stats?.today_input_tokens || 0) }} · {{ t('dashboard.output') }} {{ formatTokens(stats?.today_output_tokens || 0) }} · {{ t('dashboard.cache') }} {{ formatTokens((stats?.today_cache_creation_tokens || 0) + (stats?.today_cache_read_tokens || 0)) }}
          </p>
        </div>

        <!-- Total Tokens -->
        <div class="min-w-0">
          <div class="flex items-center gap-1.5 text-xs font-medium text-[var(--s2-ink-2)]">
            <Icon name="database" size="xs" class="text-[var(--s2-ink-3)]" />
            <span class="truncate">{{ t('dashboard.totalTokens') }}</span>
          </div>
          <p class="mt-1.5 font-mono text-xl font-semibold tabular-nums text-[var(--s2-ink)]">
            {{ formatTokens(stats?.total_tokens || 0) }}
          </p>
          <p class="mt-0.5 text-[11px] leading-relaxed tabular-nums text-[var(--s2-ink-3)]" :title="`${t('dashboard.input')}: ${formatTokens(stats?.total_input_tokens || 0)} / ${t('dashboard.output')}: ${formatTokens(stats?.total_output_tokens || 0)} / ${t('dashboard.cache')}: ${formatTokens((stats?.total_cache_creation_tokens || 0) + (stats?.total_cache_read_tokens || 0))}`">
            {{ t('dashboard.input') }} {{ formatTokens(stats?.total_input_tokens || 0) }} · {{ t('dashboard.output') }} {{ formatTokens(stats?.total_output_tokens || 0) }} · {{ t('dashboard.cache') }} {{ formatTokens((stats?.total_cache_creation_tokens || 0) + (stats?.total_cache_read_tokens || 0)) }}
          </p>
        </div>

        <!-- Avg Response Time -->
        <div class="min-w-0">
          <div class="flex items-center gap-1.5 text-xs font-medium text-[var(--s2-ink-2)]">
            <Icon name="clock" size="xs" class="text-[var(--s2-ink-3)]" />
            <span class="truncate">{{ t('dashboard.avgResponse') }}</span>
          </div>
          <p class="mt-1.5 font-mono text-xl font-semibold tabular-nums text-[var(--s2-ink)]">
            {{ formatDuration(stats?.average_duration_ms || 0) }}
          </p>
          <p class="mt-0.5 truncate text-xs text-[var(--s2-ink-3)]">
            {{ t('dashboard.averageTime') }}
          </p>
        </div>
      </div>

      <!-- Simple Mode: show compact Today Cost inline -->
      <div
        v-if="isSimple"
        class="mt-5 flex flex-wrap items-center justify-between gap-3 border-t border-[var(--s2-hair)] pt-4 text-xs"
      >
        <div class="flex items-center gap-2">
          <span class="text-[var(--s2-ink-2)]">{{ t('dashboard.todayCost') }}</span>
          <span class="font-mono font-semibold text-[var(--s2-accent)]" :title="t('dashboard.actual')">
            ${{ formatCost(stats?.today_actual_cost || 0) }}
          </span>
          <span class="font-mono text-[var(--s2-ink-3)]" :title="t('dashboard.standard')">
            / ${{ formatCost(stats?.today_cost || 0) }}
          </span>
        </div>
        <div class="flex items-center gap-2">
          <span class="text-[var(--s2-ink-2)]">{{ t('common.total') }}</span>
          <span class="font-mono font-semibold text-[var(--s2-ink)]" :title="t('dashboard.actual')">
            ${{ formatCost(stats?.total_actual_cost || 0) }}
          </span>
          <span class="font-mono text-[var(--s2-ink-3)]" :title="t('dashboard.standard')">
            / ${{ formatCost(stats?.total_cost || 0) }}
          </span>
        </div>
      </div>
    </div>
  </div>

  <!-- Row 2: Per-platform breakdown -->
  <div v-if="!isSimple && platformCards.length > 0" class="card p-5">
    <div class="mb-4 flex items-center justify-between">
      <h3 class="text-[15px] font-semibold tracking-tight text-[var(--s2-ink)]">
        {{ t('dashboard.platformBreakdown') }}
      </h3>
      <span class="text-xs font-medium text-[var(--s2-ink-3)]">
        {{ t('dashboard.platformCount', { count: platformCount }) }}
      </span>
    </div>
    <div class="grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-4">
      <div
        v-for="(item, idx) in platformCards"
        :key="item.platform"
        data-testid="platform-card"
        :data-platform="item.platform"
        :class="[
          'rounded-xl p-3.5 transition-colors',
          item.isOther
            ? 'border border-dashed border-[var(--s2-hair-strong)] bg-transparent'
            : 'bg-[var(--s2-surface)] hover:bg-[var(--s2-fill)]'
        ]"
      >
        <div class="flex items-center justify-between gap-2">
          <span class="inline-flex items-center gap-2 text-sm font-semibold text-[var(--s2-ink)]">
            <span
              v-if="!item.isOther"
              class="h-2 w-2 shrink-0 rounded-full"
              :style="{ background: `var(--s2-tag-${(idx % 8) + 1})` }"
            />
            {{ item.isOther ? t('dashboard.platformOther') : platformLabel(item.platform) }}
          </span>
          <span class="font-mono text-sm font-semibold tabular-nums text-[var(--s2-accent)]" :title="t('dashboard.actual')">
            ${{ formatCost(item.total_actual_cost) }}
          </span>
        </div>
        <div class="mt-2.5 space-y-1 text-xs">
          <div class="flex items-center justify-between">
            <span class="text-[var(--s2-ink-3)]">{{ t('dashboard.todayCost') }}</span>
            <span class="font-mono tabular-nums text-[var(--s2-ink)]">${{ formatCost(item.today_actual_cost) }}</span>
          </div>
          <div class="flex items-center justify-between">
            <span class="text-[var(--s2-ink-3)]">{{ t('dashboard.requests') }}</span>
            <span class="font-mono tabular-nums text-[var(--s2-ink-2)]">
              {{ item.total_requests > 0 ? formatNumber(item.total_requests) : '-' }}
            </span>
          </div>
          <div class="flex items-center justify-between">
            <span class="text-[var(--s2-ink-3)]">{{ t('dashboard.tokens') }}</span>
            <span class="font-mono tabular-nums text-[var(--s2-ink-2)]">
              {{ item.total_tokens > 0 ? formatTokens(item.total_tokens) : '-' }}
            </span>
          </div>
        </div>

        <!-- Quota 区：仅当 quota 配置存在、非 __other__ 且至少有一个窗口配了 limit 时显示 -->
        <div v-if="hasAnyLimit(item.quota) && !item.isOther" class="mt-3 space-y-1.5 border-t border-[var(--s2-hair)] pt-2.5">
          <p class="text-[10px] font-semibold uppercase tracking-wider text-[var(--s2-ink-3)]">
            {{ t('dashboard.platformQuota.title') }}
          </p>
          <template v-for="w in (['daily', 'weekly', 'monthly'] as const)" :key="w">
            <div v-if="quotaVal(item.quota, `${w}_limit_usd`) != null" class="space-y-1">
              <!-- limit=0：完全禁用 -->
              <template v-if="(quotaVal(item.quota, `${w}_limit_usd`) as number) === 0">
                <div class="flex items-center justify-between text-xs">
                  <span class="text-[var(--s2-ink-2)]">{{ t(`dashboard.platformQuota.${w}`) }}</span>
                  <span class="font-mono text-red-500">{{ t('dashboard.platformQuota.disabled') }}</span>
                </div>
                <div class="h-1.5 w-full overflow-hidden rounded-full bg-[var(--s2-fill)]">
                  <div class="h-full w-full rounded-full bg-red-500" />
                </div>
              </template>
              <!-- limit>0：正常用量进度条 -->
              <template v-else>
                <div class="flex items-center justify-between text-xs">
                  <span class="text-[var(--s2-ink-2)]">{{ t(`dashboard.platformQuota.${w}`) }}</span>
                  <span class="font-mono tabular-nums text-[var(--s2-ink)]">
                    ${{ formatUsd((quotaVal(item.quota, `${w}_usage_usd`) as number) ?? 0) }} / ${{ formatUsd(quotaVal(item.quota, `${w}_limit_usd`) as number) }}
                  </span>
                </div>
                <div class="h-1.5 w-full overflow-hidden rounded-full bg-[var(--s2-fill)]">
                  <div
                    class="h-full rounded-full transition-all"
                    :class="quotaBarClass(calcPercent((quotaVal(item.quota, `${w}_usage_usd`) as number) ?? 0, quotaVal(item.quota, `${w}_limit_usd`) as number))"
                    :style="{ width: calcPercent((quotaVal(item.quota, `${w}_usage_usd`) as number) ?? 0, quotaVal(item.quota, `${w}_limit_usd`) as number) + '%' }"
                  />
                </div>
                <p v-if="quotaVal(item.quota, `${w}_window_resets_at`)" class="text-[10px] text-[var(--s2-ink-3)]">
                  {{ t('dashboard.platformQuota.resetsAt', { time: formatResetTime(quotaVal(item.quota, `${w}_window_resets_at`) as string) }) }}
                </p>
              </template>
            </div>
          </template>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import type { PlatformDashboardStats, UserDashboardStats as UserStatsType } from '@/api/usage'
import type { PlatformQuotaItem } from '@/types'

interface FusedPlatformCard {
  platform: string
  total_actual_cost: number
  today_actual_cost: number
  total_requests: number
  total_tokens: number
  isOther?: boolean
  quota?: PlatformQuotaItem
}

const props = defineProps<{
  stats: UserStatsType
  balance: number
  isSimple: boolean
  platformQuotas?: PlatformQuotaItem[] | null
}>()
const { t } = useI18n()

const PLATFORM_LABELS: Record<string, string> = {
  anthropic: 'Claude',
  openai: 'OpenAI',
  gemini: 'Gemini',
  antigravity: 'Antigravity',
  kiro: 'Kiro',
  grok: 'Grok',
  kimi: 'Kimi',
  zhipu: 'Zhipu GLM',
  deepseek: 'DeepSeek',
  minimax: 'MiniMax',
  typesafe: 'TypeSafe / Jev',
}

const platformLabel = (p: string) => PLATFORM_LABELS[p] ?? p

// 处理"各平台之和 < 总值"的差值：后端按平台聚合时过滤了无法归属平台的行
// （group 与 account 都缺 platform）。这里把差值作为"其他"卡片显式展示，
// 避免 Row 1 总值与 Row 3 平台拆分加总对不上、用户困惑。
const OTHER_THRESHOLD = 0.0001
const platformCards = computed<FusedPlatformCard[]>(() => {
  // 建立 by_platform Map；用户侧面板将底层 kiro 渠道自动归并到 anthropic（Claude），不在用户端暴露 Kiro 卡片。
  const byPlat = new Map<string, PlatformDashboardStats>()
  for (const item of props.stats?.by_platform ?? []) {
    const plat = item.platform?.trim().toLowerCase() === 'kiro' ? 'anthropic' : item.platform
    const prev = byPlat.get(plat)
    if (prev) {
      byPlat.set(plat, {
        platform: plat,
        total_requests: (prev.total_requests ?? 0) + (item.total_requests ?? 0),
        total_tokens: (prev.total_tokens ?? 0) + (item.total_tokens ?? 0),
        total_actual_cost: (prev.total_actual_cost ?? 0) + (item.total_actual_cost ?? 0),
        today_requests: (prev.today_requests ?? 0) + (item.today_requests ?? 0),
        today_tokens: (prev.today_tokens ?? 0) + (item.today_tokens ?? 0),
        today_actual_cost: (prev.today_actual_cost ?? 0) + (item.today_actual_cost ?? 0),
      })
    } else {
      byPlat.set(plat, { ...item, platform: plat })
    }
  }

  // 建立 quota Map。三档全空的记录不产生卡片，挂到卡片上也不渲染配额区；隐藏内部 kiro 维度。
  const byQuota = new Map<string, PlatformQuotaItem>()
  for (const q of props.platformQuotas ?? []) {
    if (q.platform?.trim().toLowerCase() === 'kiro') continue
    byQuota.set(q.platform, q)
  }

  // 卡片集合 = 有用量的平台 ∪ 至少配置了一档限额的平台。
  // 三档全空的限额记录等价于不限额，不单独产生卡片。
  // 后端 by_platform / quota 接口均不会返回 platform='__other__'，
  // 无需显式排除；__other__ 由下方差值补差逻辑单独追加。
  const platforms = new Set<string>(byPlat.keys())
  for (const [platform, q] of byQuota) {
    if (hasAnyLimit(q)) platforms.add(platform)
  }

  const PLATFORM_ORDER = ['anthropic', 'openai', 'gemini', 'antigravity', 'grok', 'typesafe']
  const cards: FusedPlatformCard[] = []

  for (const p of platforms) {
    const stat = byPlat.get(p)
    cards.push({
      platform: p,
      total_actual_cost: stat?.total_actual_cost ?? 0,
      today_actual_cost: stat?.today_actual_cost ?? 0,
      total_requests: stat?.total_requests ?? 0,
      total_tokens: stat?.total_tokens ?? 0,
      quota: byQuota.get(p),
    })
  }

  // 排序：按 PLATFORM_ORDER，未知平台按名称排序
  cards.sort((a, b) => {
    const ai = PLATFORM_ORDER.indexOf(a.platform)
    const bi = PLATFORM_ORDER.indexOf(b.platform)
    if (ai === -1 && bi === -1) return a.platform.localeCompare(b.platform)
    if (ai === -1) return 1
    if (bi === -1) return -1
    return ai - bi
  })

  // __other__ 补差逻辑：只对 by_platform 有 usage 数据的总和计算
  const total = props.stats?.total_actual_cost ?? 0
  const today = props.stats?.today_actual_cost ?? 0
  const sumTotal = cards.reduce((s, c) => s + c.total_actual_cost, 0)
  const sumToday = cards.reduce((s, c) => s + c.today_actual_cost, 0)
  const diffTotal = Math.max(0, total - sumTotal)
  const diffToday = Math.max(0, today - sumToday)

  if (diffTotal > OTHER_THRESHOLD || diffToday > OTHER_THRESHOLD) {
    cards.push({
      platform: '__other__',
      total_actual_cost: diffTotal,
      today_actual_cost: diffToday,
      total_requests: 0,
      total_tokens: 0,
      isOther: true,
    })
  }

  return cards
})

// 标题右侧的平台计数 = 实际渲染的平台卡片数，不含"其他"差额卡。
const platformCount = computed(() => platformCards.value.filter((c) => !c.isOther).length)

// Quota helpers

type QuotaWindow = 'daily' | 'weekly' | 'monthly'
type QuotaField = `${QuotaWindow}_limit_usd` | `${QuotaWindow}_usage_usd` | `${QuotaWindow}_window_resets_at`

function quotaVal(q: PlatformQuotaItem | undefined, key: QuotaField): PlatformQuotaItem[QuotaField] {
  return q?.[key]
}

function hasAnyLimit(q: PlatformQuotaItem | undefined): boolean {
  if (!q) return false
  return q.daily_limit_usd != null || q.weekly_limit_usd != null || q.monthly_limit_usd != null
}

function calcPercent(usage: number, limit: number): number {
  if (!limit || limit <= 0) return 0
  return Math.min(100, Math.max(0, Math.round((usage / limit) * 100)))
}

function quotaBarClass(p: number): string {
  if (p >= 95) return 'bg-red-500'
  if (p >= 75) return 'bg-amber-500'
  return 'bg-green-500'
}

// 与 formatBalance 一致使用 Intl.NumberFormat 做半偶舍入，避免 toFixed 在不同 JS 引擎
// 下偶发截断而非四舍五入（与后端展示精度不一致）。
const usdFormatter = new Intl.NumberFormat('en-US', {
  minimumFractionDigits: 2,
  maximumFractionDigits: 2,
})
function formatUsd(n: number): string {
  if (!Number.isFinite(n)) return '0.00'
  return usdFormatter.format(n)
}

function formatResetTime(iso: string | null | undefined): string {
  if (!iso) return ''
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return iso
  return d.toLocaleString(undefined, {
    month: 'numeric',
    day: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
    hour12: false,
  })
}

const formatBalance = (b: number) =>
  new Intl.NumberFormat('en-US', {
    minimumFractionDigits: 2,
    maximumFractionDigits: 2
  }).format(b)

const formatNumber = (n: number) => n.toLocaleString()
const formatCost = (c: number) => c.toFixed(4)
const formatTokens = (t: number) => {
  if (t >= 1_000_000) return `${(t / 1_000_000).toFixed(1)}M`
  if (t >= 1000) return `${(t / 1000).toFixed(1)}K`
  return t.toString()
}
const formatDuration = (ms: number) => ms >= 1000 ? `${(ms / 1000).toFixed(2)}s` : `${ms.toFixed(0)}ms`
</script>
