import { beforeEach, describe, expect, it, vi } from 'vitest'

const { get, post, put, del } = vi.hoisted(() => ({
  get: vi.fn(),
  post: vi.fn(),
  put: vi.fn(),
  del: vi.fn(),
}))

vi.mock('@/api/client', () => ({ apiClient: { get, post, put, delete: del } }))

import contributorGroupsAPI, { adminContributorGroupsAPI } from '@/api/contributorGroups'

describe('contributor group APIs', () => {
  beforeEach(() => {
    get.mockReset(); post.mockReset(); put.mockReset(); del.mockReset()
    get.mockResolvedValue({ data: { items: [] } })
    post.mockResolvedValue({ data: {} })
    put.mockResolvedValue({ data: {} })
    del.mockResolvedValue({ data: {} })
  })

  it('uses user group and resource paths with the expected payloads', async () => {
    await contributorGroupsAPI.createResource(7, {
      name: 'shared api', platform: 'openai', type: 'api_key', credentials: { base_url: 'https://upstream', api_key: 'secret' },
    })
    await contributorGroupsAPI.submit(7)
    await contributorGroupsAPI.showSecret(31)
    await contributorGroupsAPI.revenue({ page: 2, page_size: 10 })

    expect(post).toHaveBeenNthCalledWith(1, '/contributor-groups/7/resources', expect.objectContaining({ type: 'api_key' }))
    expect(post).toHaveBeenNthCalledWith(2, '/contributor-groups/7/submit')
    expect(post).toHaveBeenNthCalledWith(3, '/contributor-resources/31/show-secret')
    expect(get).toHaveBeenCalledWith('/contributor-revenue', { params: { page: 2, page_size: 10 } })
  })

  it('uses admin review, transfer, and reversal endpoints', async () => {
    await adminContributorGroupsAPI.review(7, { approved: true, review_mode: 'trusted_after_approval', rebate_rate_percent: 90, approved_rate_multiplier: 1 })
    await adminContributorGroupsAPI.transferResource(31, 42)
    await adminContributorGroupsAPI.reverseRevenue(99, 'correction')
    expect(put).toHaveBeenCalledWith('/admin/contributor-groups/7/review', expect.objectContaining({ approved: true }))
    expect(post).toHaveBeenNthCalledWith(1, '/admin/contributor-groups/resources/31/transfer', { owner_user_id: 42 })
    expect(post).toHaveBeenNthCalledWith(2, '/admin/contributor-groups/revenue/99/reverse', { reason: 'correction' })
  })
})
