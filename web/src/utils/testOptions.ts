export interface HeaderRow {
  name: string
  value: string
}

export interface StoredTestOptions {
  prompt: string
  headers: HeaderRow[]
  max_tokens: number
}

export interface TestOptionsPayload {
  prompt: string
  custom_headers: Record<string, string>
  max_tokens: number
}

export const DEFAULT_TEST_MAX_TOKENS = 4096
export const MIN_TEST_MAX_TOKENS = 1
export const MAX_TEST_MAX_TOKENS = 32768
export const DEFAULT_TEST_PROMPT = '简短介绍一下自己。'

const STORAGE_PREFIX = 'ag:test-options:'

export function testOptionsScope(kind: 'provider' | 'model', id: string | number): string {
  return `${STORAGE_PREFIX}${kind}:${id}`
}

export function defaultTestOptions(): StoredTestOptions {
  return {
    prompt: DEFAULT_TEST_PROMPT,
    headers: [{ name: '', value: '' }],
    max_tokens: DEFAULT_TEST_MAX_TOKENS
  }
}

export function loadTestOptions(scope: string): StoredTestOptions {
  try {
    const raw = localStorage.getItem(scope)
    if (!raw) return defaultTestOptions()

    const parsed = JSON.parse(raw) as Partial<StoredTestOptions>
    const headers = Array.isArray(parsed.headers)
      ? parsed.headers
          .filter((row) => row && typeof row.name === 'string' && typeof row.value === 'string')
          .map((row) => ({ name: row.name, value: row.value }))
      : []

    let maxTokens = typeof parsed.max_tokens === 'number' ? Math.trunc(parsed.max_tokens) : DEFAULT_TEST_MAX_TOKENS
    if (!Number.isFinite(maxTokens) || maxTokens < MIN_TEST_MAX_TOKENS || maxTokens > MAX_TEST_MAX_TOKENS) {
      maxTokens = DEFAULT_TEST_MAX_TOKENS
    }

    const prompt = typeof parsed.prompt === 'string' && parsed.prompt.trim() ? parsed.prompt : DEFAULT_TEST_PROMPT

    return { prompt, headers: headers.length > 0 ? headers : [{ name: '', value: '' }], max_tokens: maxTokens }
  } catch {
    return defaultTestOptions()
  }
}

export function saveTestOptions(scope: string, options: StoredTestOptions): void {
  try {
    localStorage.setItem(scope, JSON.stringify({
      prompt: options.prompt,
      headers: options.headers.map((row) => ({ name: row.name, value: row.value })),
      max_tokens: options.max_tokens
    }))
  } catch {
    // 本地存储不可用时忽略，不影响测试
  }
}

export function buildTestOptionsPayload(options: StoredTestOptions): TestOptionsPayload {
  const customHeaders: Record<string, string> = {}
  for (const row of options.headers) {
    const name = row.name.trim()
    if (!name) continue
    customHeaders[name] = row.value
  }
  return {
    prompt: options.prompt.trim() || DEFAULT_TEST_PROMPT,
    custom_headers: customHeaders,
    max_tokens: options.max_tokens
  }
}

// 结束原因是否表示达到输出长度上限（覆盖三种协议的不同取值）
export function isLengthFinishReason(reason?: string): boolean {
  if (!reason) return false
  const normalized = reason.toLowerCase()
  return normalized.includes('length') || normalized.includes('max_tokens') || normalized.includes('max_output_tokens')
}