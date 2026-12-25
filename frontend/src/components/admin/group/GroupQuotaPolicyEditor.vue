<template>
  <div class="space-y-4">
    <!-- One-click All-in-One Anti-Loss Preset Banner (Composite + Subscription) -->
    <div
      v-if="isCompositeSubscription"
      class="rounded-xl border border-amber-200/90 bg-amber-50/70 p-3.5 dark:border-amber-800/60 dark:bg-amber-950/25"
    >
      <div class="flex flex-wrap items-start justify-between gap-3">
        <div class="min-w-0 flex-1">
          <div class="flex items-center gap-2">
            <span class="inline-flex h-2 w-2 rounded-full bg-amber-500"></span>
            <h4 class="text-xs font-semibold text-amber-900 dark:text-amber-200">
              {{ t("admin.groups.quotaPolicy.presetTitle") }}
            </h4>
          </div>
          <p class="mt-1 text-xs leading-relaxed text-amber-800/85 dark:text-amber-300/80">
            {{ t("admin.groups.quotaPolicy.presetDesc") }}
          </p>
        </div>
        <button
          type="button"
          class="btn btn-primary btn-sm shrink-0"
          @click="emit('apply-all-in-one-preset')"
        >
          {{ t("admin.groups.quotaPolicy.applyPresetBtn") }}
        </button>
      </div>

      <!-- Live Anti-Loss Exposure Calculator (Admin only) -->
      <div
        v-if="weeklyLimit && weeklyLimit > 0"
        class="mt-3 grid grid-cols-1 gap-2 rounded-lg border border-amber-200/70 bg-white/80 p-2.5 text-[11px] dark:border-amber-800/40 dark:bg-dark-900/60 sm:grid-cols-3"
      >
        <div>
          <div class="text-gray-500 dark:text-dark-400">
            {{ t("admin.groups.quotaPolicy.calcClaudeOpusMax") }}
          </div>
          <div class="mt-0.5 font-semibold tabular-nums text-amber-800 dark:text-amber-200">
            ${{ claudeOpusWeeklyExposure.toFixed(1) }} / {{ t("admin.groups.quotaPolicy.perWeek") }}
          </div>
        </div>
        <div>
          <div class="text-gray-500 dark:text-dark-400">
            {{ t("admin.groups.quotaPolicy.calcClaudeSonnetMax") }}
          </div>
          <div class="mt-0.5 font-semibold tabular-nums text-amber-800 dark:text-amber-200">
            ${{ claudeSonnetWeeklyExposure.toFixed(1) }} / {{ t("admin.groups.quotaPolicy.perWeek") }}
          </div>
        </div>
        <div>
          <div class="text-gray-500 dark:text-dark-400">
            {{ t("admin.groups.quotaPolicy.calcGptGeminiShare") }}
          </div>
          <div class="mt-0.5 font-semibold tabular-nums text-emerald-700 dark:text-emerald-300">
            {{ nonClaudeSharePct }}% ({{ t("admin.groups.quotaPolicy.lowRiskOffload") }})
          </div>
        </div>
      </div>
    </div>

    <!-- Differentiated Consumption Weights -->
    <div class="rounded-xl border border-gray-200/80 bg-gray-50/60 p-3.5 dark:border-dark-700 dark:bg-dark-800/40">
      <div class="mb-2.5 flex items-start justify-between gap-3">
        <div>
          <label class="text-sm font-medium text-gray-800 dark:text-gray-200">
            {{ t("admin.groups.quotaPolicy.weightsTitle") }}
          </label>
          <p class="mt-0.5 text-xs text-gray-500 dark:text-dark-400">
            {{ t("admin.groups.quotaPolicy.weightsHint") }}
          </p>
        </div>
        <button
          type="button"
          class="btn btn-secondary btn-sm shrink-0"
          @click="addWeightRow"
        >
          + {{ t("admin.groups.quotaPolicy.addWeight") }}
        </button>
      </div>

      <div v-if="weights.length === 0" class="rounded-lg border border-dashed border-gray-200 px-3 py-2.5 text-xs text-gray-400 dark:border-dark-700 dark:text-dark-400">
        {{ t("admin.groups.quotaPolicy.weightsEmpty") }}
      </div>

      <div v-else class="space-y-2">
        <div
          v-for="(row, idx) in weights"
          :key="idx"
          class="grid grid-cols-12 items-center gap-2"
        >
          <select
            :value="row.platform || ''"
            class="input col-span-4 !py-1.5 text-xs"
            @change="updateWeightField(idx, 'platform', ($event.target as HTMLSelectElement).value)"
          >
            <option value="">{{ t("admin.groups.quotaPolicy.anyPlatform") }}</option>
            <option value="anthropic">Claude (anthropic)</option>
            <option value="kiro">Kiro (kiro)</option>
            <option value="openai">GPT (openai)</option>
            <option value="gemini">Gemini (gemini)</option>
            <option value="antigravity">Antigravity</option>
          </select>
          <input
            :value="row.model_pattern || ''"
            type="text"
            class="input col-span-5 !py-1.5 text-xs font-mono"
            :placeholder="t('admin.groups.quotaPolicy.modelPatternPlaceholder')"
            @input="updateWeightField(idx, 'model_pattern', ($event.target as HTMLInputElement).value)"
          />
          <div class="relative col-span-2">
            <input
              :value="row.multiplier"
              type="number"
              step="any"
              min="0.05"
              max="100"
              class="input !py-1.5 !pr-5 text-xs tabular-nums"
              @input="updateWeightMultiplier(idx, ($event.target as HTMLInputElement).value)"
            />
            <span class="pointer-events-none absolute right-2 top-1/2 -translate-y-1/2 text-[11px] text-gray-400">×</span>
          </div>
          <button
            type="button"
            class="col-span-1 flex h-8 w-8 items-center justify-center rounded-lg text-gray-400 hover:bg-red-50 hover:text-red-600 dark:hover:bg-red-900/20 dark:hover:text-red-400"
            :title="t('common.delete')"
            @click="removeWeightRow(idx)"
          >
            ×
          </button>
        </div>
      </div>
    </div>

    <!-- Per-Platform Sub-Cap Guardrails (Composite + Subscription) -->
    <div
      v-if="isCompositeSubscription"
      class="rounded-xl border border-gray-200/80 bg-gray-50/60 p-3.5 dark:border-dark-700 dark:bg-dark-800/40"
    >
      <div class="mb-2.5">
        <label class="text-sm font-medium text-gray-800 dark:text-gray-200">
          {{ t("admin.groups.quotaPolicy.subLimitsTitle") }}
        </label>
        <p class="mt-0.5 text-xs text-gray-500 dark:text-dark-400">
          {{ t("admin.groups.quotaPolicy.subLimitsHint") }}
        </p>
      </div>

      <div class="space-y-2">
        <div
          v-for="fam in corePlatforms"
          :key="fam.key"
          class="grid grid-cols-12 items-center gap-2 rounded-lg border border-gray-200/70 bg-white/75 px-3 py-2 dark:border-dark-700/70 dark:bg-dark-900/50"
        >
          <div class="col-span-4 flex items-center gap-2">
            <span class="h-2 w-2 rounded-full" :class="fam.dotClass"></span>
            <span class="text-xs font-medium text-gray-800 dark:text-gray-200">{{ fam.label }}</span>
          </div>
          <div class="col-span-4">
            <div class="text-[10px] text-gray-400 dark:text-dark-400">
              {{ t("admin.groups.quotaPolicy.fiveHourShareCap") }}
            </div>
            <div class="relative mt-0.5">
              <input
                :value="getSubLimitPct(fam.key, 'five_hour_ratio')"
                type="number"
                step="any"
                min="0"
                max="100"
                class="input !py-1 !pr-6 text-xs tabular-nums"
                :placeholder="t('admin.groups.subscription.noLimit')"
                @input="setSubLimitPct(fam.key, 'five_hour_ratio', ($event.target as HTMLInputElement).value)"
              />
              <span class="pointer-events-none absolute right-2 top-1/2 -translate-y-1/2 text-[11px] text-gray-400">%</span>
            </div>
          </div>
          <div class="col-span-4">
            <div class="text-[10px] text-gray-400 dark:text-dark-400">
              {{ t("admin.groups.quotaPolicy.weeklyShareCap") }}
            </div>
            <div class="relative mt-0.5">
              <input
                :value="getSubLimitPct(fam.key, 'weekly_ratio')"
                type="number"
                step="any"
                min="0"
                max="100"
                class="input !py-1 !pr-6 text-xs tabular-nums"
                :placeholder="t('admin.groups.subscription.noLimit')"
                @input="setSubLimitPct(fam.key, 'weekly_ratio', ($event.target as HTMLInputElement).value)"
              />
              <span class="pointer-events-none absolute right-2 top-1/2 -translate-y-1/2 text-[11px] text-gray-400">%</span>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from "vue";
