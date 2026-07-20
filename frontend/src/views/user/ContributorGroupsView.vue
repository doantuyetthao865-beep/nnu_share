<template>
  <AppLayout>
    <div class="space-y-6 p-4 sm:p-6">
      <div class="flex flex-wrap items-start justify-between gap-4">
        <div>
          <h1 class="text-2xl font-semibold text-gray-900 dark:text-white">{{ t('contributorGroups.title') }}</h1>
          <p class="mt-1 text-sm text-gray-500 dark:text-dark-400">{{ t('contributorGroups.subtitle') }}</p>
        </div>
        <button class="btn btn-primary" type="button" @click="showCreate = true">
          <Icon name="plus" size="sm" class="mr-1.5" />{{ t('contributorGroups.create') }}
        </button>
      </div>

      <div class="grid grid-cols-1 gap-4 lg:grid-cols-[minmax(220px,280px)_1fr]">
        <section class="card p-3">
          <div class="mb-2 flex items-center justify-between px-2">
            <h2 class="text-sm font-semibold text-gray-700 dark:text-gray-200">{{ t('contributorGroups.myGroups') }}</h2>
            <button class="icon-button" type="button" :title="t('common.refresh')" @click="loadGroups"><Icon name="refresh" size="sm" :class="loading ? 'animate-spin' : ''" /></button>
          </div>
          <div v-if="groups.length === 0 && !loading" class="px-2 py-8 text-center text-sm text-gray-500">{{ t('contributorGroups.empty') }}</div>
          <button
            v-for="item in groups"
            :key="item.id"
            type="button"
            class="mb-1 flex w-full items-center justify-between rounded-lg px-3 py-2 text-left transition-colors hover:bg-gray-50 dark:hover:bg-dark-700"
            :class="selectedId === item.id ? 'bg-primary-50 text-primary-700 dark:bg-primary-900/30 dark:text-primary-200' : 'text-gray-700 dark:text-gray-300'"
            @click="selectGroup(item.id)"
          >
            <span class="min-w-0 truncate font-medium">{{ item.id }} · {{ item.review_status }}</span>
            <span class="ml-2 text-xs text-gray-500">{{ item.rebate_rate_percent }}%</span>
          </button>
        </section>

        <section v-if="detail" class="space-y-4">
          <div class="card p-4 sm:p-5">
            <div class="flex flex-wrap items-start justify-between gap-3">
              <div>
                <h2 class="text-lg font-semibold text-gray-900 dark:text-white">{{ t('contributorGroups.groupDetails') }} #{{ detail.group.id }}</h2>
                <div class="mt-2 flex flex-wrap gap-2 text-xs">
                  <span class="status-badge">{{ detail.group.review_status }}</span>
                  <span class="status-badge">{{ detail.group.review_mode }}</span>
                  <span class="status-badge">{{ detail.group.rebate_rate_percent }}% {{ t('contributorGroups.rebate') }}</span>
                </div>
              </div>
              <button v-if="detail.group.review_status === 'draft' || detail.group.review_status === 'rejected'" class="btn btn-secondary" type="button" @click="submitGroup">
                {{ t('contributorGroups.submitReview') }}
              </button>
            </div>
            <div class="mt-4 grid grid-cols-1 gap-3 sm:grid-cols-3">
              <div class="metric"><span>{{ t('contributorGroups.members') }}</span><strong>{{ detail.members.length }}</strong></div>
              <div class="metric"><span>{{ t('contributorGroups.resources') }}</span><strong>{{ detail.resources.length }}</strong></div>
              <div class="metric"><span>{{ t('contributorGroups.openDebt') }}</span><strong>{{ formatMoney(revenue?.open_debt || 0) }}</strong></div>
            </div>
          </div>

          <div class="grid grid-cols-1 gap-4 xl:grid-cols-2">
            <section class="card p-4">
              <div class="mb-3 flex items-center justify-between"><h3 class="font-semibold text-gray-900 dark:text-white">{{ t('contributorGroups.members') }}</h3></div>
              <div class="mb-3 flex gap-2">
                <input v-model.number="inviteUserId" class="input" type="number" :placeholder="t('contributorGroups.userId')" />
                <button class="btn btn-secondary whitespace-nowrap" type="button" @click="inviteMember">{{ t('contributorGroups.invite') }}</button>
              </div>
              <div class="divide-y divide-gray-100 dark:divide-dark-700">
                <div v-for="member in detail.members" :key="member.id" class="flex items-center justify-between py-2 text-sm">
                  <span>#{{ member.user_id }} · {{ member.role }}</span><span class="text-gray-500">{{ member.status }}</span>
                </div>
              </div>
            </section>

            <section class="card p-4">
              <div class="mb-3 flex flex-wrap items-center justify-between gap-3">
                <h3 class="font-semibold text-gray-900 dark:text-white">{{ t('contributorGroups.addResource') }}</h3>
                <div class="resource-tabs" role="tablist" :aria-label="t('contributorGroups.resourceMode')">
                  <button
                    type="button"
                    role="tab"
                    data-testid="resource-mode-channel"
                    :aria-selected="resourceMode === 'channel'"
                    :class="{ active: resourceMode === 'channel' }"
                    @click="resourceMode = 'channel'"
                  >
                    {{ t('contributorGroups.channelMode') }}
                  </button>
                  <button
                    type="button"
                    role="tab"
                    data-testid="resource-mode-account"
                    :aria-selected="resourceMode === 'account'"
                    :class="{ active: resourceMode === 'account' }"
                    @click="resourceMode = 'account'"
                  >
                    {{ t('contributorGroups.accountMode') }}
                  </button>
                </div>
              </div>

              <form v-if="resourceMode === 'channel'" data-testid="contributor-channel-form" class="space-y-3" @submit.prevent="createChannelResource">
                <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
                  <label class="block">
                    <span class="input-label">{{ t('contributorGroups.resourceName') }}</span>
                    <input v-model.trim="channelForm.name" data-testid="contributor-resource-name" class="input" required />
                  </label>
                  <label class="block">
                    <span class="input-label">{{ t('contributorGroups.platform') }}</span>
                    <select v-model="channelForm.platform" class="input">
                      <option value="openai">OpenAI</option>
                      <option value="anthropic">Anthropic</option>
                      <option value="gemini">Gemini</option>
                      <option value="grok">Grok</option>
                    </select>
                  </label>
                  <label class="block sm:col-span-2">
                    <span class="input-label">{{ t('contributorGroups.baseUrl') }}</span>
                    <input v-model.trim="channelForm.baseUrl" data-testid="contributor-channel-url" class="input" type="url" required placeholder="https://api.example.com/v1" />
                  </label>
                  <label class="block sm:col-span-2">
                    <span class="input-label">{{ t('contributorGroups.apiKey') }}</span>
                    <input v-model="channelForm.apiKey" data-testid="contributor-channel-key" class="input" type="password" required autocomplete="off" />
                  </label>
                </div>
                <button data-testid="contributor-submit-channel" class="btn btn-primary" type="submit" :disabled="resourceSaving">
                  {{ t('contributorGroups.addChannel') }}
                </button>
              </form>

              <form v-else data-testid="contributor-account-form" class="space-y-3" @submit.prevent="importAccountResources">
                <label class="block">
                  <span class="input-label">{{ t('contributorGroups.accountJson') }}</span>
                  <textarea
                    v-model="accountImportText"
                    data-testid="contributor-account-json"
                    class="input min-h-40 font-mono text-xs"
                    required
                  ></textarea>
                </label>
                <input ref="accountFileInput" class="hidden" type="file" accept="application/json,.json" @change="loadAccountFile" />
                <div class="flex flex-wrap gap-2">
                  <button class="btn btn-secondary" type="button" :disabled="resourceSaving" @click="accountFileInput?.click()">
                    {{ t('common.chooseFile') }}
                  </button>
                  <button data-testid="contributor-import-accounts" class="btn btn-primary" type="submit" :disabled="resourceSaving">
                    {{ t('contributorGroups.importAccounts') }}
                  </button>
                </div>
              </form>
            </section>
          </div>

          <section class="card overflow-hidden">
            <div class="flex items-center justify-between border-b border-gray-100 px-4 py-3 dark:border-dark-700"><h3 class="font-semibold text-gray-900 dark:text-white">{{ t('contributorGroups.resources') }}</h3></div>
            <div class="overflow-x-auto"><table class="min-w-full text-left text-sm"><thead class="bg-gray-50 text-xs uppercase text-gray-500 dark:bg-dark-800"><tr><th class="px-4 py-3">{{ t('contributorGroups.resourceName') }}</th><th class="px-4 py-3">{{ t('contributorGroups.owner') }}</th><th class="px-4 py-3">{{ t('contributorGroups.status') }}</th><th class="px-4 py-3 text-right">{{ t('common.actions') }}</th></tr></thead><tbody class="divide-y divide-gray-100 dark:divide-dark-700"><tr v-for="resource in detail.resources" :key="resource.id"><td class="px-4 py-3">{{ resource.account?.name || `#${resource.account_id}` }}<div class="text-xs text-gray-500">{{ resource.account?.platform }} / {{ resource.account?.type }}</div></td><td class="px-4 py-3">#{{ resource.owner_user_id }}</td><td class="px-4 py-3">{{ resource.review_status }}</td><td class="px-4 py-3 text-right"><div class="flex justify-end gap-2"><button v-if="resource.owner_user_id === authStore.user?.id" class="btn btn-secondary btn-sm" type="button" @click="showSecret(resource.id)">{{ t('contributorGroups.showSecret') }}</button><button v-if="resource.owner_user_id === authStore.user?.id && resource.review_status !== 'disabled'" class="btn btn-danger btn-sm" type="button" @click="disableResource(resource.id)">{{ t('contributorGroups.disable') }}</button></div></td></tr><tr v-if="detail.resources.length === 0"><td colspan="4" class="px-4 py-8 text-center text-gray-500">{{ t('contributorGroups.noResources') }}</td></tr></tbody></table></div>
          </section>

          <section class="card overflow-hidden">
            <div class="border-b border-gray-100 px-4 py-3 dark:border-dark-700"><h3 class="font-semibold text-gray-900 dark:text-white">{{ t('contributorGroups.revenue') }}</h3></div>
            <div class="overflow-x-auto"><table class="min-w-full text-left text-sm"><thead class="bg-gray-50 text-xs uppercase text-gray-500 dark:bg-dark-800"><tr><th class="px-4 py-3">{{ t('contributorGroups.time') }}</th><th class="px-4 py-3">{{ t('contributorGroups.kind') }}</th><th class="px-4 py-3">{{ t('contributorGroups.gross') }}</th><th class="px-4 py-3">{{ t('contributorGroups.amount') }}</th></tr></thead><tbody class="divide-y divide-gray-100 dark:divide-dark-700"><tr v-for="entry in revenue?.items || []" :key="entry.id"><td class="px-4 py-3 text-gray-500">{{ formatDate(entry.created_at) }}</td><td class="px-4 py-3">{{ entry.entry_type }}</td><td class="px-4 py-3">{{ formatMoney(entry.gross_amount) }}</td><td class="px-4 py-3" :class="entry.rebate_amount < 0 ? 'text-red-600' : 'text-green-600'">{{ formatMoney(entry.rebate_amount) }}</td></tr><tr v-if="!(revenue?.items?.length)"><td colspan="4" class="px-4 py-8 text-center text-gray-500">{{ t('contributorGroups.noRevenue') }}</td></tr></tbody></table></div>
          </section>
        </section>
        <section v-else class="card flex min-h-80 items-center justify-center p-8 text-center text-gray-500">{{ t('contributorGroups.selectGroup') }}</section>
      </div>
    </div>

    <BaseDialog :show="showCreate" :title="t('contributorGroups.create')" @close="showCreate = false">
      <form class="space-y-3" @submit.prevent="createGroup"><input v-model="createForm.name" class="input" required :placeholder="t('contributorGroups.groupName')" /><input v-model="createForm.platform" class="input" required placeholder="openai" /><textarea v-model="createForm.description" class="input min-h-24" :placeholder="t('contributorGroups.description')"></textarea><select v-model="createForm.review_mode" class="input"><option value="trusted_after_approval">trusted_after_approval</option><option value="always_review">always_review</option></select><div class="flex justify-end gap-2"><button class="btn btn-secondary" type="button" @click="showCreate = false">{{ t('common.cancel') }}</button><button class="btn btn-primary" type="submit">{{ t('common.create') }}</button></div></form>
    </BaseDialog>
    <BaseDialog :show="secret !== null" :title="t('contributorGroups.secretTitle')" @close="secret = null"><pre class="max-h-96 overflow-auto rounded-lg bg-gray-50 p-4 text-xs dark:bg-dark-800">{{ secretText }}</pre></BaseDialog>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import AppLayout from '@/components/layout/AppLayout.vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import Icon from '@/components/icons/Icon.vue'
