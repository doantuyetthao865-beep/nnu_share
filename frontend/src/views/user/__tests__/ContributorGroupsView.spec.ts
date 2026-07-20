import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'

import ContributorGroupsView from '../ContributorGroupsView.vue'

const { list, detail, revenue, showError } = vi.hoisted(() => ({
  list: vi.fn(), detail: vi.fn(), revenue: vi.fn(), showError: vi.fn(),
}))

vi.mock('@/api/contributorGroups', () => ({
  default: {
    list, detail, revenue,
    create: vi.fn(), submit: vi.fn(), invite: vi.fn(), createResource: vi.fn(),
    showSecret: vi.fn(), disableResource: vi.fn(),
  },
  adminContributorGroupsAPI: {},
}))
vi.mock('@/stores', () => ({
  useAppStore: () => ({ showError, showSuccess: vi.fn() }),
  useAuthStore: () => ({ user: { id: 11 } }),
}))
vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return { ...actual, useI18n: () => ({ t: (key: string) => key }) }
})

describe('ContributorGroupsView', () => {
  beforeEach(() => {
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
})
