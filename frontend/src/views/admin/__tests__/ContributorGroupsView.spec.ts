import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'

import ContributorGroupsView from '../ContributorGroupsView.vue'

const { list, detail, showError } = vi.hoisted(() => ({ list: vi.fn(), detail: vi.fn(), showError: vi.fn() }))

vi.mock('@/api/contributorGroups', () => ({
  adminContributorGroupsAPI: {
    list, detail,
    review: vi.fn(), suspend: vi.fn(), reviewResource: vi.fn(), disableResource: vi.fn(),
    showSecret: vi.fn(), revenue: vi.fn(), reverseRevenue: vi.fn(),
  },
}))
vi.mock('@/stores', () => ({ useAppStore: () => ({ showError, showSuccess: vi.fn() }) }))
vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return { ...actual, useI18n: () => ({ t: (key: string) => key }) }
})

describe('Admin ContributorGroupsView', () => {
  beforeEach(() => {
    list.mockResolvedValue([{ id: 7, group_id: 70, creator_user_id: 11, review_mode: 'always_review', review_status: 'pending', rebate_rate_percent: 90 }])
    detail.mockResolvedValue({
      group: { id: 7, group_id: 70, creator_user_id: 11, review_mode: 'always_review', review_status: 'pending', rebate_rate_percent: 90, approved_rate_multiplier: 1 },
      members: [],
      resources: [{ id: 31, group_id: 70, account_id: 8, owner_user_id: 11, review_status: 'pending', resource_version: 1, submitted_at: '', account: { id: 8, name: 'pending-resource', platform: 'openai', type: 'api_key', credentials: { api_key: '********' } } }],
    })
  })

  it('shows pending groups and resource review actions', async () => {
    const wrapper = mount(ContributorGroupsView, { global: { stubs: { AppLayout: { template: '<div><slot /></div>' }, BaseDialog: true, Icon: true } } })
    await flushPromises()
    expect(wrapper.text()).toContain('pending-resource')
    expect(wrapper.text()).toContain('pending')
    expect(wrapper.text()).toContain('adminContributorGroups.approve')
    expect(detail).toHaveBeenCalledWith(7)
  })
})
