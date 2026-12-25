import { describe, expect, it } from 'vitest'
import { clearCodeDraft, loadCodeDraft, saveCodeDraft } from './code-draft'

describe('code draft storage', () => {
  it('isolates drafts by account, problem slug, and language', () => {
    saveCodeDraft('user-a', 'two-sum', 'python', 'print("a-py")', 'print(0)')
    saveCodeDraft('user-a', 'two-sum', 'go', 'package main // a-go', 'package main')
    saveCodeDraft('user-b', 'two-sum', 'python', 'print("b-py")', 'print(0)')
    saveCodeDraft('user-a', 'coin-change', 'python', 'print("a-coin")', 'print(0)')
    saveCodeDraft(undefined, 'two-sum', 'python', 'print("guest")', 'print(0)')

    expect(loadCodeDraft('user-a', 'two-sum', 'python')).toBe('print("a-py")')
    expect(loadCodeDraft('user-a', 'two-sum', 'go')).toBe('package main // a-go')
    expect(loadCodeDraft('user-b', 'two-sum', 'python')).toBe('print("b-py")')
    expect(loadCodeDraft('user-a', 'coin-change', 'python')).toBe('print("a-coin")')
    expect(loadCodeDraft(undefined, 'two-sum', 'python')).toBe('print("guest")')
  })

  it('removes storage entry when source reverts to default template or is cleared', () => {
    saveCodeDraft('user-a', 'two-sum', 'python', 'print(1)', 'print(0)')
    expect(window.localStorage.length).toBe(1)

    saveCodeDraft('user-a', 'two-sum', 'python', 'print(0)', 'print(0)')
    expect(loadCodeDraft('user-a', 'two-sum', 'python')).toBeUndefined()
    expect(window.localStorage.length).toBe(0)

    saveCodeDraft('user-a', 'two-sum', 'go', 'package main // edit', 'package main')
    clearCodeDraft('user-a', 'two-sum', 'go')
    expect(loadCodeDraft('user-a', 'two-sum', 'go')).toBeUndefined()
  })
})
