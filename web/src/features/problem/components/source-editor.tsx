import { indentLess, indentMore } from '@codemirror/commands'
import { go } from '@codemirror/lang-go'
import { python } from '@codemirror/lang-python'
import { getIndentUnit, indentUnit } from '@codemirror/language'
import { Compartment, countColumn, EditorSelection, EditorState, Prec, type StateCommand } from '@codemirror/state'
import { keymap } from '@codemirror/view'
import { basicSetup, EditorView } from 'codemirror'
import { useEffectEvent, useLayoutEffect, useRef, useState } from 'react'

export type Language = 'python' | 'go'

const layout = EditorView.theme({
  '&': {
    height: 'clamp(14rem, 42dvh, 30rem)',
    fontSize: '0.875rem',
    backgroundColor: 'var(--color-panel)',
    color: 'var(--color-ink)',
  },
  '&.cm-focused': { outline: 'none' },
  '.cm-gutters': { backgroundColor: 'var(--color-canvas)', color: 'var(--color-muted)', borderColor: 'var(--color-line)' },
  // 选区绘制在文字下方，当前行的底色要透出选区。
  '.cm-activeLine': { backgroundColor: 'color-mix(in srgb, var(--color-elevated) 45%, transparent)' },
  '.cm-activeLineGutter': { backgroundColor: 'var(--color-elevated)' },
  '&.cm-focused > .cm-scroller > .cm-selectionLayer .cm-selectionBackground': {
    backgroundColor: 'var(--color-accent-line)',
  },
  '.cm-scroller': { fontFamily: 'var(--font-mono)', lineHeight: '1.6' },
  '.cm-content': { padding: '0.75rem 0' },
  '.cm-line': { padding: '0 0.75rem' },
  // CodeMirror 单独绘制浅色选区，选中文字使用深色正文色。
  '.cm-line::selection, .cm-line ::selection': { color: 'var(--color-ink)' },
  '.cm-tooltip': { backgroundColor: 'var(--color-panel)', borderColor: 'var(--color-line-strong)' },
  '.cm-tooltip-autocomplete > ul > li[aria-selected]': {
    backgroundColor: 'var(--color-accent-soft)',
    color: 'var(--color-ink)',
  },
})

type SourceEditorProps = {
  initialSource: string
  language: Language
  readOnly: boolean
  onChange: (source: string) => void
  onRunShortcut?: () => void
  onSubmitShortcut?: () => void
}

function isLineIndentSelection(state: EditorState): boolean {
  return state.selection.ranges.some((range) => {
    if (range.empty) return false
    const startLine = state.doc.lineAt(range.from)
    const endLine = state.doc.lineAt(range.to)
    return startLine.number !== endLine.number || (range.from === startLine.from && range.to === startLine.to)
  })
}

const tabIndentOrInsert: StateCommand = ({ state, dispatch }) => {
  if (state.readOnly) return false
  if (isLineIndentSelection(state)) return indentMore({ state, dispatch })
  const unit = state.facet(indentUnit)
  const step = getIndentUnit(state)
  dispatch(state.update(
    state.changeByRange((range) => {
      let insert = '\t'
      if (unit !== '\t') {
        const line = state.doc.lineAt(range.from)
        const col = countColumn(line.text, state.tabSize, range.from - line.from)
        insert = ' '.repeat(step - (col % step))
      }
      return {
        changes: { from: range.from, to: range.to, insert },
        range: EditorSelection.cursor(range.from + insert.length),
      }
    }),
    { scrollIntoView: true, userEvent: 'input' },
  ))
  return true
}

export function SourceEditor({
  initialSource,
  language,
  readOnly,
  onChange,
  onRunShortcut,
  onSubmitShortcut,
}: SourceEditorProps) {
  const host = useRef<HTMLDivElement>(null)
  const editor = useRef<EditorView>(null)
  const [doc] = useState(initialSource)
  const [editability] = useState(() => new Compartment())
  const reportSourceChange = useEffectEvent(onChange)
  const triggerRunShortcut = useEffectEvent(() => onRunShortcut?.())
  const triggerSubmitShortcut = useEffectEvent(() => onSubmitShortcut?.())
  const label = language === 'go' ? 'Go 源码' : 'Python 源码'

  useLayoutEffect(() => {
    const view = new EditorView({
      parent: host.current ?? undefined,
      doc,
      extensions: [
        basicSetup,
        layout,
        language === 'go' ? go() : python(),
        indentUnit.of(language === 'go' ? '\t' : '    '),
        EditorState.tabSize.of(4),
        EditorView.contentAttributes.of({ 'aria-label': label }),
        editability.of([]),
        keymap.of([{ key: 'Tab', run: tabIndentOrInsert, shift: indentLess }]),
        Prec.highest(
          keymap.of([
            {
              key: 'Mod-Enter',
              run: () => {
                triggerRunShortcut()
                return true
              },
            },
            {
              key: 'Mod-Shift-Enter',
              run: () => {
                triggerSubmitShortcut()
                return true
              },
            },
          ]),
        ),
        EditorView.updateListener.of((update) => {
          if (update.docChanged) reportSourceChange(update.state.doc.toString())
        }),
      ],
    })
    editor.current = view
    return () => {
      editor.current = null
      view.destroy()
    }
  }, [doc, editability, label, language])

  useLayoutEffect(() => {
    editor.current?.dispatch({ effects: editability.reconfigure([
      EditorState.readOnly.of(readOnly),
      EditorView.editable.of(!readOnly),
      EditorView.contentAttributes.of({ 'aria-readonly': String(readOnly) }),
    ]) })
  }, [editability, readOnly])

  return <div ref={host} className="min-w-0 border-y border-line focus-within:border-accent" />
}
