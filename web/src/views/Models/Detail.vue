<template>
  <div class="model-detail">
    <el-page-header @back="$router.back()" :title="t('menu.models')">
      <template #content>
        {{ model?.model || t('menu.models') }}
      </template>
    </el-page-header>

    <el-card class="info-card">
      <el-descriptions :column="2" border>
        <el-descriptions-item :label="t('models.name')">{{ model?.model || '-' }} <CopyButton :text="model?.model" /></el-descriptions-item>
        <el-descriptions-item :label="t('common.status')">
          <el-tag :type="modelEnabled ? 'success' : 'danger'" size="small">
            {{ modelEnabled ? t('common.enabled') : t('common.disabled') }}
          </el-tag>
        </el-descriptions-item>
      </el-descriptions>
      <div class="actions">
        <el-button type="success" @click="showMappingDialog()">{{ t('models.addMapping') }}</el-button>
        <el-button type="danger" @click="handleBatchDelete" :disabled="selectedIds.length === 0">{{ t('common.batchDelete') }} ({{ selectedIds.length }})</el-button>
      </div>
    </el-card>

    <el-card v-loading="loading">
      <template #header>{{ t('models.mappings') }}</template>
      <el-table 
        ref="tableRef"
        :data="mappings" 
        stripe 
        @selection-change="handleSelectionChange"
        row-key="id"
      >
        <el-table-column type="selection" width="50" />
        <el-table-column width="50" align="center">
          <template #default>
            <el-icon class="drag-handle"><Rank /></el-icon>
          </template>
        </el-table-column>
        <el-table-column :label="t('provider.name')" width="200">
          <template #default="{ row }">{{ row.provider?.name }}</template>
        </el-table-column>
        <el-table-column :label="t('models.providerType')" min-width="200">
          <template #default="{ row }">
            <ProviderStyleTags :provider="row.provider" size="small" />
          </template>
        </el-table-column>
        <el-table-column prop="provider_model_name" :label="t('modelMapping.actualModel')" width="300">
          <template #default="{ row }">
            <span>{{ row.provider_model_name }}</span>
            <CopyButton :text="row.provider_model_name" />
          </template>
        </el-table-column>
        <el-table-column :label="t('models.contextWindow')" width="150">
          <template #default="{ row }">
            <el-tooltip v-if="row.model_info && (row.model_info.context_window > 0 || row.model_info.max_output > 0)" 
              :content="`${row.model_info.context_window.toLocaleString()} / ${row.model_info.max_output.toLocaleString()}`" 
              placement="top">
              <span>{{ formatContextDisplay(row.model_info.context_window, row.model_info.max_output) }}</span>
            </el-tooltip>
            <span v-else>-</span>
          </template>
        </el-table-column>
        <el-table-column :label="t('common.status')" width="120" prop="status" sortable :sort-method="(a: any, b: any) => sortByStatusThenName(a, b, tableRef, 'status', 'provider.name')">
          <template #default="{ row }">
            <el-tooltip v-if="row.status < 0" :content="mappingStatusTooltip(row.status)" placement="top">
              <el-switch :model-value="false" disabled />
            </el-tooltip>
            <el-switch v-else v-model="row.enabled" @change="toggleMappingEnabled(row)" />
          </template>
        </el-table-column>
        <el-table-column :label="t('common.action')" width="150">
          <template #default="{ row }">
            <el-button link type="success" @click="testSingleMapping(row)">{{ t('provider.test') }}</el-button>
            <el-button link type="primary" @click="showMappingDialog(row)">{{ t('common.edit') }}</el-button>
            <el-button link type="danger" @click="handleDeleteMapping(row.id)">{{ t('common.delete') }}</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <el-dialog v-model="mappingDialogVisible" :title="editingMapping ? t('models.editMapping') : t('models.addMapping')" width="500px">
      <el-form :model="mappingForm" :rules="mappingRules" ref="mappingFormRef" label-width="auto" v-loading="mappingDialogLoading">
        <el-form-item :label="t('provider.name')" prop="provider_id">
          <el-select v-model="mappingForm.provider_id" @change="handleProviderChange" style="width: 100%" filterable>
            <el-option
              v-for="p in providers"
              :key="p.id"
              :label="p.name"
              :value="p.id"
            >
              <div class="provider-option" :class="{ 'provider-option-disabled': !p.enabled }">
                <span class="provider-option-name">{{ p.name }}</span>
                <el-tag v-if="!p.enabled" type="info" size="small">{{ t('common.disabled') }}</el-tag>
                <el-tag v-if="p.billing_type" class="provider-billing-tag" :type="billingTagType(p.billing_type)" size="small">
                  {{ t('provider.billing.' + p.billing_type) }}
                </el-tag>
              </div>
            </el-option>
          </el-select>
        </el-form-item>
        <el-form-item :label="t('modelMapping.model')" prop="provider_model_id">
          <el-select v-model="mappingForm.provider_model_id" style="width: 100%" filterable :placeholder="mappingForm.provider_id ? '' : t('provider.name')">
            <el-option v-for="m in providerModels" :key="m.id" :label="m.model_id" :value="m.id" />
          </el-select>
        </el-form-item>
        <el-form-item :label="t('common.status')">
          <el-switch v-model="mappingForm.enabled" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="mappingDialogVisible = false">{{ t('common.cancel') }}</el-button>
        <el-button type="primary" @click="handleMappingSubmit" :loading="submitting">{{ t('common.save') }}</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="testDialogVisible" :title="t('provider.testModel') + ': ' + (model?.model || '')" width="700px">
      <div class="test-dialog-content" style="padding-top: 4px">
        <TestOptionsPanel ref="testOptionsRef" v-model:prompt="testPrompt" v-model:headers="testHeaders" v-model:maxTokens="testMaxTokens" />
        <div v-if="testing" style="text-align: center; padding: 20px;">
          <el-icon class="is-loading" :size="32"><Loading /></el-icon>
          <p>{{ t('common.loading') }}</p>
        </div>
        <div v-else-if="testResults.length > 0">
          <div
            v-for="(mapping, mappingIndex) in testResults"
            :key="mapping.mapping_id"
            class="test-mapping-item"
            :style="mappingIndex === 0 ? 'margin-top: 12px' : ''"
          >
            <div class="test-mapping-header">
              <span class="test-mapping-provider">{{ mapping.provider?.name }}</span>
              <span class="test-mapping-arrow">→</span>
              <span class="test-mapping-model">{{ mapping.provider_model?.display_name || mapping.provider_model?.model_id }}</span>
            </div>
            <div class="test-protocol-results" style="display: flex; flex-direction: column; gap: 10px;">
              <ProtocolTestResult v-for="(result, idx) in mapping.protocol_tests" :key="idx" :result="result" />
            </div>
          </div>
        </div>
        <div v-else style="text-align: center; padding: 20px; color: #909399;">
          {{ t('provider.testNotStarted') }}
        </div>
      </div>
      <template #footer>
        <el-button @click="testDialogVisible = false">{{ t('common.cancel') }}</el-button>
        <el-button type="primary" :loading="testing" @click="startTest">
          {{ testResults.length > 0 ? t('provider.retest') : t('provider.startTest') }}
        </el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Rank, Loading } from '@element-plus/icons-vue'
