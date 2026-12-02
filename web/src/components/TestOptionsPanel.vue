<template>
  <div class="test-options-panel">
    <div class="options-row">
      <div class="field prompt-field">
        <span class="field-label">{{ t('provider.testPrompt') }}</span>
        <el-input
          v-model="prompt"
          :placeholder="t('provider.testPromptPlaceholder')"
        />
        <div v-if="promptError" class="field-error">{{ promptError }}</div>
      </div>
      <div class="field token-field">
        <span class="field-label">{{ t('provider.maxTokens') }}</span>
        <el-input-number
          v-model="maxTokens"
          :min="MIN_TEST_MAX_TOKENS"
          :max="MAX_TEST_MAX_TOKENS"
          :step="256"
          :precision="0"
          controls-position="right"
          class="max-tokens-input"
        />
        <div v-if="maxTokensError" class="field-error">{{ maxTokensError }}</div>
      </div>
    </div>

    <div class="headers-section">
      <span class="field-label">{{ t('provider.customHeaders') }}</span>
      <div v-for="(row, idx) in headers" :key="idx" class="header-row">
        <el-input v-model="row.name" :placeholder="t('provider.headerName')" class="header-name" />
        <el-input v-model="row.value" :placeholder="t('provider.headerValue')" class="header-value" />
        <el-button
          v-if="idx === headers.length - 1"
          :icon="Plus"
          circle
          size="small"
          @click="addHeader"
        />
        <el-button
          v-else
          :icon="Minus"
          circle
          size="small"
          plain
          type="danger"
          @click="removeHeader(idx)"
        />
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { Minus, Plus } from '@element-plus/icons-vue'
import {
  type HeaderRow,
  MAX_TEST_MAX_TOKENS,
  MIN_TEST_MAX_TOKENS
} from '@/utils/testOptions'

const MAX_PROMPT_LENGTH = 10000

const props = defineProps<{
  prompt: string
  headers: HeaderRow[]
  maxTokens: number
}>()

const emit = defineEmits<{
  (e: 'update:prompt', value: string): void
  (e: 'update:headers', value: HeaderRow[]): void
  (e: 'update:maxTokens', value: number): void
}>()

const { t } = useI18n()
const promptError = ref('')
const maxTokensError = ref('')

const prompt = computed({
  get: () => props.prompt,
  set: (value: string) => {
    promptError.value = ''
    emit('update:prompt', value)
  }
})

const maxTokens = computed({
  get: () => props.maxTokens,
  set: (value: number) => {
    maxTokensError.value = ''
    emit('update:maxTokens', value)
  }
})

function validate(): boolean {
  const text = props.prompt ?? ''
  const trimmedLength = [...text.trim()].length
  if (trimmedLength === 0) {
    promptError.value = t('common.required')
  } else if ([...text].length > MAX_PROMPT_LENGTH) {
    promptError.value = t('provider.promptTooLong', { max: MAX_PROMPT_LENGTH })
  } else {
    promptError.value = ''
  }

  const tokens = props.maxTokens
  if (!Number.isInteger(tokens) || tokens < MIN_TEST_MAX_TOKENS || tokens > MAX_TEST_MAX_TOKENS) {
    maxTokensError.value = t('provider.maxTokensInvalid', {
      min: MIN_TEST_MAX_TOKENS,
      max: MAX_TEST_MAX_TOKENS
    })
  } else {
    maxTokensError.value = ''
  }

  return !promptError.value && !maxTokensError.value
}

defineExpose({ validate })

function addHeader() {
  emit('update:headers', [...props.headers, { name: '', value: '' }])
}

function removeHeader(index: number) {
  if (props.headers.length <= 1) {
    emit('update:headers', [{ name: '', value: '' }])
    return
  }
  const next = props.headers.slice()
  next.splice(index, 1)
  emit('update:headers', next)
}
</script>

<style scoped>
.test-options-panel {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.options-row {
  display: flex;
  align-items: flex-start;
  gap: 12px;
}

.field {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.prompt-field {
  flex: 1;
  min-width: 0;
}

.token-field {
  flex: 0 0 auto;
}

.field-label {
  color: #909399;
  font-size: 13px;
  line-height: 1.2;
}

.field-error {
  color: #f56c6c;
  font-size: 12px;
  line-height: 1.2;
}

.max-tokens-input {
  width: 140px;
}

.headers-section {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.header-row {
  display: flex;
  align-items: center;
  gap: 6px;
}

.header-name {
  width: 200px;
  flex: 0 0 auto;
}

.header-value {
  flex: 1;
  min-width: 0;
}
</style>