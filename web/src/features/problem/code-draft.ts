import type { Language } from './components/source-editor'

function codeDraftKey(accountId: string | undefined, slug: string, language: Language) {
  const scope = accountId ? `u:${accountId}` : 'guest'
  return `leetgo.problem.code-draft.v1:${scope}:${slug}:${language}`
}

export function loadCodeDraft(accountId: string | undefined, slug: string, language: Language): string | undefined {
  try {
    const value = window.localStorage.getItem(codeDraftKey(accountId, slug, language))
    return value === null ? undefined : value
  } catch {
    return undefined
  }
}

export function saveCodeDraft(
  accountId: string | undefined,
  slug: string,
  language: Language,
  source: string,
  defaultSource: string,
) {
  try {
    const key = codeDraftKey(accountId, slug, language)
    if (source === defaultSource) {
      window.localStorage.removeItem(key)
    } else {
      window.localStorage.setItem(key, source)
    }
  } catch {
    // 忽略无痕模式或存储空间受限异常。
  }
}

export function clearCodeDraft(accountId: string | undefined, slug: string, language: Language) {
  try {
    window.localStorage.removeItem(codeDraftKey(accountId, slug, language))
  } catch {
    // 忽略无痕模式或存储空间受限异常。
  }
}
