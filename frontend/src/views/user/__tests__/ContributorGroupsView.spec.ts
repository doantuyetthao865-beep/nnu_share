import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'

import ContributorGroupsView from '../ContributorGroupsView.vue'

const { list, detail, revenue, createResource, showError, showSuccess } = vi.hoisted(() => ({
  list: vi.fn(), detail: vi.fn(), revenue: vi.fn(), createResource: vi.fn(), showError: vi.fn(), showSuccess: vi.fn(),
}))

vi.mock('@/api/contributorGroups', () => ({
  default: {
    list, detail, revenue,
    create: vi.fn(), submit: vi.fn(), invite: vi.fn(), createResource,
    showSecret: vi.fn(), disableResource: vi.fn(),
  },
  adminContributorGroupsAPI: {},
}))
vi.mock('@/stores', () => ({
  useAppStore: () => ({ showError, showSuccess }),
  useAuthStore: () => ({ user: { id: 11 } }),
}))
vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return { ...actual, useI18n: () => ({ t: (key: string) => key }) }
})

describe('ContributorGroupsView', () => {
  beforeEach(() => {
	createResource.mockReset()
	createResource.mockResolvedValue({ id: 31 })
	showError.mockReset()
	showSuccess.mockReset()
    list.mockResolvedValue([{ id: 7, group_id: 70, creator_user_id: 11, review_mode: 'trusted_after_approval', review_status: 'approved', rebate_rate_percent: 90 }])
    detail.mockResolvedValue({
      group: { id: 7, group_id: 70, creator_user_id: 11, review_mode: 'trusted_after_approval', review_status: 'approved', rebate_rate_percent: 90 },
      members: [{ id: 1, group_id: 70, user_id: 11, role: 'owner', status: 'active' }],
      resources: [{ id: 31, group_id: 70, account_id: 8, owner_user_id: 11, review_status: 'approved', resource_version: 1, submitted_at: '', account: { id: 8, name: 'shared-openai', platform: 'openai', type: 'api_key', credentials: { api_key: '********' } } }],
    })
    revenue.mockResolvedValue({ items: [], total: 0, total_gross: 0, total_rebate: 0, open_debt: 0 })
  })

  it('renders approved resources without exposing plaintext credentials', async () => {
    const wrapper = mount(ContributorGroupsView, { global: { stubs: { AppLayout: { template: '<div><slot /></div>' }, BaseDialog: true, Icon: true } } })
    await flushPromises()
    expect(wrapper.text()).toContain('shared-openai')
    expect(wrapper.text()).toContain('approved')
    expect(wrapper.text()).not.toContain('sk-secret')
    expect(detail).toHaveBeenCalledWith(7)
  })

  it('submits an upstream channel with explicit URL and API key fields', async () => {
    const wrapper = mount(ContributorGroupsView, { global: { stubs: { AppLayout: { template: '<div><slot /></div>' }, BaseDialog: true, Icon: true } } })
    await flushPromises()

    await wrapper.get('[data-testid="contributor-resource-name"]').setValue('shared upstream')
    await wrapper.get('[data-testid="contributor-channel-url"]').setValue('https://upstream.example/v1')
    await wrapper.get('[data-testid="contributor-channel-key"]').setValue('sk-secret')
    await wrapper.get('[data-testid="contributor-channel-form"]').trigger('submit')
    await flushPromises()

    expect(createResource).toHaveBeenCalledWith(7, {
      name: 'shared upstream',
      platform: 'openai',
      type: 'apikey',
      credentials: {
        base_url: 'https://upstream.example/v1',
        api_key: 'sk-secret',
      },
    })
  })

  it('imports account JSON through the ordinary-user resource endpoint', async () => {
    const wrapper = mount(ContributorGroupsView, { global: { stubs: { AppLayout: { template: '<div><slot /></div>' }, BaseDialog: true, Icon: true } } })
    await flushPromises()

    await wrapper.get('[data-testid="resource-mode-account"]').trigger('click')
    await wrapper.get('[data-testid="contributor-account-json"]').setValue(JSON.stringify({ accounts: [
      { name: 'oauth account', platform: 'openai', type: 'oauth', credentials: { refresh_token: 'rt-test' } },
      { name: 'api account', platform: 'anthropic', type: 'api_key', credentials: { api_key: 'sk-test' } },
    ] }))
    await wrapper.get('[data-testid="contributor-account-form"]').trigger('submit')
    await flushPromises()

    expect(createResource).toHaveBeenNthCalledWith(1, 7, {
      name: 'oauth account', platform: 'openai', type: 'oauth', credentials: { refresh_token: 'rt-test' }, extra: undefined,
    })
    expect(createResource).toHaveBeenNthCalledWith(2, 7, {
      name: 'api account', platform: 'anthropic', type: 'apikey', credentials: { api_key: 'sk-test' }, extra: undefined,
    })
  })
})
