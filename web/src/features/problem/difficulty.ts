export const difficultyLabels = {
  DIFFICULTY_UNSPECIFIED: '未定级',
  DIFFICULTY_EASY: '简单',
  DIFFICULTY_MEDIUM: '中等',
  DIFFICULTY_HARD: '困难',
}

export const difficultyStyles: Record<keyof typeof difficultyLabels, string> = {
  DIFFICULTY_UNSPECIFIED: 'bg-elevated text-muted',
  DIFFICULTY_EASY: 'bg-accent-soft text-accent',
  DIFFICULTY_MEDIUM: 'bg-warning-soft text-warning',
  DIFFICULTY_HARD: 'bg-danger-soft text-danger',
}