import { useI18n } from "vue-i18n";
import type {
  GroupPlatform,
  GroupPlatformSubLimit,
  GroupPlatformSubLimits,
  GroupQuotaWeight,
  SubscriptionType,
} from "@/types";

const props = defineProps<{
  platform: GroupPlatform;
  subscriptionType: SubscriptionType;
  fiveHourLimit?: number | null;
  weeklyLimit?: number | null;
  quotaWeights: GroupQuotaWeight[];
  platformSubLimits: GroupPlatformSubLimits;
}>();

const emit = defineEmits<{
  "update:quotaWeights": [value: GroupQuotaWeight[]];
  "update:platformSubLimits": [value: GroupPlatformSubLimits];
  "apply-all-in-one-preset": [];
}>();

const { t } = useI18n();

const isCompositeSubscription = computed(
  () => props.platform === "composite" && props.subscriptionType === "subscription",
);

const weights = computed(() => props.quotaWeights || []);

const corePlatforms = [
  { key: "anthropic", label: "Claude (Anthropic)", dotClass: "bg-orange-500" },
  { key: "kiro", label: "Kiro (AWS / Claude)", dotClass: "bg-violet-500" },
  { key: "openai", label: "GPT (OpenAI)", dotClass: "bg-emerald-500" },
  { key: "gemini", label: "Gemini (Google)", dotClass: "bg-blue-500" },
];

