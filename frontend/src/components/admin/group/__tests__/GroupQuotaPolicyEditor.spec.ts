import { describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import GroupQuotaPolicyEditor from '../GroupQuotaPolicyEditor.vue'
import SubscriptionPlanCard from '@/components/payment/SubscriptionPlanCard.vue'
import type { SubscriptionPlan } from '@/types/payment'

vi.mock('vue-i18n', () => ({
  useI18n: () => ({
    t: (key: string) => key,
  }),
}))

vi.mock('@/stores/app', () => ({
  useAppStore: () => ({
    cachedPublicSettings: {},
  }),
}))

describe('GroupQuotaPolicyEditor', () => {
  it('computes weekly Claude raw cost exposure from sub-caps and quota weights', () => {
    const wrapper = mount(GroupQuotaPolicyEditor, {
      props: {
        platform: 'composite',
        subscriptionType: 'subscription',
        fiveHourLimit: 30,
        weeklyLimit: 200,
        quotaWeights: [
          { platform: 'anthropic', model_pattern: 'claude-opus-*', multiplier: 1.8 },
          { platform: 'anthropic', multiplier: 1.2 },
          { platform: 'openai', multiplier: 0.7 },
          { platform: 'gemini', multiplier: 0.5 },
        ],
        platformSubLimits: {
          anthropic: { five_hour_ratio: 0.4, weekly_ratio: 0.35 },
        },
      },
    })

    // 200 * 0.35 = 70 weighted USD; / 1.8 = 38.88 -> 38.9; / 1.2 = 58.33 -> 58.3; non-Claude = 65%
    const text = wrapper.text()
    expect(text).toContain('$38.9')
    expect(text).toContain('$58.3')
    expect(text).toContain('65%')
  })

  it('emits apply-all-in-one-preset when clicking the preset button', async () => {
    const wrapper = mount(GroupQuotaPolicyEditor, {
      props: {
        platform: 'composite',
        subscriptionType: 'subscription',
        fiveHourLimit: 30,
        weeklyLimit: 200,
        quotaWeights: [],
        platformSubLimits: {},
      },
    })

    const presetBtn = wrapper.find('button.btn-primary')
    await presetBtn.trigger('click')
    expect(wrapper.emitted('apply-all-in-one-preset')).toHaveLength(1)
  })
})

describe('SubscriptionPlanCard All-in-One percentage-only mode', () => {
  it('shows All-in-One badge, included provider pills, and hides raw USD limits when hide_usd_quota is enabled', () => {
    const plan: SubscriptionPlan = {
      id: 1,
      group_id: 10,
      name: 'All-in-One Pro',
      description: 'Claude + GPT + Gemini',
      price: 199,
      original_price: 299,
      currency: 'CNY',
      validity_days: 30,
      validity_unit: 'day',
      rate_multiplier: 1,
      five_hour_limit_usd: 30,
      daily_limit_usd: null,
      weekly_limit_usd: 200,
      monthly_limit_usd: null,
      hide_usd_quota: true,
      has_five_hour_limit: true,
      has_weekly_limit: true,
      features: ['Unrestricted clients'],
      group_platform: 'composite',
      included_platforms: ['anthropic', 'openai', 'gemini'],
      has_platform_sub_limits: true,
      sort_order: 1,
    }

    const wrapper = mount(SubscriptionPlanCard, {
      props: { plan },
    })

    const text = wrapper.text()
    expect(text).toContain('payment.planCard.allInOnePass')
    expect(text).toContain('payment.planCard.allInOneManagedMode')
    expect(text).toContain('Claude')
    expect(text).toContain('GPT')
    expect(text).toContain('Gemini')
    // Must not leak raw USD caps when hide_usd_quota is true
    expect(text).not.toContain('$30')
    expect(text).not.toContain('$200')
  })
})
