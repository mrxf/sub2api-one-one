import { describe, expect, it } from "vitest";
import {
  defaultKiroBillingEstimationConfig,
  normalizeKiroBillingEstimationConfig,
} from "@/api/admin/settings";

describe("KiroBillingEstimationConfig helpers", () => {
  it("returns spec defaults when input is undefined or null", () => {
    const def = normalizeKiroBillingEstimationConfig(null);
    expect(def.schema_version).toBe(3);
    expect(def.enabled).toBe(true);
    expect(def.min_inversion_input_tokens).toBe(10000);
    expect(def.max_cache_hit_ratio).toBe(0.85);
    expect(def.fallback_cache_ratio).toBe(0);
    expect(def.tokenizer_scale_factor).toBe(1);
    expect(def.session_companion_cache).toBe(true);
    expect(def.cost_accounting).toEqual({
      package_cost_rmb: 130,
      package_credits: 10000,
      risk_loss_rate: 0.15,
      min_usd_quota_per_credit: 0.06,
      max_usd_quota_per_credit: 0.12,
    });
    expect(def.short_multi_turn_strategy).toBe("prefix_overlap");
    expect(def.model_coefficients).toHaveLength(6);
    expect(def.model_coefficients[0]).toEqual({
      pattern: "claude-opus-5-[56]*",
      k_miss: 12.28,
      k_cache: 3.325,
      k_out: 221.07,
    });
    expect(def.model_coefficients[2]).toEqual({
      pattern: "claude-opus-4-[78]*",
      k_miss: 6.965,
      k_cache: 3.685,
      k_out: 247.0,
    });
  });

  it("clamps out-of-range ratios, enforces ceiling >= floor, and preserves valid custom model coefficients", () => {
    const normalized = normalizeKiroBillingEstimationConfig({
      enabled: false,
      min_inversion_input_tokens: 8500.9,
      max_cache_hit_ratio: 1.5,
      fallback_cache_ratio: 1.5,
      tokenizer_scale_factor: 1.08,
      short_multi_turn_strategy: "prefix_overlap",
      allow_unmapped_prefix_hit: false,
      session_companion_cache: false,
      cost_accounting: {
        package_cost_rmb: 120,
        package_credits: 10000,
        risk_loss_rate: 1.2,
        min_usd_quota_per_credit: 0.10,
        max_usd_quota_per_credit: 0.05,
      },
      model_coefficients: [
        { pattern: "  claude-opus-5*  ", k_miss: 20.5, k_cache: 5.5, k_out: 600 },
      ],
    });

    expect(normalized.schema_version).toBe(3);
    expect(normalized.enabled).toBe(false);
    expect(normalized.min_inversion_input_tokens).toBe(8500);
    expect(normalized.max_cache_hit_ratio).toBe(1);
    expect(normalized.fallback_cache_ratio).toBe(1);
    expect(normalized.tokenizer_scale_factor).toBe(1.08);
    expect(normalized.short_multi_turn_strategy).toBe("prefix_overlap");
    expect(normalized.allow_unmapped_prefix_hit).toBe(false);
    expect(normalized.session_companion_cache).toBe(false);
    expect(normalized.cost_accounting.risk_loss_rate).toBe(0.999);
    expect(normalized.cost_accounting.min_usd_quota_per_credit).toBe(0.10);
    expect(normalized.cost_accounting.max_usd_quota_per_credit).toBe(0.10);
    expect(normalized.model_coefficients).toEqual([
      { pattern: "claude-opus-5*", k_miss: 20.5, k_cache: 5.5, k_out: 600 },
    ]);
    expect(defaultKiroBillingEstimationConfig().model_coefficients).toHaveLength(6);
  });
});
