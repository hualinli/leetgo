import type { Language } from './source-editor'

type RunOptionsProps = {
  language: Language
  sampleNumber: number
  goMode: 'free' | 'all'
  hasSamples: boolean
  totalSamples: number
  isFreeRun: boolean
  customInput: string
  customInputTruncated?: boolean
  pending: boolean
  submitting: boolean
  onLanguageChange: (language: Language) => void
  onSampleNumberChange: (sampleNumber: number) => void
  onGoModeChange: (mode: 'free' | 'all') => void
  onCustomInputChange: (value: string) => void
}

export function RunOptions({
  language,
  sampleNumber,
  goMode,
  hasSamples,
  totalSamples,
  isFreeRun,
  customInput,
  customInputTruncated,
  pending,
  submitting,
  onLanguageChange,
  onSampleNumberChange,
  onGoModeChange,
  onCustomInputChange,
}: RunOptionsProps) {
  return (
    <>
      <div className={`flex flex-wrap items-center gap-x-5 gap-y-2 bg-canvas px-4 py-2.5 sm:px-5 ${isFreeRun ? '' : 'rounded-b-2xl'}`}>
        <label className="flex items-center gap-2 text-sm text-muted">
          语言
          <select
            value={language}
            disabled={pending || submitting}
            onChange={(event) => {
              onLanguageChange(event.target.value === 'go' ? 'go' : 'python')
            }}
            className="rounded-lg border border-line-strong bg-panel px-2.5 py-1.5 text-ink"
          >
            <option value="python">Python</option>
            <option value="go">Go</option>
          </select>
        </label>
        {hasSamples && language === 'python' && (
          <label className="flex items-center gap-2 text-sm text-muted">
            试跑方式
            <select
              value={sampleNumber}
              disabled={pending}
              onChange={(event) => {
                onSampleNumberChange(Number(event.target.value))
              }}
              className="rounded-lg border border-line-strong bg-panel px-2.5 py-1.5 text-ink"
            >
              <option value={0}>自由运行</option>
              {Array.from({ length: totalSamples }, (_, index) => (
                <option key={index + 1} value={index + 1}>样例 {index + 1}</option>
              ))}
            </select>
          </label>
        )}
        {hasSamples && language === 'go' && (
          <label className="flex items-center gap-2 text-sm text-muted">
            试跑方式
            <select
              value={goMode}
              disabled={pending}
              onChange={(event) => {
                onGoModeChange(event.target.value === 'all' ? 'all' : 'free')
              }}
              className="rounded-lg border border-line-strong bg-panel px-2.5 py-1.5 text-ink"
            >
              <option value="free">自由运行</option>
              <option value="all">全部样例</option>
            </select>
          </label>
        )}
      </div>
      {isFreeRun && (
        <div className="rounded-b-2xl border-t border-line bg-canvas px-4 py-2.5 sm:px-5">
          <label htmlFor="custom-stdin" className="block text-sm text-muted">
            自定义输入
          </label>
          <textarea
            id="custom-stdin"
            rows={3}
            value={customInput}
            disabled={pending || submitting}
            onChange={(event) => {
              onCustomInputChange(event.target.value)
            }}
            placeholder="留空则传入空标准输入"
            spellCheck={false}
            className="mt-1.5 w-full rounded-lg border border-line-strong bg-panel px-3 py-2 font-mono text-sm text-ink placeholder:text-muted focus:border-accent focus:outline-none disabled:opacity-50"
          />
          {customInputTruncated && (
            <p className="mt-1 text-xs text-muted">该失败输入超过 4 KiB 已截断，重跑结果仅供参考。</p>
          )}
        </div>
      )}
    </>
  )
}