import CopyButton from '@/components/CopyButton.vue'
import ProviderStyleTags from '@/components/ProviderStyleTags.vue'
import TestOptionsPanel from '@/components/TestOptionsPanel.vue'
import ProtocolTestResult from '@/components/ProtocolTestResult.vue'
import Sortable from 'sortablejs'
import api from '@/api'
import { billingTagType } from '@/utils/provider'
import { formatContextDisplay } from '@/utils/format'
import { compareName, sortByStatusThenName } from '@/utils/tableSort'
import {
  DEFAULT_TEST_MAX_TOKENS,
  DEFAULT_TEST_PROMPT,
  type HeaderRow,
  buildTestOptionsPayload,
  loadTestOptions,
  saveTestOptions,
  testOptionsScope
} from '@/utils/testOptions'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()

interface ModelInfo {
  context_window: number
  max_output: number
}

interface Mapping {
  id: number
  provider_id: number
  provider_model_id: number
  provider_model_name: string
  weight: number
  enabled: boolean
  status: number
  provider?: {
    id: number
    name: string
    openai_chat_completions_base_url: string
    openai_responses_base_url: string
    anthropic_messages_base_url: string
  }
  model_info?: ModelInfo
}

interface Model {
  id: number
  model: string
  enabled: boolean
}

const model = ref<Model | null>(null)
const modelEnabled = ref(true)
const mappings = ref<Mapping[]>([])
const providers = ref<any[]>([])
const providerModels = ref<any[]>([])
const selectedIds = ref<number[]>([])
const tableRef = ref()
const loading = ref(false)
const mappingDialogVisible = ref(false)
const mappingDialogLoading = ref(false)
const submitting = ref(false)
const editingMapping = ref<Mapping | null>(null)
const mappingFormRef = ref()
let sortableInstance: Sortable | null = null