const addWeightRow = () => {
  emit("update:quotaWeights", [
    ...weights.value,
    { platform: "", model_pattern: "", multiplier: 1.0 },
  ]);
};

const removeWeightRow = (idx: number) => {
  const next = weights.value.filter((_, i) => i !== idx);
  emit("update:quotaWeights", next);
};

const updateWeightField = (
  idx: number,
  field: "platform" | "model_pattern",
  value: string,
) => {
  const next = weights.value.map((row, i) =>
    i === idx ? { ...row, [field]: value } : row,
  );
  emit("update:quotaWeights", next);
};

const updateWeightMultiplier = (idx: number, raw: string) => {
  const num = Number(raw);
  const next = weights.value.map((row, i) =>
    i === idx ? { ...row, multiplier: Number.isFinite(num) ? num : 1.0 } : row,
  );
  emit("update:quotaWeights", next);
};

const getSubLimitPct = (
  family: string,
  field: keyof GroupPlatformSubLimit,
): string | number => {
  const ratio = props.platformSubLimits?.[family]?.[field];
  if (!ratio || ratio <= 0) return "";
  return Math.round(ratio * 100);
};

const setSubLimitPct = (
  family: string,
  field: keyof GroupPlatformSubLimit,
  raw: string,
) => {
  const trimmed = raw.trim();
  const next: GroupPlatformSubLimits = { ...(props.platformSubLimits || {}) };
  const current: GroupPlatformSubLimit = { ...(next[family] || {}) };
  if (trimmed === "") {
    delete current[field];
  } else {
    const pct = Math.max(0, Math.min(100, Number(trimmed)));
    if (!Number.isFinite(pct) || pct <= 0) {
      delete current[field];
    } else {
      current[field] = Number((pct / 100).toFixed(4));
    }
  }
  if (
    !current.five_hour_ratio &&
    !current.daily_ratio &&
    !current.weekly_ratio &&
    !current.monthly_ratio
  ) {
    delete next[family];
  } else {
    next[family] = current;
  }
  emit("update:platformSubLimits", next);
};

function findWeightForModel(platform: string, model: string): number {
  let bestTier = -1;
  let bestPrefixLen = -1;
  let bestMult = 1.0;
  for (const w of weights.value) {
    if (!w.multiplier || w.multiplier <= 0) continue;
    const rp = (w.platform || "").trim().toLowerCase();
    const rm = (w.model_pattern || "").trim().toLowerCase();
    if (rp && rp !== platform) continue;
    let tier = -1;
    let prefixLen = 0;
    if (!rm && rp) {
      tier = 0;
    } else if (rm === model) {
      tier = rp ? 4 : 3;
      prefixLen = rm.length;
    } else if (rm.endsWith("*")) {
      const pfx = rm.slice(0, -1);
      if (model.startsWith(pfx)) {
        tier = rp ? 2 : 1;
        prefixLen = pfx.length;
      }
    }
    if (tier > bestTier || (tier === bestTier && prefixLen > bestPrefixLen)) {
      bestTier = tier;
      bestPrefixLen = prefixLen;
      bestMult = w.multiplier;
    }
  }
  return bestMult;
}

const claudeWeeklyRatio = computed(() => {
  const ratio = props.platformSubLimits?.anthropic?.weekly_ratio;
  return ratio && ratio > 0 ? ratio : 1.0;
});

const claudeOpusWeeklyExposure = computed(() => {
  const weekly = props.weeklyLimit || 0;
  const weight = findWeightForModel("anthropic", "claude-opus-4-6");
  return (weekly * claudeWeeklyRatio.value) / Math.max(weight, 0.01);
});

const claudeSonnetWeeklyExposure = computed(() => {
  const weekly = props.weeklyLimit || 0;
  const weight = findWeightForModel("anthropic", "claude-sonnet-4-6");
  return (weekly * claudeWeeklyRatio.value) / Math.max(weight, 0.01);
});

const nonClaudeSharePct = computed(() => {
  return Math.max(0, Math.round((1 - claudeWeeklyRatio.value) * 100));
});
</script>
