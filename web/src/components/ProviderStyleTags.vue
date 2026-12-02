<template>
  <div class="provider-style-tags">
    <el-tag
      v-if="provider?.openai_chat_completions_base_url"
      type="success"
      :size="size"
    >
      {{ PROVIDER_PROTOCOL_LABELS.openai }}
    </el-tag>
    <el-tag
      v-if="provider?.openai_responses_base_url"
      type="warning"
      :size="size"
    >
      {{ PROVIDER_PROTOCOL_LABELS.responses }}
    </el-tag>
    <el-tag
      v-if="provider?.anthropic_messages_base_url"
      type="primary"
      :size="size"
    >
      {{ PROVIDER_PROTOCOL_LABELS.anthropic }}
    </el-tag>
    <span v-if="!hasAny" class="empty-style">-</span>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { PROVIDER_PROTOCOL_LABELS } from '@/utils/provider'

const props = withDefaults(defineProps<{
  provider?: {
    openai_chat_completions_base_url?: string
    openai_responses_base_url?: string
    anthropic_messages_base_url?: string
  } | null
  size?: 'small' | 'default' | 'large'
}>(), {
  provider: null,
  size: 'default'
})

const hasAny = computed(() => Boolean(
  props.provider?.openai_chat_completions_base_url ||
  props.provider?.openai_responses_base_url ||
  props.provider?.anthropic_messages_base_url
))
</script>

<style scoped>
.provider-style-tags {
  display: inline-flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 4px;
}

.empty-style {
  color: #909399;
}
</style>