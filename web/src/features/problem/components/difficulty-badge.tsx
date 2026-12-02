import { cn } from '../../../lib/utils'
import { difficultyLabels, difficultyStyles } from '../difficulty'

export function DifficultyBadge({
  difficulty,
  className,
}: {
  difficulty: keyof typeof difficultyLabels
  className?: string
}) {
  return (
    <span
      className={cn(
        'rounded-full px-2 py-0.5 text-xs leading-5',
        difficultyStyles[difficulty] ?? difficultyStyles.DIFFICULTY_UNSPECIFIED,
        className,
      )}
    >
      {difficultyLabels[difficulty] ?? difficultyLabels.DIFFICULTY_UNSPECIFIED}
    </span>
  )
}
