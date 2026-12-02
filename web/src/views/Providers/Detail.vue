<template>
  <div class="provider-detail">
    <el-page-header @back="$router.back()" :title="t('menu.providers')">
      <template #content>
        {{ provider?.name || t('menu.providers') }}
      </template>
    </el-page-header>

    <el-card class="info-card">
      <el-descriptions :column="2" border>
        <el-descriptions-item :label="t('provider.apiStyles')">
          <el-tag v-if="provider?.openai_chat_completions_base_url" type="success" style="margin-right: 4px">OpenAI</el-tag>
          <el-tag v-if="provider?.anthropic_messages_base_url" type="primary" style="margin-right: 4px">Anthropic</el-tag>
          <el-tag v-if="provider?.openai_responses_base_url" type="warning">Responses</el-tag>
        </el-descriptions-item>
        <el-descriptions-item :label="t('provider.billingType')">
          <el-tag v-if="provider?.billing_type">
            {{ t('provider.billing.' + provider.billing_type) }}
          </el-tag>
          <span v-else>-</span>
        </el-descriptions-item>
        <el-descriptions-item :label="t('provider.workStatus')">
          <el-tag :type="provider?.enabled ? 'success' : 'danger'">
            {{ provider?.enabled ? t('common.enabled') : t('common.disabled') }}
          </el-tag>
        </el-descriptions-item>
        <el-descriptions-item :label="t('provider.lastSync')">{{ formatDateTime(provider?.last_sync_at) }}</el-descriptions-item>
        <el-descriptions-item :label="t('provider.homepage')" :span="2">
          <el-link v-if="provider?.homepage" :href="provider.homepage" target="_blank">{{ provider.homepage }}</el-link>
          <span v-else>-</span>
        </el-descriptions-item>
      </el-descriptions>
      <div class="actions">
        <el-button type="primary" @click="syncModels" :loading="syncing">{{ t('provider.syncModels') }}</el-button>
        <el-button type="success" @click="showAddDialog">{{ t('provider.addModel') }}</el-button>
        <el-button type="warning" @click="testCustomModel">{{ t('provider.customTest') }}</el-button>
        <el-button type="danger" @click="handleBatchDelete" :disabled="selectedIds.length === 0">{{ t('common.batchDelete') }} ({{ selectedIds.length }})</el-button>
      </div>
    </el-card>

    <el-card v-loading="loading">
      <template #header>{{ t('provider.models') }}</template>
      <el-table ref="tableRef" :data="models" stripe @row-click="showModelDetail" @selection-change="handleSelectionChange" class="clickable-table" :default-sort="defaultSort" @sort-change="handleSortChange">
        <el-table-column type="selection" width="50" />
        <el-table-column prop="model_id" :label="t('provider.modelId')" width="300" sortable>
          <template #default="{ row }">
            <span>{{ row.model_id }}</span>
            <CopyButton :text="row.model_id" />
          </template>
        </el-table-column>
        <el-table-column prop="display_name" :label="t('common.name')" min-width="240" sortable />
        <el-table-column :label="t('provider.contextWindow')" width="150" prop="context_window" sortable>
          <template #default="{ row }">
            <el-tooltip v-if="row.context_window > 0 || row.max_output > 0" 
              :content="`${row.context_window.toLocaleString()} / ${row.max_output.toLocaleString()}`" 
              placement="top">
              <span>{{ formatContextDisplay(row.context_window, row.max_output) }}</span>
            </el-tooltip>
            <span v-else>-</span>
          </template>
        </el-table-column>
        <el-table-column :label="t('provider.price')" width="150" sortable :sort-method="sortByPrice">
          <template #default="{ row }">
            {{ row.input_price }} / {{ row.output_price }}
          </template>
        </el-table-column>
        <el-table-column :label="t('common.status')" width="150" prop="availability" sortable :sort-method="(a: any, b: any) => sortByStatusThenName(a, b, tableRef, 'availability', 'display_name')">
          <template #default="{ row }">
            <el-tag :type="availabilityTagType(row.availability)" size="small">
              {{ availabilityLabel(row.availability) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column :label="t('common.action')" width="200">
          <template #default="{ row }">
            <el-button link type="success" @click.stop="testModel(row)">{{ t('provider.test') }}</el-button>
            <el-button link type="primary" @click.stop="showEditDialog(row)">{{ t('common.edit') }}</el-button>
            <el-button link type="danger" @click.stop="handleDelete(row)">{{ t('common.delete') }}</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <el-dialog v-model="dialogVisible" :title="editingModel ? t('common.edit') : t('provider.addModel')" width="500px">
      <el-form :model="form" :rules="rules" ref="formRef" label-width="auto">
        <el-form-item :label="t('provider.modelId')" prop="model_id">
          <el-input v-model="form.model_id" />
        </el-form-item>
        <el-form-item :label="t('common.name')">
          <el-input v-model="form.display_name" />
        </el-form-item>
        <el-row :gutter="16">
          <el-col :span="12">
            <el-form-item :label="t('provider.contextWindow')">
              <el-input v-model="form.context_window_display" :placeholder="t('provider.contextInputPlaceholder')" style="width: 100%" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item :label="t('provider.maxOutput')">
              <el-input v-model="form.max_output_display" :placeholder="t('provider.contextInputPlaceholder')" style="width: 100%" />
            </el-form-item>
          </el-col>
        </el-row>
        <el-row :gutter="16">
          <el-col :span="12">
            <el-form-item :label="t('provider.inputPrice')">
              <el-input-number v-model="form.input_price" :min="0" :precision="6" :step="0.0001" style="width: 100%" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item :label="t('provider.outputPrice')">
              <el-input-number v-model="form.output_price" :min="0" :precision="6" :step="0.0001" style="width: 100%" />
            </el-form-item>
          </el-col>
        </el-row>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">{{ t('common.cancel') }}</el-button>
        <el-button type="primary" @click="handleSubmit" :loading="submitting">{{ t('common.save') }}</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="detailDialogVisible" :title="detailModel?.model_id" width="600px">
      <el-descriptions :column="2" border>
        <el-descriptions-item :label="t('provider.modelId')">{{ detailModel?.model_id }}</el-descriptions-item>
        <el-descriptions-item :label="t('common.name')">{{ detailModel?.display_name || '-' }}</el-descriptions-item>
        <el-descriptions-item :label="t('provider.contextWindow')">{{ formatContextInput(detailModel?.context_window || 0) }}</el-descriptions-item>
        <el-descriptions-item :label="t('provider.maxOutput')">{{ formatContextInput(detailModel?.max_output || 0) }}</el-descriptions-item>
        <el-descriptions-item :label="t('provider.inputPrice')">${{ (detailModel?.input_price || 0).toFixed(4) }} / 1K tokens</el-descriptions-item>
        <el-descriptions-item :label="t('provider.outputPrice')">${{ (detailModel?.output_price || 0).toFixed(4) }} / 1K tokens</el-descriptions-item>
        <el-descriptions-item :label="t('common.status')">
          <el-tag :type="availabilityTagType(detailModel?.availability)" size="small">
            {{ availabilityLabel(detailModel?.availability) }}
          </el-tag>
        </el-descriptions-item>
        <el-descriptions-item :label="'Owned By'">{{ detailModel?.owned_by || '-' }}</el-descriptions-item>
        <el-descriptions-item :label="t('common.createdAt')">{{ formatDateTime(detailModel?.created_at) }}</el-descriptions-item>
        <el-descriptions-item :label="t('common.updatedAt')">{{ formatDateTime(detailModel?.updated_at) }}</el-descriptions-item>
      </el-descriptions>
      <div style="margin-top: 16px; display: flex; gap: 8px;">
        <el-button type="primary" @click="showEditDialog(detailModel); detailDialogVisible = false">{{ t('common.edit') }}</el-button>
        <el-button type="danger" @click="handleDelete(detailModel); detailDialogVisible = false">{{ t('common.delete') }}</el-button>
      </div>
    </el-dialog>

    <el-dialog v-model="testDialogVisible" :title="testDialogTitle" width="700px">
      <div class="test-dialog-content" style="padding-top: 4px">
        <div v-if="testMode === 'custom'" class="custom-model-field">
          <span class="field-label">{{ t('provider.modelId') }}</span>
          <el-input
            v-model="testCustomModelID"
            :placeholder="t('provider.customTestPrompt')"
            @input="customModelIDError = ''"
          />
          <div v-if="customModelIDError" class="field-error">{{ customModelIDError }}</div>
        </div>
        <TestOptionsPanel ref="testOptionsRef" v-model:prompt="testPrompt" v-model:headers="testHeaders" v-model:maxTokens="testMaxTokens" />
        <div v-if="testingModel" style="text-align: center; padding: 20px;">
          <el-icon class="is-loading" :size="32"><Loading /></el-icon>
          <p>{{ t('common.loading') }}</p>
        </div>
        <div v-else class="test-results-list" style="display: flex; flex-direction: column; gap: 12px; margin-top: 12px;">
          <div v-if="testResults.length === 0" style="text-align: center; padding: 20px; color: #909399;">
            {{ t('provider.testNotStarted') }}
          </div>
          <ProtocolTestResult v-for="(result, idx) in testResults" :key="idx" :result="result" />
        </div>
      </div>
      <template #footer>
        <el-button @click="testDialogVisible = false">{{ t('common.cancel') }}</el-button>
        <el-button type="primary" :loading="testingModel" @click="startTest">
          {{ testResults.length > 0 ? t('provider.retest') : t('provider.startTest') }}
        </el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Loading } from '@element-plus/icons-vue'
import CopyButton from '@/components/CopyButton.vue'
import TestOptionsPanel from '@/components/TestOptionsPanel.vue'
import ProtocolTestResult from '@/components/ProtocolTestResult.vue'
import api from '@/api'
import { formatDateTime, formatContextDisplay, formatContextInput, parseContextString } from '@/utils/format'
import { getSortConfig, setSortConfig, removeSortConfig, sortByPropAsc, sortByStatusThenName } from '@/utils/tableSort'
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

const provider = ref<any>(null)
const models = ref<any[]>([])
const selectedIds = ref<number[]>([])
const loading = ref(false)
const syncing = ref(false)
const dialogVisible = ref(false)
const detailDialogVisible = ref(false)
const detailModel = ref<any>(null)
const submitting = ref(false)
const editingModel = ref<any>(null)
const formRef = ref()
const tableRef = ref()
const defaultSort = getSortConfig('provider-models', 'model_id')

const testDialogVisible = ref(false)
const testingModel = ref(false)
const testModelInfo = ref<any>(null)
const testResults = ref<any[]>([])
const testHeaders = ref<HeaderRow[]>([])
const testMaxTokens = ref(DEFAULT_TEST_MAX_TOKENS)
const testPrompt = ref(DEFAULT_TEST_PROMPT)
const testMode = ref<'model' | 'custom'>('model')
const testCustomModelID = ref('')
const customModelIDError = ref('')
const testOptionsRef = ref()

const providerId = route.params.id as string
const testScope = testOptionsScope('provider', providerId)
const testDialogTitle = computed(() => {
  if (testMode.value === 'custom') return t('provider.customTest')
  return `${t('provider.testModel')}: ${testModelInfo.value?.model_id || ''}`
})

// 模型可用性三态：未知（info）/ 可用（success）/ 失效（danger）
function availabilityTagType(availability?: string) {
  if (availability === 'available') return 'success'
  if (availability === 'unavailable') return 'danger'
  return 'info'
}

function availabilityLabel(availability?: string) {
  if (availability === 'available') return t('provider.availabilityAvailable')
  if (availability === 'unavailable') return t('provider.availabilityUnavailable')
  return t('provider.availabilityUnknown')
}

const form = reactive({
  model_id: '',
  display_name: '',
  context_window: 0,
  context_window_display: '0',
  max_output: 0,
  max_output_display: '0',
  input_price: 0,
  output_price: 0,
})

const rules = {
  model_id: [{ required: true, message: () => t('common.required'), trigger: 'blur' }]
}

onMounted(() => {
  fetchProvider()
})

async function fetchProvider() {
  loading.value = true
  try {
    const res = await api.get(`/providers/${providerId}`)
    provider.value = res.data.provider
    // 数据源预排序承担默认顺序（模型ID升序，design D4）：与该列内置比较一致
    models.value = sortByPropAsc(res.data.provider?.models || [], 'model_id')
  } catch (e) {
    console.error(e)
  } finally {
    loading.value = false
  }
}

function handleSelectionChange(selection: any[]) {
  selectedIds.value = selection.map(item => item.id)
}

async function syncModels() {
  syncing.value = true
  try {
    const res = await api.post(`/providers/${providerId}/sync`)
    const deactivated = res.data?.deactivated || 0
    if (deactivated > 0) {
      ElMessage.warning(t('provider.deactivatedModels', { count: deactivated }))
    } else {
      ElMessage.success(t('common.success'))
    }
    fetchProvider()
  } catch (e: any) {
    ElMessage.error(e.response?.data?.error || t('common.error'))
  } finally {
    syncing.value = false
  }
}

function showAddDialog() {
  editingModel.value = null
  Object.assign(form, {
    model_id: '',
    display_name: '',
    context_window: 0,
    context_window_display: '0',
    max_output: 0,
    max_output_display: '0',
    input_price: 0,
    output_price: 0,
  })
  dialogVisible.value = true
}

function showEditDialog(model: any) {
  editingModel.value = model
  Object.assign(form, {
    model_id: model.model_id,
    display_name: model.display_name || '',
    context_window: model.context_window || 0,
    context_window_display: formatContextInput(model.context_window || 0),
    max_output: model.max_output || 0,
    max_output_display: formatContextInput(model.max_output || 0),
    input_price: model.input_price || 0,
    output_price: model.output_price || 0,
  })
  dialogVisible.value = true
}

function showModelDetail(model: any) {
  detailModel.value = model
  detailDialogVisible.value = true
}

async function handleSubmit() {
  const valid = await formRef.value.validate().catch(() => false)
  if (!valid) return

  const ctxNum = parseContextString(form.context_window_display)
  const maxOutNum = parseContextString(form.max_output_display)
  if (form.context_window_display && form.context_window_display !== '-' && ctxNum === null) {
    ElMessage.warning('请输入有效格式（数字、或带 K/M/B 单位）')
    return
  }
  if (form.max_output_display && form.max_output_display !== '-' && maxOutNum === null) {
    ElMessage.warning('请输入有效格式（数字、或带 K/M/B 单位）')
    return
  }

  submitting.value = true
  try {
    const payload = {
      ...form,
      context_window: ctxNum !== null ? ctxNum : 0,
      max_output: maxOutNum !== null ? maxOutNum : 0,
    }
    delete (payload as any).context_window_display
    delete (payload as any).max_output_display

    if (editingModel.value) {
      await api.put(`/providers/${providerId}/models/${editingModel.value.id}`, payload)
    } else {
      await api.post(`/providers/${providerId}/models`, payload)
    }
    ElMessage.success(t('common.success'))
    dialogVisible.value = false
    fetchProvider()
  } catch (e: any) {
    ElMessage.error(e.response?.data?.error || t('common.error'))
  } finally {
    submitting.value = false
  }
}

async function handleDelete(model: any) {
  await ElMessageBox.confirm(t('common.confirm'), t('common.delete'), { type: 'warning' })
  try {
    await api.delete(`/providers/${providerId}/models/${model.id}`)
    ElMessage.success(t('common.success'))
    fetchProvider()
  } catch (e: any) {
    ElMessage.error(e.response?.data?.error || t('common.error'))
  }
}

async function handleBatchDelete() {
  if (selectedIds.value.length === 0) return
  await ElMessageBox.confirm(t('common.confirm') + ` (${selectedIds.value.length} items)`, t('common.batchDelete'), { type: 'warning' })
  try {
    await Promise.all(selectedIds.value.map(id => api.delete(`/providers/${providerId}/models/${id}`)))
    ElMessage.success(t('common.success'))
    selectedIds.value = []
    fetchProvider()
  } catch (e: any) {
    ElMessage.error(e.response?.data?.error || t('common.error'))
  }
}

function openTestDialog(mode: 'model' | 'custom', info: any) {
  testMode.value = mode
  testModelInfo.value = info
  testCustomModelID.value = ''
  customModelIDError.value = ''
  testResults.value = []
  const saved = loadTestOptions(testScope)
  testPrompt.value = saved.prompt
  testHeaders.value = saved.headers
  testMaxTokens.value = saved.max_tokens
  testDialogVisible.value = true
}

function testModel(model: any) {
  openTestDialog('model', model)
}

function testCustomModel() {
  openTestDialog('custom', null)
}

async function startTest() {
  let customModelID = ''
  if (testMode.value === 'custom') {
    customModelID = testCustomModelID.value.trim()
    if (!customModelID) {
      customModelIDError.value = t('common.required')
      return
    }
    customModelIDError.value = ''
  }

  if (!testOptionsRef.value?.validate?.()) return

  const options = { prompt: testPrompt.value, headers: testHeaders.value, max_tokens: testMaxTokens.value }
  saveTestOptions(testScope, options)
  const payload = buildTestOptionsPayload(options)

  testingModel.value = true
  try {
    if (testMode.value === 'custom') {
      const res = await api.post(`/providers/${providerId}/test-custom`, {
        model_id: customModelID,
        ...payload
      })
      testResults.value = res.data.tests || []
    } else {
      const res = await api.post(`/providers/${providerId}/models/${testModelInfo.value?.id}/test`, payload)
      testResults.value = res.data.tests || []
    }
  } catch (e: any) {
    ElMessage.error(e.response?.data?.error || t('common.error'))
  } finally {
    testingModel.value = false
  }
}

function handleSortChange({ prop, order }: any) {
  if (prop && order) {
    setSortConfig('provider-models', { prop, order })
  } else if (!order) {
    // 第三次点击取消排序：仅清除偏好（表格已自行复位，design D4）
    removeSortConfig('provider-models')
  }
}

function sortByPrice(a: any, b: any): number {
  const priceA = (a.input_price || 0) + (a.output_price || 0)
  const priceB = (b.input_price || 0) + (b.output_price || 0)
  return priceA - priceB
}
</script>

<style scoped>
.provider-detail {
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

.clickable-table :deep(.el-table__row) {
  cursor: pointer;
}

.clickable-table :deep(.el-table__row:hover) {
  background-color: #f5f7fa;
}

.test-result-item {
  margin-bottom: 16px;
  padding: 12px;
  border: 1px solid #e4e7ed;
  border-radius: 4px;
}

.test-result-item:last-child {
  margin-bottom: 0;
}

.test-result-header {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 12px;
}

.test-result-method {
  color: #909399;
  font-size: 12px;
}

.test-response {
  margin-top: 12px;
}

.test-response-label {
  font-weight: 500;
  margin-bottom: 4px;
  color: #606266;
}

.test-response-content {
  padding: 8px;
  background: #f5f7fa;
  border-radius: 4px;
  font-size: 13px;
  line-height: 1.5;
}

.test-error {
  margin-top: 12px;
}

.test-error-label {
  font-weight: 500;
  margin-bottom: 4px;
  color: #f56c6c;
}

.test-error-content {
  padding: 8px;
  background: #fef0f0;
  border-radius: 4px;
  color: #f56c6c;
  font-size: 13px;
}

.test-dialog-content {
  padding-top: 4px;
}

.custom-model-field {
  display: flex;
  flex-direction: column;
  gap: 4px;
  margin-bottom: 10px;
}

.custom-model-field .field-label {
  color: #909399;
  font-size: 13px;
  line-height: 1.2;
}

.custom-model-field .field-error {
  color: #f56c6c;
  font-size: 12px;
  line-height: 1.2;
}

.test-results-list {
  display: flex;
  flex-direction: column;
  gap: 10px;
}
</style>
