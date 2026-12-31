import { Eye, NotebookPen, Pencil, Save, Trash2 } from 'lucide-react'
import { useEffect, useRef, useState, type KeyboardEvent } from 'react'
import { Button } from '../../../components/ui/button'
import { cn, formatDateTime } from '../../../lib/utils'
import { useProblemNote, useSaveProblemNote } from '../user-practice'
import { ProblemMarkdown } from './markdown'

const MAX_NOTE_BYTES = 64 * 1024
const AUTOSAVE_DELAY_MS = 1200

function utf8ByteLength(text: string) {
  return new TextEncoder().encode(text).length
}

export function ProblemNotePanel({
  slug,
  accountId,
  onLoginRequired,
}: {
  slug: string
  accountId?: string
  onLoginRequired: () => void
}) {
  const noteQuery = useProblemNote(slug, accountId, Boolean(accountId))
  const saveNote = useSaveProblemNote(slug, accountId)

  const serverContent = noteQuery.data?.note?.content ?? ''
  const serverUpdatedAt = noteQuery.data?.note?.updatedAt
  const [draftState, setDraftState] = useState<{ base: string; value: string; dirty: boolean }>({
    base: serverContent,
    value: serverContent,
    dirty: false,
  })
  const [mode, setMode] = useState<'edit' | 'preview'>('edit')
  const saveTimerRef = useRef<number | null>(null)

  // 当服务端首次加载完成且本地尚未编辑时同步草稿内容。
  if (draftState.base !== serverContent && !draftState.dirty) {
    setDraftState({ base: serverContent, value: serverContent, dirty: false })
  }

  const content = draftState.value
  const bytes = utf8ByteLength(content)
  const overLimit = bytes > MAX_NOTE_BYTES
  const hasUnsavedChanges = draftState.dirty && content !== serverContent

  const latestMutateRef = useRef(saveNote.mutate)
  useEffect(() => {
    latestMutateRef.current = saveNote.mutate
  }, [saveNote.mutate])

  useEffect(() => {
    if (saveTimerRef.current !== null) {
      window.clearTimeout(saveTimerRef.current)
      saveTimerRef.current = null
    }
    if (!accountId || !hasUnsavedChanges || overLimit) return
    saveTimerRef.current = window.setTimeout(() => {
      latestMutateRef.current(content, {
        onSuccess: (res) => {
          const persisted = res.note?.content ?? ''
          setDraftState((prev) => (
            prev.value === content
              ? { base: persisted, value: persisted, dirty: false }
              : { ...prev, base: persisted }
          ))
        },
      })
    }, AUTOSAVE_DELAY_MS)
    return () => {
      if (saveTimerRef.current !== null) {
        window.clearTimeout(saveTimerRef.current)
        saveTimerRef.current = null
      }
    }
  }, [accountId, content, hasUnsavedChanges, overLimit])

  if (!accountId) {
    return (
      <div className="flex flex-col items-center gap-3 px-5 py-12 text-center sm:px-7">
        <NotebookPen className="size-8 text-muted" aria-hidden="true" />
        <p className="text-sm text-muted">登录后可为每道题记录个人解题思路、复杂度分析与错题复盘笔记（支持 Markdown 与公式）。</p>
        <Button type="button" variant="secondary" size="sm" onClick={onLoginRequired}>
          登录后写笔记
        </Button>
      </div>
    )
  }

  if (noteQuery.isPending) {
    return <p role="status" className="px-5 py-12 text-center text-sm text-muted">正在加载个人笔记…</p>
  }

  if (noteQuery.isError) {
    return (
      <div className="flex flex-col items-center gap-3 px-5 py-12 text-center">
        <p role="alert" className="text-sm text-danger">加载个人笔记失败，请稍后重试。</p>
        <Button type="button" variant="secondary" size="sm" onClick={() => { void noteQuery.refetch() }}>
          重新加载
        </Button>
      </div>
    )
  }

  function handleSaveNow(targetContent = content) {
    if (utf8ByteLength(targetContent) > MAX_NOTE_BYTES) return
    if (saveTimerRef.current !== null) {
      window.clearTimeout(saveTimerRef.current)
      saveTimerRef.current = null
    }
    saveNote.mutate(targetContent, {
      onSuccess: (res) => {
        const persisted = res.note?.content ?? ''
        setDraftState({ base: persisted, value: persisted, dirty: false })
      },
    })
  }

  function handleTextareaKeyDown(event: KeyboardEvent<HTMLTextAreaElement>) {
    if ((event.metaKey || event.ctrlKey) && event.key.toLowerCase() === 's') {
      event.preventDefault()
      handleSaveNow()
    }
  }

  return (
    <div className="space-y-4 px-5 py-5 sm:px-7">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <div role="group" aria-label="笔记视图切换" className="inline-flex rounded-lg border border-line bg-canvas p-0.5">
          <button
            type="button"
            aria-pressed={mode === 'edit'}
            onClick={() => setMode('edit')}
            className={cn(
              'inline-flex items-center gap-1.5 rounded-md px-2.5 py-1 text-xs font-medium transition-colors',
              mode === 'edit' ? 'bg-panel text-ink shadow-xs' : 'text-muted hover:text-ink',
            )}
          >
            <Pencil className="size-3.5" aria-hidden="true" />
            编辑
          </button>
          <button
            type="button"
            aria-pressed={mode === 'preview'}
            onClick={() => setMode('preview')}
            className={cn(
              'inline-flex items-center gap-1.5 rounded-md px-2.5 py-1 text-xs font-medium transition-colors',
              mode === 'preview' ? 'bg-panel text-ink shadow-xs' : 'text-muted hover:text-ink',
            )}
          >
            <Eye className="size-3.5" aria-hidden="true" />
            预览
          </button>
        </div>

        <div className="flex flex-wrap items-center gap-2">
          <span role="status" className="text-xs text-muted">
            {saveNote.isPending
              ? '正在保存…'
              : saveNote.isError
                ? '保存失败，请重试'
                : hasUnsavedChanges
                  ? '有未保存修改（停止输入自动保存）'
                  : serverUpdatedAt
                    ? `已保存 · ${formatDateTime(serverUpdatedAt)}`
                    : '尚未保存笔记'}
          </span>
          {content.trim().length > 0 && (
            <Button
              type="button"
              variant="ghost"
              size="sm"
              disabled={saveNote.isPending}
              onClick={() => handleSaveNow('')}
            >
              <Trash2 className="size-3.5" aria-hidden="true" />
              清空
            </Button>
          )}
          <Button
            type="button"
            variant="secondary"
            size="sm"
            disabled={saveNote.isPending || overLimit || !hasUnsavedChanges}
            onClick={() => handleSaveNow()}
          >
            <Save className="size-3.5" aria-hidden="true" />
            保存
          </Button>
        </div>
      </div>

      {overLimit && (
        <p role="alert" className="rounded-lg border border-danger/30 bg-danger-soft px-3 py-2 text-xs text-danger">
          笔记内容已超过 64 KiB 上限，请精简后再保存。
        </p>
      )}

      {mode === 'edit' ? (
        <div className="space-y-2">
          <textarea
            aria-label="个人笔记正文"
            value={content}
            onChange={(e) => setDraftState((prev) => ({ ...prev, value: e.target.value, dirty: true }))}
            onKeyDown={handleTextareaKeyDown}
            rows={14}
            placeholder={'记录这道题的关键思路、边界坑点与时间/空间复杂度…\n\n支持 Markdown、代码块与 KaTeX 数学公式（如 $O(n \\log n)$）。按 Ctrl/Cmd + S 可立即保存。'}
            className="w-full resize-y rounded-xl border border-line-strong bg-canvas p-3.5 font-mono text-sm leading-6 text-ink placeholder:text-muted focus:border-accent focus:outline-none focus:ring-2 focus:ring-accent-soft"
          />
          <div className="flex items-center justify-between text-xs text-muted">
            <span>支持 Markdown / KaTeX，仅本人可见</span>
            <span className={cn('font-mono tabular-nums', overLimit && 'text-danger')}>
              {(bytes / 1024).toFixed(1)} / 64.0 KiB
            </span>
          </div>
        </div>
      ) : (
        <div className="min-h-[16rem] rounded-xl border border-line bg-canvas p-4">
          {content.trim() ? (
            <ProblemMarkdown content={content} />
          ) : (
            <p className="py-10 text-center text-sm text-muted">暂无笔记内容，切换到「编辑」开始记录。</p>
          )}
        </div>
      )}
    </div>
  )
}
