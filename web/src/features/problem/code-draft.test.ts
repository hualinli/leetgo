import { describe, expect, it } from 'vitest'
import {
  clearCodeDraft,
  loadCodeDraft,
  loadPreferredMode,
  saveCodeDraft,
  savePreferredMode,
} from './code-draft'

describe('code draft storage', () => {
  it('isolates drafts by account, problem slug, mode, and language', () => {
    saveCodeDraft('user-a', 'two-sum', 'stdin_stdout', 'python', 'print("a-acm-py")', 'print(0)')
    saveCodeDraft('user-a', 'two-sum', 'function', 'python', 'class Solution: pass', 'default')
    saveCodeDraft('user-a', 'two-sum', 'stdin_stdout', 'go', 'package main // a-go', 'package main')
    saveCodeDraft('user-b', 'two-sum', 'stdin_stdout', 'python', 'print("b-py")', 'print(0)')
    saveCodeDraft('user-a', 'coin-change', 'stdin_stdout', 'python', 'print("a-coin")', 'print(0)')
    saveCodeDraft(undefined, 'two-sum', 'stdin_stdout', 'python', 'print("guest")', 'print(0)')

    expect(loadCodeDraft('user-a', 'two-sum', 'stdin_stdout', 'python')).toBe('print("a-acm-py")')
    expect(loadCodeDraft('user-a', 'two-sum', 'function', 'python')).toBe('class Solution: pass')
    expect(loadCodeDraft('user-a', 'two-sum', 'stdin_stdout', 'go')).toBe('package main // a-go')
    expect(loadCodeDraft('user-b', 'two-sum', 'stdin_stdout', 'python')).toBe('print("b-py")')
    expect(loadCodeDraft('user-a', 'coin-change', 'stdin_stdout', 'python')).toBe('print("a-coin")')
    expect(loadCodeDraft(undefined, 'two-sum', 'stdin_stdout', 'python')).toBe('print("guest")')
  })

  it('removes storage entry when source reverts to default template or is cleared', () => {
    saveCodeDraft('user-a', 'two-sum', 'stdin_stdout', 'python', 'print(1)', 'print(0)')
    expect(window.localStorage.length).toBe(1)

    saveCodeDraft('user-a', 'two-sum', 'stdin_stdout', 'python', 'print(0)', 'print(0)')
    expect(loadCodeDraft('user-a', 'two-sum', 'stdin_stdout', 'python')).toBeUndefined()
    expect(window.localStorage.length).toBe(0)

    saveCodeDraft('user-a', 'two-sum', 'function', 'go', 'func f() {}', 'func default() {}')
    clearCodeDraft('user-a', 'two-sum', 'function', 'go')
    expect(loadCodeDraft('user-a', 'two-sum', 'function', 'go')).toBeUndefined()
  })

  it('persists preferred mode defaulting to function', () => {
    expect(loadPreferredMode()).toBe('function')
    savePreferredMode('stdin_stdout')
    expect(loadPreferredMode()).toBe('stdin_stdout')
    savePreferredMode('function')
    expect(loadPreferredMode()).toBe('function')
  })
})
