import { cn } from '../../../lib/utils'
import type { ProblemMode } from '../submission'
import type { Language } from './source-editor'

type RunOptionsProps = {
  modes: readonly ProblemMode[]
  mode: ProblemMode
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
  onModeChange: (mode: ProblemMode) => void
  onLanguageChange: (language: Language) => void
  onSampleNumberChange: (sampleNumber: number) => void
  onGoModeChange: (mode: 'free' | 'all') => void
  onCustomInputChange: (value: string) => void
}

function SegmentedRadioGroup<T extends string | number>({
  label,
  value,
  options,
  disabled,
  onChange,
}: {
  label: string
  value: T
  options: readonly { value: T; label: string }[]
  disabled: boolean
  onChange: (next: T) => void
}) {
  return (
    <div className="flex flex-wrap items-center gap-2 text-sm text-muted">
      <span>{label}</span>
      <div
        role="radiogroup"
        aria-label={label}
        className="inline-flex flex-wrap items-center rounded-lg border border-line-strong bg-panel p-0.5"
      >
        {options.map((option) => {
          const checked = option.value === value
          return (
            <button
              key={String(option.value)}
              type="button"
              role="radio"
              aria-checked={checked}
              disabled={disabled}
              onClick={() => onChange(option.value)}
              className={cn(
                'rounded-md px-2.5 py-1 text-xs transition-colors disabled:opacity-50',
                checked
                  ? 'bg-accent-soft font-medium text-accent'
                  : 'text-muted hover:text-ink',
              )}
            >
              {option.label}
            </button>
          )
        })}
      </div>
    </div>
  )
}

const modeOptions: readonly { value: ProblemMode; label: string }[] = [
  { value: 'function', label: '核心代码' },
  { value: 'stdin_stdout', label: 'ACM' },
]

const languageOptions: readonly { value: Language; label: string }[] = [
  { value: 'python', label: 'Python' },
  { value: 'go', label: 'Go' },
]

const goModeOptions: readonly { value: 'free' | 'all'; label: string }[] = [
  { value: 'free', label: '自由运行' },
  { value: 'all', label: '全部样例' },
]

export function RunOptions({
  modes,
  mode,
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
  onModeChange,
  onLanguageChange,
  onSampleNumberChange,
  onGoModeChange,
  onCustomInputChange,
}: RunOptionsProps) {
  const isFunctionMode = mode === 'function'
  const showModeToggle = modes.length > 1
  const customModeLabel = isFunctionMode ? '自定义输入' : '自由运行'
  const pythonSampleOptions: { value: number; label: string }[] = [
    { value: 0, label: customModeLabel },
    ...Array.from({ length: totalSamples }, (_, index) => ({
      value: index + 1,
      label: `样例 ${index + 1}`,
    })),
  ]
  const resolvedGoModeOptions: readonly { value: 'free' | 'all'; label: string }[] = isFunctionMode
    ? [{ value: 'free', label: '自定义输入' }, goModeOptions[1]]
    : goModeOptions

  return (
    <>
      <div className={`flex flex-wrap items-center gap-x-5 gap-y-2 bg-canvas px-4 py-2.5 sm:px-5 ${isFreeRun ? '' : 'rounded-b-2xl'}`}>
        {showModeToggle && (
          <SegmentedRadioGroup
            label="模式"
            value={mode}
            options={modeOptions.filter((option) => modes.includes(option.value))}
            disabled={pending || submitting}
            onChange={onModeChange}
          />
        )}
        <SegmentedRadioGroup
          label="语言"
          value={language}
          options={languageOptions}
          disabled={pending || submitting}
          onChange={onLanguageChange}
        />
        {hasSamples && language === 'python' && (
          <SegmentedRadioGroup
            label="试跑方式"
            value={sampleNumber}
            options={pythonSampleOptions}
            disabled={pending}
            onChange={onSampleNumberChange}
          />
        )}
        {hasSamples && language === 'go' && (
          <SegmentedRadioGroup
            label="试跑方式"
            value={goMode}
            options={resolvedGoModeOptions}
            disabled={pending}
            onChange={onGoModeChange}
          />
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
            placeholder={isFunctionMode ? '输入测试参数（格式同样例输入）' : '留空则传入空标准输入'}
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
