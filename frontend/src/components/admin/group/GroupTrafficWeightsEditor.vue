<template>
  <div
    v-if="isSupportedPlatform"
    class="rounded-xl border border-violet-200/80 bg-violet-50/40 p-3.5 dark:border-violet-800/50 dark:bg-violet-950/20"
  >
    <div class="mb-2.5 flex flex-wrap items-start justify-between gap-2">
      <div class="min-w-0 flex-1">
        <div class="flex items-center gap-2">
          <span class="inline-flex h-2 w-2 rounded-full bg-violet-500"></span>
          <label class="text-sm font-medium text-gray-800 dark:text-gray-100">
            {{ t("admin.groups.trafficWeights.title") }}
          </label>
        </div>
        <p class="mt-1 text-xs leading-relaxed text-gray-600 dark:text-dark-300">
          {{ t("admin.groups.trafficWeights.description") }}
        </p>
      </div>
      <button
        v-if="hasAnyConfiguredWeight"
        type="button"
        class="btn btn-secondary btn-sm shrink-0 text-xs"
        @click="clearWeights"
      >
        {{ t("admin.groups.trafficWeights.resetDefault") }}
      </button>
    </div>

    <!-- Quick Presets -->
    <div class="mb-3 flex flex-wrap items-center gap-1.5">
      <span class="text-[11px] text-gray-500 dark:text-dark-400">
        {{ t("admin.groups.trafficWeights.quickPresets") }}:
      </span>
      <button
        v-for="preset in presets"
        :key="preset.key"
        type="button"
        class="rounded-md border border-violet-200/80 bg-white px-2 py-0.5 text-[11px] font-medium text-violet-700 transition-colors hover:bg-violet-100/70 dark:border-violet-800/60 dark:bg-dark-900/70 dark:text-violet-300 dark:hover:bg-violet-900/40"
        @click="applyPreset(preset.weights)"
      >
        {{ preset.label }}
      </button>
    </div>

    <!-- Live Stacked Percentage Share Bar -->
    <div
      v-if="totalPositiveWeight > 0"
      class="mb-3 rounded-lg border border-violet-200/70 bg-white/85 p-2.5 dark:border-violet-800/40 dark:bg-dark-900/60"
    >
      <div class="mb-1.5 flex flex-wrap items-center justify-between gap-2 text-[11px]">
        <span class="font-medium text-gray-700 dark:text-gray-200">
          {{ t("admin.groups.trafficWeights.sharePreview") }}
        </span>
        <span class="text-gray-500 dark:text-dark-400">
          {{ shareSummaryText }}
        </span>
      </div>
      <div class="flex h-2.5 w-full overflow-hidden rounded-full bg-gray-100 dark:bg-dark-700">
        <div
          v-for="seg in activeSegments"
          :key="seg.key"
          :class="seg.barClass"
          :style="{ width: `${seg.pct}%` }"
          :title="`${seg.label}: ${seg.pct.toFixed(1)}%`"
        ></div>
      </div>
    </div>

    <!-- Per-Platform Weight Inputs -->
    <div class="space-y-2">
      <div
        v-for="item in platformRows"
        :key="item.key"
        class="grid grid-cols-12 items-center gap-2 rounded-lg border border-gray-200/70 bg-white/80 px-3 py-2 dark:border-dark-700/70 dark:bg-dark-900/50"
      >
        <div class="col-span-5 flex min-w-0 items-center gap-2">
          <span class="h-2.5 w-2.5 shrink-0 rounded-full" :class="item.dotClass"></span>
          <div class="min-w-0">
            <div class="truncate text-xs font-medium text-gray-800 dark:text-gray-200">
              {{ item.label }}
            </div>
            <div v-if="item.note" class="truncate text-[10px] text-gray-400 dark:text-dark-400">
              {{ item.note }}
            </div>
          </div>
        </div>

        <div class="col-span-4">
          <input
            :value="getWeightDisplay(item.key)"
            type="number"
            min="0"
            max="10000"
            step="any"
            :data-testid="`traffic-weight-${item.key}`"
            class="input !py-1 text-xs tabular-nums"
            :placeholder="t('admin.groups.trafficWeights.weightPlaceholder')"
            @input="setWeight(item.key, ($event.target as HTMLInputElement).value)"
          />
        </div>

        <div class="col-span-3 text-right">
          <span
            v-if="!hasAnyConfiguredWeight || totalPositiveWeight === 0"
            class="inline-block rounded bg-gray-100 px-2 py-0.5 text-[11px] text-gray-500 dark:bg-dark-800 dark:text-dark-400"
          >
            {{ t("admin.groups.trafficWeights.defaultLoadShare") }}
          </span>
          <span
            v-else-if="getNumericWeight(item.key) > 0"
            class="inline-block rounded bg-violet-100 px-2 py-0.5 text-[11px] font-semibold tabular-nums text-violet-800 dark:bg-violet-900/40 dark:text-violet-300"
          >
            {{ getSharePct(item.key).toFixed(1) }}%
          </span>
          <span
            v-else
            class="inline-block rounded bg-amber-100 px-2 py-0.5 text-[11px] font-medium text-amber-800 dark:bg-amber-900/30 dark:text-amber-300"
          >
            {{ t("admin.groups.trafficWeights.standbyOnly") }}
          </span>
        </div>
      </div>
    </div>

    <!-- Affinity & Cache Isolation Notice -->
    <p class="mt-2.5 text-[11px] leading-relaxed text-violet-800/85 dark:text-violet-300/80">
      {{ t("admin.groups.trafficWeights.affinityNotice") }}
    </p>
  </div>
