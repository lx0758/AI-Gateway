<template>
  <div class="protocol-test-result">
    <div class="protocol-test-header">
      <el-tag :type="result.success ? 'success' : 'danger'" size="small">
        {{ protocolLabel(result.protocol) }}
      </el-tag>
      <span class="protocol-test-status">
        {{ result.success ? t('common.success') : t('common.error') }}
        <span v-if="result.call_method === 'convert'" class="convert-badge">({{ t('provider.protocolConvert') }})</span>
      </span>
      <span class="protocol-test-meta">{{ result.latency_ms }}ms</span>
      <span class="protocol-test-meta">{{ result.input_tokens }}/{{ result.output_tokens }}</span>
    </div>

    <div v-if="result.finish_reason" class="finish-reason">
      {{ t('provider.finishReason') }}: {{ result.finish_reason }}
      <el-tag v-if="isLengthLimit" type="warning" size="small" class="length-hint">
        {{ t('provider.lengthLimitHint') }}
      </el-tag>
    </div>

    <div v-if="result.reasoning" class="reasoning-block">
      <div class="reasoning-label">{{ t('provider.reasoning') }}:</div>
      <div class="reasoning-line">
        <pre
          ref="reasoningRef"
          class="reasoning-content"
          :class="{ expanded: reasoningExpanded }"
        >{{ result.reasoning }}</pre>
        <el-button
          v-if="showReasoningToggle"
          link
          type="primary"
          size="small"
          class="reasoning-toggle"
          @click="reasoningExpanded = !reasoningExpanded"
        >
          {{ reasoningExpanded ? t('common.collapse') : t('common.expand') }}
        </el-button>
      </div>
    </div>

    <div v-if="result.response" class="test-response">
      <div class="test-response-label">{{ t('provider.response') }}:</div>
      <div class="test-response-content">{{ result.response }}</div>
    </div>

    <div v-if="!result.response && !result.reasoning && !result.error" class="empty-content">
      {{ t('provider.noResponseContent') }}
    </div>

    <div v-if="result.error" class="test-error">
      <div class="test-error-label">{{ t('usage.error') }}:</div>
      <div class="test-error-content">{{ result.error }}</div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { protocolLabel } from '@/utils/provider'
import { isLengthFinishReason } from '@/utils/testOptions'

const props = defineProps<{ result: any }>()
const { t } = useI18n()

const isLengthLimit = computed(() => isLengthFinishReason(props.result?.finish_reason))
const reasoningRef = ref<HTMLElement | null>(null)
const reasoningExpanded = ref(false)
const showReasoningToggle = ref(false)

async function measureReasoning() {
  await nextTick()
  const el = reasoningRef.value
  if (!el || reasoningExpanded.value) return
  showReasoningToggle.value = el.scrollHeight > el.clientHeight + 1
}

watch(
  () => props.result?.reasoning,
  () => {
    reasoningExpanded.value = false
    showReasoningToggle.value = false
    measureReasoning()
  },
  { immediate: true }
)

onMounted(measureReasoning)
</script>

<style scoped>
.protocol-test-result {
  border: 1px solid #ebeef5;
  border-radius: 6px;
  padding: 10px 12px;
}

.protocol-test-header {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
}

.protocol-test-status {
  font-size: 13px;
  font-weight: 600;
}

.convert-badge {
  color: #909399;
  font-weight: normal;
  font-size: 12px;
}

.protocol-test-meta {
  color: #909399;
  font-size: 12px;
}

.finish-reason {
  margin-top: 8px;
  font-size: 12px;
  color: #606266;
}

.length-hint {
  margin-left: 8px;
}

.test-response,
.test-error {
  margin-top: 8px;
  font-size: 13px;
}

.test-response-label,
.test-error-label {
  color: #909399;
  margin-bottom: 4px;
}

.test-response-content,
.test-error-content {
  white-space: pre-wrap;
  word-break: break-word;
  background: #f5f7fa;
  padding: 8px;
  border-radius: 4px;
}

.test-error-content {
  color: #f56c6c;
}

.reasoning-block {
  margin-top: 8px;
  border: 1px solid #dcdfe6;
  border-radius: 4px;
  padding: 8px 10px;
  background: #fafcff;
}

.reasoning-label {
  color: #909399;
  font-size: 12px;
  margin-bottom: 4px;
}

.reasoning-line {
  position: relative;
}

.reasoning-content {
  white-space: pre-wrap;
  word-break: break-word;
  margin: 0;
  padding-right: 48px;
  font-family: inherit;
  font-size: 12px;
  color: #606266;
  display: -webkit-box;
  -webkit-line-clamp: 1;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.reasoning-content.expanded {
  display: block;
  -webkit-line-clamp: unset;
  overflow: visible;
}

.reasoning-toggle {
  position: absolute;
  right: 0;
  bottom: 0;
  line-height: 1;
}

.empty-content {
  margin-top: 8px;
  color: #909399;
  font-size: 12px;
}
</style>