import { useAppStore, useAuthStore } from '@/stores'
import { extractApiErrorMessage } from '@/utils/apiError'
import contributorGroupsAPI, { type ContributorGroup, type ContributorGroupDetail, type ContributorResourceInput, type ContributorRevenuePage } from '@/api/contributorGroups'

const { t } = useI18n()
const appStore = useAppStore()
const authStore = useAuthStore()
const groups = ref<ContributorGroup[]>([])
const detail = ref<ContributorGroupDetail | null>(null)
const selectedId = ref<number | null>(null)
const revenue = ref<ContributorRevenuePage | null>(null)
const loading = ref(false)
const showCreate = ref(false)
const secret = ref<{ credentials: Record<string, unknown>; extra?: Record<string, unknown> } | null>(null)
const inviteUserId = ref<number | null>(null)
const createForm = reactive({ name: '', description: '', platform: 'openai', review_mode: 'trusted_after_approval' as const })
const resourceMode = ref<'channel' | 'account'>('channel')
const resourceSaving = ref(false)
const channelForm = reactive({ name: '', platform: 'openai', baseUrl: '', apiKey: '' })
const accountImportText = ref('')
const accountFileInput = ref<HTMLInputElement | null>(null)
const secretText = computed(() => (secret.value ? JSON.stringify(secret.value, null, 2) : ''))

