import type { Language } from './components/source-editor'
import type { ProblemMode } from './submission'

const PREFERRED_MODE_KEY = 'leetgo.problem.preferred-mode.v1'

function codeDraftKey(accountId: string | undefined, slug: string, mode: ProblemMode, language: Language) {
  const scope = accountId ? `u:${accountId}` : 'guest'
  return `leetgo.problem.code-draft.v2:${scope}:${slug}:${mode}:${language}`
}

export function loadCodeDraft(
  accountId: string | undefined,
  slug: string,
  mode: ProblemMode,
  language: Language,
): string | undefined {
  try {
    const value = window.localStorage.getItem(codeDraftKey(accountId, slug, mode, language))
    return value === null ? undefined : value
  } catch {
    return undefined
  }
}

export function saveCodeDraft(
  accountId: string | undefined,
  slug: string,
  mode: ProblemMode,
  language: Language,
  source: string,
  defaultSource: string,
) {
  try {
    const key = codeDraftKey(accountId, slug, mode, language)
    if (source === defaultSource) {
      window.localStorage.removeItem(key)
    } else {
      window.localStorage.setItem(key, source)
    }
  } catch {
    // 忽略无痕模式或存储空间受限异常。
  }
}

export function clearCodeDraft(
  accountId: string | undefined,
  slug: string,
  mode: ProblemMode,
  language: Language,
) {
  try {
    window.localStorage.removeItem(codeDraftKey(accountId, slug, mode, language))
  } catch {
    // 忽略无痕模式或存储空间受限异常。
  }
}

export function hasAnyCodeDraft(accountId: string | undefined, slug: string): boolean {
  const modes: readonly ProblemMode[] = ['stdin_stdout', 'function']
  const langs: readonly Language[] = ['python', 'go']
  for (const mode of modes) {
    for (const lang of langs) {
      if (loadCodeDraft(accountId, slug, mode, lang) !== undefined) {
        return true
      }
    }
  }
  return false
}

export function loadPreferredMode(): ProblemMode {
  try {
    const raw = window.localStorage.getItem(PREFERRED_MODE_KEY)
    return raw === 'stdin_stdout' ? 'stdin_stdout' : 'function'
  } catch {
    return 'function'
  }
}

export function savePreferredMode(mode: ProblemMode) {
  try {
    window.localStorage.setItem(PREFERRED_MODE_KEY, mode)
  } catch {
    // 忽略无痕模式或存储空间受限异常。
  }
}