const testing = ref(false)
const testDialogVisible = ref(false)
const testResults = ref<any[]>([])
const testHeaders = ref<HeaderRow[]>([])
const testMaxTokens = ref(DEFAULT_TEST_MAX_TOKENS)
const testPrompt = ref(DEFAULT_TEST_PROMPT)
const testMapping = ref<Mapping | null>(null)
const testOptionsRef = ref()

const modelId = route.params.id as string

const mappingForm = reactive({
  provider_id: null as number | null,
  provider_model_id: null as number | null,
  enabled: true
})

const mappingRules = computed(() => ({
  provider_id: [{ required: true, message: t('common.required'), trigger: 'change' }],
  provider_model_id: [{ required: true, message: t('common.required'), trigger: 'change' }]
}))

onMounted(() => {
  fetchModel()
})

async function fetchModel() {
  loading.value = true
  try {
    const res = await api.get(`/models/${modelId}`)
    model.value = res.data.model
    modelEnabled.value = res.data.model.enabled
    mappings.value = res.data.model.mappings || []
    
    setTimeout(() => {
      initSortable()
    }, 100)
  } catch (e) {
    console.error(e)
  } finally {
    loading.value = false
  }
}

function initSortable() {
  const el = document.querySelector('.el-table__body-wrapper tbody')
  if (!el || sortableInstance) return
  
  sortableInstance = new Sortable(el as HTMLElement, {
    handle: '.drag-handle',
    animation: 150,
    onEnd: async (evt) => {
      const { oldIndex, newIndex } = evt
      if (oldIndex === newIndex) return
      
      const newMappings = [...mappings.value]
      const [moved] = newMappings.splice(oldIndex!, 1)
      newMappings.splice(newIndex!, 0, moved)
      
      const order = newMappings.map(m => m.id)
      
      try {
        await api.put(`/models/${modelId}/mappings/order`, { order })
        ElMessage.success(t('common.success'))
      } catch (e: any) {
        ElMessage.error(e.response?.data?.error || t('common.error'))
      } finally {
        // 以后端返回的列表为准刷新显示，不在前端本地重排或推算权重
        fetchModel()
      }
    }
  })
}

async function fetchProviders() {
  const res = await api.get('/providers')
  providers.value = (res.data.providers || []).sort((a: any, b: any) => compareName(a.name, b.name))
}

async function loadProviderModels() {
  if (!mappingForm.provider_id) return
  const res = await api.get(`/providers/${mappingForm.provider_id}/models`)
  providerModels.value = (res.data.models || []).sort((a: any, b: any) => compareName(a.model_id, b.model_id))
}

// 切换厂商立即清空已选模型（model-mapping 规格：杜绝陈旧 provider_model_id 触发 provider mismatch）
async function handleProviderChange() {
  mappingForm.provider_model_id = null
  providerModels.value = []
  await loadProviderModels()
}

function handleSelectionChange(selection: Mapping[]) {
  selectedIds.value = selection.map(item => item.id)
}

async function showMappingDialog(mapping?: Mapping) {
  await fetchProviders()
  editingMapping.value = mapping || null
  Object.assign(mappingForm, {
    provider_id: mapping?.provider_id || null,
    provider_model_id: mapping?.provider_model_id || null,
    enabled: mapping?.enabled ?? true
  })
  providerModels.value = []
  if (mappingForm.provider_id) {
    loadProviderModels()
  }
  mappingDialogVisible.value = true
}

async function handleMappingSubmit() {
  const valid = await mappingFormRef.value.validate().catch(() => false)
  if (!valid) return

  submitting.value = true
  try {
    if (editingMapping.value) {
      await api.put(`/models/${modelId}/mappings/${editingMapping.value.id}`, mappingForm)
    } else {
      await api.post(`/models/${modelId}/mappings`, mappingForm)
    }
    ElMessage.success(t('common.success'))
    mappingDialogVisible.value = false
    fetchModel()
  } catch (e: any) {
    ElMessage.error(e.response?.data?.error || t('common.error'))
  } finally {
    submitting.value = false
  }
}

async function handleDeleteMapping(mappingId: number) {
  await ElMessageBox.confirm(t('common.confirm'), t('common.delete'), { type: 'warning' })
  await api.delete(`/models/${modelId}/mappings/${mappingId}`)
  ElMessage.success(t('common.success'))
  fetchModel()
}