function formatMoney(value: number) { return `$${Number(value || 0).toFixed(8)}` }
function formatDate(value: string) { return value ? new Date(value).toLocaleString() : '-' }
function normalizeImportedResource(value: unknown): ContributorResourceInput {
  if (!value || typeof value !== 'object' || Array.isArray(value)) throw new Error(t('contributorGroups.invalidAccountJson'))
  const item = value as Record<string, unknown>
  const name = String(item.name || '').trim()
  const platform = String(item.platform || '').trim().toLowerCase()
  let type = String(item.type || '').trim().toLowerCase()
  if (type === 'api_key' || type === 'api-key' || type === 'upstream') type = 'apikey'
  const allowedTypes = new Set(['apikey', 'oauth', 'setup-token', 'bedrock', 'service_account'])
  if (!name || !platform || !allowedTypes.has(type) || !item.credentials || typeof item.credentials !== 'object' || Array.isArray(item.credentials)) {
    throw new Error(t('contributorGroups.invalidAccountJson'))
  }
  const extra = item.extra && typeof item.extra === 'object' && !Array.isArray(item.extra)
    ? item.extra as Record<string, unknown>
    : undefined
  return { name, platform, type, credentials: item.credentials as Record<string, unknown>, extra }
}

function parseAccountImport(): ContributorResourceInput[] {
  const parsed = JSON.parse(accountImportText.value) as unknown
  const records = Array.isArray(parsed)
    ? parsed
    : parsed && typeof parsed === 'object' && Array.isArray((parsed as { accounts?: unknown[] }).accounts)
      ? (parsed as { accounts: unknown[] }).accounts
      : [parsed]
  if (records.length === 0 || records.length > 100) throw new Error(t('contributorGroups.invalidAccountJson'))
  return records.map(normalizeImportedResource)
}

