import { apiClient } from './client'

export type ContributorReviewMode = 'always_review' | 'trusted_after_approval'
export type ContributorGroupStatus = 'draft' | 'pending' | 'approved' | 'rejected' | 'suspended'
export type ContributorResourceStatus = 'pending' | 'approved' | 'rejected' | 'disabled'

export interface ContributorGroup {
  id: number
  group_id: number
  creator_user_id: number
  review_mode: ContributorReviewMode
  review_status: ContributorGroupStatus
  proposed_rate_multiplier: number
  approved_rate_multiplier: number
  rebate_rate_percent: number
  rejection_reason?: string
  created_at: string
  updated_at: string
}

export interface ContributorMember {
  id: number
  group_id: number
  user_id: number
  role: 'owner' | 'member'
  status: 'invited' | 'active' | 'removed'
  invited_by?: number
  joined_at?: string
  removed_at?: string
}

export interface ContributorResource {
  id: number
  group_id: number
  account_id: number
  owner_user_id: number
  review_status: ContributorResourceStatus
  resource_version: number
  submitted_at: string
  reviewed_at?: string
  reviewed_by?: number
  disabled_reason?: string
  account?: {
    id: number
    name: string
    platform: string
    type: string
    credentials?: Record<string, unknown>
    extra?: Record<string, unknown>
  }
}

export interface ContributorGroupDetail {
  group: ContributorGroup
  members: ContributorMember[]
  resources: ContributorResource[]
}

export interface ContributorLedgerEntry {
  id: number
  usage_log_id?: number
  request_id: string
  api_key_id: number
  group_id?: number
  account_id?: number
  owner_user_id: number
  entry_type: 'rebate' | 'reversal' | 'debt_recovery'
  gross_amount: number
  rebate_rate_percent: number
  rebate_amount: number
  balance_before?: number
  balance_after?: number
  reversal_of?: number
  created_at: string
}

export interface ContributorRevenuePage {
  items: ContributorLedgerEntry[]
  total: number
  total_gross: number
  total_rebate: number
  open_debt: number
}

export interface ContributorDebt {
  id: number
  user_id: number
  source_ledger_id: number
  amount: number
  remaining_amount: number
  status: 'open' | 'settled'
  settled_at?: string
}

export interface ContributorGroupInput {
  name: string
  description?: string
  platform: string
  proposed_rate_multiplier?: number
  review_mode?: ContributorReviewMode
}

export interface ContributorResourceInput {
  name: string
  platform: string
  type: string
  credentials: Record<string, unknown>
  extra?: Record<string, unknown>
}

const contributorGroupsAPI = {
  async list(): Promise<ContributorGroup[]> {
    const { data } = await apiClient.get<{ items: ContributorGroup[] }>('/contributor-groups')
    return data.items || []
  },
  async create(payload: ContributorGroupInput): Promise<ContributorGroup> {
    const { data } = await apiClient.post<ContributorGroup>('/contributor-groups', payload)
    return data
  },
  async detail(id: number): Promise<ContributorGroupDetail> {
    const { data } = await apiClient.get<ContributorGroupDetail>(`/contributor-groups/${id}`)
    return data
  },
  async submit(id: number): Promise<void> {
    await apiClient.post(`/contributor-groups/${id}/submit`)
  },
  async invite(id: number, userId: number): Promise<void> {
    await apiClient.post(`/contributor-groups/${id}/invites`, { user_id: userId })
  },
  async acceptInvite(id: number): Promise<void> {
    await apiClient.post(`/contributor-groups/${id}/invites/accept`)
  },
  async removeMember(id: number, userId: number): Promise<void> {
    await apiClient.delete(`/contributor-groups/${id}/members/${userId}`)
  },
  async createResource(id: number, payload: ContributorResourceInput): Promise<ContributorResource> {
    const { data } = await apiClient.post<ContributorResource>(`/contributor-groups/${id}/resources`, payload)
    return data
  },
  async updateResource(id: number, payload: ContributorResourceInput): Promise<ContributorResource> {
    const { data } = await apiClient.put<ContributorResource>(`/contributor-resources/${id}`, payload)
    return data
  },
  async showSecret(id: number): Promise<{ credentials: Record<string, unknown>; extra?: Record<string, unknown> }> {
    const { data } = await apiClient.post(`/contributor-resources/${id}/show-secret`)
    return data
  },
  async disableResource(id: number, reason?: string): Promise<void> {
    await apiClient.post(`/contributor-resources/${id}/disable`, undefined, { params: { reason } })
  },
  async revenue(params: { page?: number; page_size?: number; entry_type?: string } = {}): Promise<ContributorRevenuePage> {
    const { data } = await apiClient.get<ContributorRevenuePage>('/contributor-revenue', { params })
    return data
  },
  async debts(): Promise<ContributorDebt[]> {
    const { data } = await apiClient.get<{ items: ContributorDebt[] }>('/contributor-revenue/debts')
    return data.items || []
  },
}

export const adminContributorGroupsAPI = {
  async list(status = ''): Promise<ContributorGroup[]> {
    const { data } = await apiClient.get<{ items: ContributorGroup[] }>('/admin/contributor-groups', { params: { status } })
    return data.items || []
  },
  async detail(id: number): Promise<ContributorGroupDetail> {
    const { data } = await apiClient.get<ContributorGroupDetail>(`/admin/contributor-groups/${id}`)
    return data
  },
  async review(id: number, payload: { approved: boolean; reason?: string; review_mode: ContributorReviewMode; rebate_rate_percent: number; approved_rate_multiplier: number }): Promise<void> {
    await apiClient.put(`/admin/contributor-groups/${id}/review`, payload)
  },
  async suspend(id: number, reason?: string): Promise<void> {
    await apiClient.post(`/admin/contributor-groups/${id}/suspend`, undefined, { params: { reason } })
  },
  async reviewResource(id: number, approved: boolean, reason?: string): Promise<void> {
    await apiClient.post(`/admin/contributor-groups/resources/${id}/review`, { approved, reason })
  },
  async disableResource(id: number, reason?: string): Promise<void> {
    await apiClient.post(`/admin/contributor-groups/resources/${id}/disable`, undefined, { params: { reason } })
  },
  async transferResource(id: number, ownerUserId: number): Promise<void> {
    await apiClient.post(`/admin/contributor-groups/resources/${id}/transfer`, { owner_user_id: ownerUserId })
  },
  async showSecret(id: number): Promise<{ credentials: Record<string, unknown>; extra?: Record<string, unknown> }> {
    const { data } = await apiClient.post(`/admin/contributor-groups/resources/${id}/show-secret`)
    return data
  },
  async revenue(ownerUserId: number, params: { page?: number; page_size?: number; entry_type?: string } = {}): Promise<ContributorRevenuePage> {
    const { data } = await apiClient.get<ContributorRevenuePage>('/admin/contributor-groups/revenue', { params: { owner_user_id: ownerUserId, ...params } })
    return data
  },
  async debts(ownerUserId: number): Promise<ContributorDebt[]> {
    const { data } = await apiClient.get<{ items: ContributorDebt[] }>('/admin/contributor-groups/debts', { params: { owner_user_id: ownerUserId } })
    return data.items || []
  },
  async reverseRevenue(ledgerId: number, reason: string): Promise<void> {
    await apiClient.post(`/admin/contributor-groups/revenue/${ledgerId}/reverse`, { reason })
  },
}

export default contributorGroupsAPI
