// 厂商付费类型 tag 颜色：套餐 primary / 按量付费 success / 免费 info
export function billingTagType(billingType: string): 'primary' | 'success' | 'info' {
  if (billingType === 'subscription') return 'primary'
  if (billingType === 'usage') return 'success'
  return 'info'
}

export const PROVIDER_PROTOCOL_LABELS = {
  openai: 'OpenAI Chat Completions',
  responses: 'OpenAI Responses',
  anthropic: 'Anthropic Messages'
} as const

export function protocolLabel(protocol: string): string {
  return PROVIDER_PROTOCOL_LABELS[protocol as keyof typeof PROVIDER_PROTOCOL_LABELS] ?? String(protocol || '').toUpperCase()
}