async function loadGroups() {
  loading.value = true
  try { groups.value = await contributorGroupsAPI.list(); if (selectedId.value && groups.value.some((item) => item.id === selectedId.value)) await selectGroup(selectedId.value); else if (groups.value[0]) await selectGroup(groups.value[0].id) } catch (error) { appStore.showError(extractApiErrorMessage(error, t('contributorGroups.loadFailed'))) } finally { loading.value = false }
}
async function selectGroup(id: number) { selectedId.value = id; try { [detail.value, revenue.value] = await Promise.all([contributorGroupsAPI.detail(id), contributorGroupsAPI.revenue()]) } catch (error) { appStore.showError(extractApiErrorMessage(error, t('contributorGroups.loadFailed'))) } }
async function createGroup() { try { const created = await contributorGroupsAPI.create(createForm); showCreate.value = false; groups.value.unshift(created); await selectGroup(created.id); Object.assign(createForm, { name: '', description: '', platform: 'openai', review_mode: 'trusted_after_approval' }) } catch (error) { appStore.showError(extractApiErrorMessage(error, t('contributorGroups.saveFailed'))) } }
async function submitGroup() { if (!selectedId.value) return; try { await contributorGroupsAPI.submit(selectedId.value); await loadGroups() } catch (error) { appStore.showError(extractApiErrorMessage(error, t('contributorGroups.saveFailed'))) } }
async function inviteMember() { if (!selectedId.value || !inviteUserId.value) return; try { await contributorGroupsAPI.invite(selectedId.value, inviteUserId.value); await selectGroup(selectedId.value); inviteUserId.value = null } catch (error) { appStore.showError(extractApiErrorMessage(error, t('contributorGroups.saveFailed'))) } }
async function createChannelResource() {
  if (!selectedId.value) return
  resourceSaving.value = true
  try {
    await contributorGroupsAPI.createResource(selectedId.value, {
      name: channelForm.name,
      platform: channelForm.platform,
      type: 'apikey',
      credentials: { base_url: channelForm.baseUrl, api_key: channelForm.apiKey },
    })
    await selectGroup(selectedId.value)
    Object.assign(channelForm, { name: '', baseUrl: '', apiKey: '' })
    appStore.showSuccess(t('contributorGroups.channelAdded'))
  } catch (error) {
    appStore.showError(extractApiErrorMessage(error, t('contributorGroups.saveFailed')))
  } finally {
    resourceSaving.value = false
  }
}

