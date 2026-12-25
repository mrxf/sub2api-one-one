import { mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import GroupSelector from '../GroupSelector.vue'

const authState = { isSimpleMode: false }

vi.mock('@/stores', () => ({ useAuthStore: () => authState }))
vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return { ...actual, useI18n: () => ({ t: (key: string) => key }) }
})

const groups = [
  { id: 1, name: 'Basic', platform: 'anthropic', status: 'active' },
  { id: 2, name: 'Composite', platform: 'composite', status: 'active' }
] as any

const mountSelector = (modelValue: number[] = []) => mount(GroupSelector, {
  props: { modelValue, groups },
  global: { stubs: { GroupBadge: { props: ['name'], template: '<span>{{ name }}</span>' }, Icon: true } }
})

describe('GroupSelector simple-mode binding policy', () => {
  beforeEach(() => { authState.isSimpleMode = false })

  it('hides composite groups in simple mode and preserves basic groups', () => {
    authState.isSimpleMode = true
    const wrapper = mountSelector()
    expect(wrapper.text()).toContain('Basic')
    expect(wrapper.text()).not.toContain('Composite')
  })

  it('keeps composite groups available in advanced mode', () => {
    const wrapper = mountSelector()
    expect(wrapper.text()).toContain('Composite')
  })

  it('cleans hidden historical composite IDs while preserving visible selections', () => {
    authState.isSimpleMode = true
    const wrapper = mountSelector([1, 2])
    expect(wrapper.emitted('update:modelValue')).toEqual([[[1]]])
  })

  it('shows composite groups by default for Kiro and reveals single-platform Anthropic groups when mixedScheduling is enabled', () => {
    const kiroGroups = [
      { id: 1, name: 'AnthropicOnly', platform: 'anthropic', status: 'active' },
      { id: 2, name: 'CompositePro', platform: 'composite', status: 'active' },
      { id: 3, name: 'KiroPool', platform: 'kiro', status: 'active' }
    ] as any

    const withoutMixed = mount(GroupSelector, {
      props: { modelValue: [], groups: kiroGroups, platform: 'kiro', mixedScheduling: false },
      global: { stubs: { GroupBadge: { props: ['name'], template: '<span>{{ name }}</span>' }, Icon: true } }
    })
    expect(withoutMixed.text()).toContain('CompositePro')
    expect(withoutMixed.text()).toContain('KiroPool')
    expect(withoutMixed.text()).not.toContain('AnthropicOnly')

    const withMixed = mount(GroupSelector, {
      props: { modelValue: [], groups: kiroGroups, platform: 'kiro', mixedScheduling: true },
      global: { stubs: { GroupBadge: { props: ['name'], template: '<span>{{ name }}</span>' }, Icon: true } }
    })
    expect(withMixed.text()).toContain('CompositePro')
    expect(withMixed.text()).toContain('KiroPool')
    expect(withMixed.text()).toContain('AnthropicOnly')
  })
})
