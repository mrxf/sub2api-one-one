import { describe, expect, it } from "vitest";
import { mount } from "@vue/test-utils";
import { createI18n } from "vue-i18n";
import GroupTrafficWeightsEditor from "../GroupTrafficWeightsEditor.vue";

const i18n = createI18n({
  legacy: false,
  locale: "zh",
  messages: {
    zh: {
      admin: {
        groups: {
          trafficWeights: {
            title: "多来源流量占用比例",
            description: "配置不同来源占比",
            quickPresets: "快捷比例",
            presetKiroStandby: "Claude 主力 · Kiro 仅兜底",
            resetDefault: "恢复默认",
            sharePreview: "目标占比",
            weightPlaceholder: "未配置",
            defaultLoadShare: "默认负载调度",
            standbyOnly: "0% (仅兜底)",
            mixedSchedulingNote: "需混合调度",
            affinityNotice: "同对话亲和锁定",
          },
        },
      },
    },
  },
});

describe("GroupTrafficWeightsEditor", () => {
  it("renders anthropic + kiro + antigravity rows for anthropic groups and computes live 70/30 share", async () => {
    const wrapper = mount(GroupTrafficWeightsEditor, {
      props: {
        platform: "anthropic",
        modelValue: { anthropic: 70, kiro: 30 },
      },
      global: {
        plugins: [i18n],
      },
    });

    expect(wrapper.text()).toContain("Claude (Anthropic)");
    expect(wrapper.text()).toContain("Kiro (AWS / Claude)");
    expect(wrapper.text()).toContain("70.0%");
    expect(wrapper.text()).toContain("30.0%");
    expect(wrapper.text()).toContain("0% (仅兜底)");

    const kiroInput = wrapper.get('[data-testid="traffic-weight-kiro"]');
    await kiroInput.setValue("50");

    const emitted = wrapper.emitted("update:modelValue");
    expect(emitted).toBeTruthy();
    expect(emitted![emitted!.length - 1][0]).toEqual({
      anthropic: 70,
      kiro: 50,
    });
  });

  it("hides itself for non-mixed single-provider groups like openai", () => {
    const wrapper = mount(GroupTrafficWeightsEditor, {
      props: {
        platform: "openai",
        modelValue: {},
      },
      global: {
        plugins: [i18n],
      },
    });

    expect(wrapper.html()).toBe("<!--v-if-->");
  });
});