async function handleBatchDelete() {
  if (selectedIds.value.length === 0) return
  await ElMessageBox.confirm(t('common.confirmSelectedCount', { count: selectedIds.value.length }), t('common.batchDelete'), { type: 'warning' })
  try {
    await Promise.all(selectedIds.value.map(id => api.delete(`/models/${modelId}/mappings/${id}`)))
    ElMessage.success(t('common.success'))
    selectedIds.value = []
    fetchModel()
  } catch (e: any) {
    ElMessage.error(e.response?.data?.error || t('common.error'))
  }
}

function mappingStatusTooltip(status: number): string {
  if (status === -1) return t('models.forcedDisabledByProvider')
  if (status === -2) return t('models.forcedDisabledByModel')
  return t('models.forcedDisabledByOther')
}

async function toggleMappingEnabled(mapping: Mapping) {
  await api.put(`/models/${modelId}/mappings/${mapping.id}`, { enabled: mapping.enabled })
}

function testSingleMapping(mapping: Mapping) {
  testMapping.value = mapping
  testResults.value = []
  const saved = loadTestOptions(testOptionsScope('provider', mapping.provider_id))
  testPrompt.value = saved.prompt
  testHeaders.value = saved.headers
  testMaxTokens.value = saved.max_tokens
  testDialogVisible.value = true
}

async function startTest() {
  const mapping = testMapping.value
  if (!mapping) return
  if (!testOptionsRef.value?.validate?.()) return
  const options = { prompt: testPrompt.value, headers: testHeaders.value, max_tokens: testMaxTokens.value }
  saveTestOptions(testOptionsScope('provider', mapping.provider_id), options)

  testing.value = true
  try {
    const res = await api.post(
      `/providers/${mapping.provider_id}/models/${mapping.provider_model_id}/test`,
      buildTestOptionsPayload(options)
    )
    testResults.value = [{
      mapping_id: mapping.id,
      provider: mapping.provider,
      provider_model: { model_id: mapping.provider_model_name, display_name: mapping.provider_model_name },
      protocol_tests: res.data.tests || []
    }]
  } catch (e: any) {
    ElMessage.error(e.response?.data?.error || t('common.error'))
  } finally {
    testing.value = false
  }
}
</script>

<style scoped>
.model-detail {
  padding: 20px;
}

.info-card {
  margin: 20px 0;
}

.info-card :deep(.el-descriptions__table) {
  width: 100%;
  table-layout: fixed;
}

.info-card :deep(.el-descriptions__cell) {
  width: 50%;
}

.actions {
  margin-top: 20px;
  display: flex;
  gap: 10px;
}

.provider-option {
  display: flex;
  align-items: center;
  gap: 6px;
}

.provider-option-name {
  min-width: 0;
  overflow: hidden;
  white-space: nowrap;
  text-overflow: ellipsis;
}

.provider-billing-tag {
  margin-left: auto;
}

.provider-option-disabled {
  opacity: 0.5;
}

.drag-handle {
  cursor: move;
  color: #909399;
}

.drag-handle:hover {
  color: #409eff;
}

.test-mapping-item {
  margin-bottom: 16px;
  padding: 12px;
  border: 1px solid #e4e7ed;
  border-radius: 4px;
}

.test-mapping-item:first-child {
  margin-top: 12px;
}

.test-mapping-item:last-child {
  margin-bottom: 0;
}

.test-mapping-header {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 12px;
  font-weight: 500;
}

.test-mapping-provider {
  color: #409eff;
}

.test-mapping-arrow {
  color: #909399;
}

.test-mapping-model {
  color: #67c23a;
}

.test-protocol-results {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.test-protocol-item {
  padding: 8px 12px;
  background: #f5f7fa;
  border-radius: 4px;
}

.test-protocol-header {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 13px;
}

.test-protocol-status {
  color: #606266;
}

.test-convert-badge {
  color: #909399;
  font-size: 12px;
}

.test-protocol-latency {
  color: #909399;
  margin-left: auto;
}

.test-protocol-tokens {
  color: #909399;
}

.test-response {
  margin-top: 8px;
  padding: 8px;
  background: #fff;
  border-radius: 4px;
  font-size: 13px;
  line-height: 1.5;
}

.test-error {
  margin-top: 8px;
  padding: 8px;
  background: #fef0f0;
  border-radius: 4px;
  color: #f56c6c;
  font-size: 13px;
}

.test-dialog-content {
  padding-top: 4px;
}
</style>