</template>

<script setup lang="ts">
import { computed } from "vue";
import { useI18n } from "vue-i18n";
import type { GroupPlatform, PlatformTrafficWeights } from "@/types";

const props = defineProps<{
  platform: GroupPlatform;
  modelValue?: PlatformTrafficWeights | null;
}>();

const emit = defineEmits<{
  "update:modelValue": [value: PlatformTrafficWeights];
}>();

const { t } = useI18n();

const isSupportedPlatform = computed(
  () => props.platform === "anthropic" || props.platform === "composite",
);

interface PlatformRowDef {
  key: string;
  label: string;
  note?: string;
  dotClass: string;
  barClass: string;
}

const platformRows = computed<PlatformRowDef[]>(() => {
  if (props.platform === "anthropic") {
    return [
      {
        key: "anthropic",
        label: "Claude (Anthropic)",
        dotClass: "bg-orange-500",
        barClass: "bg-orange-500",
      },
      {
        key: "kiro",
        label: "Kiro (AWS / Claude)",
        note: t("admin.groups.trafficWeights.mixedSchedulingNote"),
        dotClass: "bg-violet-500",
        barClass: "bg-violet-500",
      },
      {
        key: "antigravity",
        label: "Antigravity",
        note: t("admin.groups.trafficWeights.mixedSchedulingNote"),
        dotClass: "bg-indigo-500",
        barClass: "bg-indigo-500",
      },
    ];
  }
  return [
    {
      key: "anthropic",
      label: "Claude (Anthropic)",
      dotClass: "bg-orange-500",
      barClass: "bg-orange-500",
    },
    {
      key: "kiro",
      label: "Kiro (AWS / Claude)",
      dotClass: "bg-violet-500",
      barClass: "bg-violet-500",
    },
    {
      key: "antigravity",
      label: "Antigravity",
      dotClass: "bg-indigo-500",
      barClass: "bg-indigo-500",
    },
    {
      key: "openai",
      label: "GPT (OpenAI)",
      dotClass: "bg-emerald-500",
      barClass: "bg-emerald-500",
    },
    {
      key: "gemini",
      label: "Gemini (Google)",
      dotClass: "bg-blue-500",
      barClass: "bg-blue-500",
    },
  ];
});

const presets = computed(() => [
  {
    key: "70-30",
    label: "Claude 70% : Kiro 30%",
    weights: { anthropic: 70, kiro: 30 } as PlatformTrafficWeights,
  },
  {
    key: "50-50",
    label: "Claude 50% : Kiro 50%",
    weights: { anthropic: 50, kiro: 50 } as PlatformTrafficWeights,
  },
  {
    key: "30-70",
    label: "Claude 30% : Kiro 70%",
    weights: { anthropic: 30, kiro: 70 } as PlatformTrafficWeights,
  },
  {
    key: "100-0",
    label: t("admin.groups.trafficWeights.presetKiroStandby"),
    weights: { anthropic: 100, kiro: 0 } as PlatformTrafficWeights,
  },
]);

const weightsMap = computed<PlatformTrafficWeights>(() => props.modelValue || {});

const hasAnyConfiguredWeight = computed(
  () => Object.keys(weightsMap.value).length > 0,
);

function getWeightDisplay(platformKey: string): string | number {
  const val = weightsMap.value[platformKey];
  if (val === undefined || val === null || Number.isNaN(val)) {
    return "";
  }
  return val;
}

function getNumericWeight(platformKey: string): number {
  const val = weightsMap.value[platformKey];
  if (typeof val !== "number" || !Number.isFinite(val) || val < 0) {
    return 0;
  }
  return val;
}

const totalPositiveWeight = computed(() => {
  let sum = 0;
  for (const row of platformRows.value) {
    const w = getNumericWeight(row.key);
    if (w > 0) sum += w;
  }
  return sum;
});

function getSharePct(platformKey: string): number {
  if (totalPositiveWeight.value <= 0) return 0;
  return (getNumericWeight(platformKey) / totalPositiveWeight.value) * 100;
}

const activeSegments = computed(() =>
  platformRows.value
    .map((row) => ({
      ...row,
      pct: getSharePct(row.key),
    }))
    .filter((seg) => seg.pct > 0),
);

const shareSummaryText = computed(() =>
  activeSegments.value
    .map((seg) => `${seg.label.split(" ")[0]} ${seg.pct.toFixed(1)}%`)
    .join(" · "),
);

function setWeight(platformKey: string, raw: string) {
  const trimmed = raw.trim();
  const next: PlatformTrafficWeights = { ...weightsMap.value };
  if (trimmed === "") {
    delete next[platformKey];
  } else {
    const num = Number(trimmed);
    if (Number.isFinite(num) && num >= 0) {
      next[platformKey] = Math.min(10000, Number(num.toFixed(4)));
    }
  }
  emit("update:modelValue", next);
}

function applyPreset(presetWeights: PlatformTrafficWeights) {
  emit("update:modelValue", { ...presetWeights });
}

function clearWeights() {
  emit("update:modelValue", {});
}
</script>