async function importAccountResources() {
  if (!selectedId.value) return
  resourceSaving.value = true
  let imported = 0
  try {
    const resources = parseAccountImport()
    for (const resource of resources) {
      await contributorGroupsAPI.createResource(selectedId.value, resource)
      imported += 1
    }
    await selectGroup(selectedId.value)
    accountImportText.value = ''
    appStore.showSuccess(t('contributorGroups.accountsImported', { count: imported }))
  } catch (error) {
    if (imported > 0 && selectedId.value) await selectGroup(selectedId.value)
    appStore.showError(extractApiErrorMessage(error, t('contributorGroups.importFailed')))
  } finally {
    resourceSaving.value = false
  }
}

async function loadAccountFile(event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  input.value = ''
  if (!file) return
  try {
    accountImportText.value = await file.text()
  } catch (error) {
    appStore.showError(extractApiErrorMessage(error, t('contributorGroups.importFailed')))
  }
}
async function showSecret(id: number) { try { secret.value = await contributorGroupsAPI.showSecret(id) } catch (error) { appStore.showError(extractApiErrorMessage(error, t('contributorGroups.secretFailed'))) } }
async function disableResource(id: number) { try { await contributorGroupsAPI.disableResource(id, t('contributorGroups.disabledByOwner')); if (selectedId.value) await selectGroup(selectedId.value) } catch (error) { appStore.showError(extractApiErrorMessage(error, t('contributorGroups.saveFailed'))) } }
onMounted(loadGroups)
</script>

<style scoped>
.metric { @apply rounded-lg bg-gray-50 px-3 py-2 dark:bg-dark-800; }
.metric span { @apply block text-xs text-gray-500; }
.metric strong { @apply mt-1 block text-lg text-gray-900 dark:text-white; }
.status-badge { @apply rounded-full bg-gray-100 px-2 py-1 text-xs text-gray-600 dark:bg-dark-700 dark:text-gray-300; }
.icon-button { @apply rounded-lg p-2 text-gray-500 hover:bg-gray-100 dark:hover:bg-dark-700; }
.btn-sm { @apply px-2 py-1 text-xs; }
.resource-tabs { @apply inline-grid grid-cols-2 overflow-hidden rounded-md border border-gray-200 bg-gray-50 p-0.5 text-xs dark:border-dark-600 dark:bg-dark-800; }
.resource-tabs button { @apply min-w-20 rounded px-2 py-1.5 text-gray-500 transition-colors dark:text-dark-300; }
.resource-tabs button.active { @apply bg-white font-medium text-gray-900 shadow-sm dark:bg-dark-700 dark:text-white; }
</style>
