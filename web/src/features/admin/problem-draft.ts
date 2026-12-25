import { z } from 'zod'

export const problemDifficulties = [
  'DIFFICULTY_EASY',
  'DIFFICULTY_MEDIUM',
  'DIFFICULTY_HARD',
] as const

export const problemModes = [
  'stdin_stdout',
  'function',
] as const

const testCaseSchema = z.object({ input: z.string(), expectedOutput: z.string() })

const contentDraftSchema = z.object({
  statementMd: z.string(),
  samples: z.array(testCaseSchema).min(1, '请至少保留一个样例。'),
  hiddenCases: z.array(testCaseSchema),
  edgeCases: z.array(testCaseSchema),
})

const draftSchema = contentDraftSchema.extend({
  title: z.string(),
  slug: z.string(),
  mode: z.enum(problemModes),
  difficulty: z.enum(problemDifficulties),
  tags: z.string(),
  timeLimitMs: z.string(),
  memoryLimitKb: z.string(),
  pythonTemplate: z.string(),
  goTemplate: z.string(),
  pythonDriver: z.string(),
  goDriver: z.string(),
})

const limit = z.string().refine(
  (value) => /^\d+$/.test(value) && Number(value) > 0 && Number(value) <= 2_147_483_647,
  '请输入有效的正整数。',
)

export const problemContentSchema = contentDraftSchema.extend({
  statementMd: z.string().refine((value) => value.trim() !== '', '请输入题面。'),
})

export const publishProblemSchema = draftSchema.extend({
  ...problemContentSchema.shape,
  title: z.string().trim().refine(
    (value) => value !== '' && Array.from(value).length <= 128,
    '标题须包含 1 到 128 个字符。',
  ),
  slug: z.string().trim().regex(/^[a-z0-9]+(-[a-z0-9]+)*$/, '请使用小写字母、数字和连字符。')
    .max(64, 'Slug 最多 64 个字符。'),
  timeLimitMs: limit,
  memoryLimitKb: limit,
}).superRefine((data, ctx) => {
  if (data.mode !== 'function') return
  const required: [keyof typeof data, string][] = [
    ['pythonTemplate', '核心代码模式需要填写 Python 起始模板。'],
    ['goTemplate', '核心代码模式需要填写 Go 起始模板。'],
    ['pythonDriver', '核心代码模式需要填写 Python Driver。'],
    ['goDriver', '核心代码模式需要填写 Go Driver。'],
  ]
  for (const [field, message] of required) {
    if (typeof data[field] !== 'string' || data[field].trim() === '') {
      ctx.addIssue({ code: 'custom', path: [field], message })
    }
  }
})

export type ProblemDraft = z.infer<typeof draftSchema>
export type ProblemContent = z.infer<typeof problemContentSchema>

export const newProblemDraft: ProblemDraft = {
  title: '',
  slug: '',
  mode: 'stdin_stdout',
  difficulty: 'DIFFICULTY_EASY',
  tags: '',
  statementMd: '',
  timeLimitMs: '2000',
  memoryLimitKb: '65536',
  samples: [{ input: '', expectedOutput: '' }],
  hiddenCases: [],
  edgeCases: [],
  pythonTemplate: '',
  goTemplate: '',
  pythonDriver: '',
  goDriver: '',
}

export function toCreateProblemRequest({
  pythonTemplate,
  goTemplate,
  pythonDriver,
  goDriver,
  ...draft
}: ProblemDraft) {
  return {
    ...draft,
    tags: draft.tags.split(/[,，]/).map((tag) => tag.trim()).filter(Boolean),
    timeLimitMs: Number(draft.timeLimitMs),
    memoryLimitKb: Number(draft.memoryLimitKb),
    templates: {
      ...(pythonTemplate.trim() && { python: pythonTemplate }),
      ...(goTemplate.trim() && { go: goTemplate }),
    },
    ...(draft.mode === 'function' && {
      drivers: {
        python: pythonDriver,
        go: goDriver,
      },
    }),
  }
}

function draftKey(userId: string) {
  return `leetgo.admin.problem-draft.v1:${userId}`
}

export function loadProblemDraft(userId: string | undefined): ProblemDraft | undefined {
  if (!userId) return
  try {
    const raw = window.localStorage.getItem(draftKey(userId))
    if (!raw) return
    const parsed: unknown = JSON.parse(raw)
    if (parsed && typeof parsed === 'object' && !Array.isArray(parsed)) {
      return draftSchema.safeParse({
        mode: 'stdin_stdout',
        pythonDriver: '',
        goDriver: '',
        hiddenCases: [],
        edgeCases: [],
        ...parsed,
      }).data
    }
  } catch {
    // 浏览器禁用存储或草稿损坏时，从空表单开始。
  }
}

export function saveProblemDraft(userId: string | undefined, draft: ProblemDraft | undefined): boolean {
  if (!userId) return false
  try {
    const key = draftKey(userId)
    if (draft) {
      window.localStorage.setItem(key, JSON.stringify(draft))
    } else {
      window.localStorage.removeItem(key)
    }
    return true
  } catch {
    return false
  }
}
