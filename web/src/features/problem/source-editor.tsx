import { go } from '@codemirror/lang-go'
import { python } from '@codemirror/lang-python'
import { indentUnit } from '@codemirror/language'
import { Compartment, EditorState } from '@codemirror/state'
import { oneDark } from '@codemirror/theme-one-dark'
import { basicSetup, EditorView } from 'codemirror'
import { useEffectEvent, useLayoutEffect, useRef, useState } from 'react'

export type Language = 'python' | 'go'

const layout = EditorView.theme({
  '&': { height: '18rem', borderRadius: 'inherit', fontSize: '0.875rem' },
  '&.cm-focused': { outline: 'none' },
  '.cm-scroller': { borderRadius: 'inherit', fontFamily: 'var(--font-mono)', lineHeight: '1.6' },
  '.cm-content': { padding: '0.75rem 0' },
  '.cm-line': { padding: '0 0.75rem' },
})

type SourceEditorProps = {
  initialSource: string
  language: Language
  readOnly: boolean
  onChange: (source: string) => void
}

export function SourceEditor({ initialSource, language, readOnly, onChange }: SourceEditorProps) {
  const host = useRef<HTMLDivElement>(null)
  const editor = useRef<EditorView>(null)
  const [doc] = useState(initialSource)
  const [editability] = useState(() => new Compartment())
  const reportSourceChange = useEffectEvent(onChange)
  const label = language === 'go' ? 'Go 源码' : 'Python 源码'

  useLayoutEffect(() => {
    const view = new EditorView({
      parent: host.current ?? undefined,
      doc,
      extensions: [
        basicSetup,
        oneDark,
        layout,
        language === 'go' ? go() : python(),
        indentUnit.of(language === 'go' ? '\t' : '    '),
        EditorState.tabSize.of(4),
        EditorView.contentAttributes.of({ 'aria-label': label }),
        editability.of([]),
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

  return (
    <div className="min-w-0 text-sm text-muted">
      {label}
      <div ref={host} className="mt-2 rounded-xl border border-line focus-within:border-accent/60" />
    </div>
  )
}
