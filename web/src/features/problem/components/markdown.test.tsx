import { render, screen } from '@testing-library/react'
import { expect, it } from 'vitest'
import { ProblemMarkdown } from './markdown'

it('renders headings, inline code, and GFM tables', () => {
  const source = [
    '## 题目背景',
    '',
    '返回数组 `nums` 中两数之和。',
    '',
    '| 参数 | 说明 |',
    '| --- | --- |',
    '| `target` | 目标和 |',
  ].join('\n')

  render(<ProblemMarkdown content={source} />)

  expect(screen.getByRole('heading', { level: 2, name: '题目背景' })).toBeInTheDocument()
  expect(screen.getByText('nums').tagName).toBe('CODE')
  const table = screen.getByRole('table')
  expect(table).toBeInTheDocument()
  expect(screen.getByRole('columnheader', { name: '参数' })).toBeInTheDocument()
  expect(screen.getByRole('cell', { name: '目标和' })).toBeInTheDocument()
})

it('does not render raw HTML or script tags', () => {
  const source = [
    '普通段落',
    '',
    '<script>window.__xss = true</script>',
    '',
    '<div data-raw="injected">raw</div>',
  ].join('\n')

  const { container } = render(<ProblemMarkdown content={source} />)

  expect(screen.getByText('普通段落')).toBeInTheDocument()
  expect(container.querySelector('script')).toBeNull()
  expect(container.querySelector('[data-raw="injected"]')).toBeNull()
})

it('lazily loads KaTeX to render math expressions', async () => {
  const { container } = render(<ProblemMarkdown content={'满足 $a + b = c$。'} />)

  expect(await screen.findByText((_, node) => Boolean(node?.classList.contains('katex')))).toBeInTheDocument()
  expect(container.querySelector('.katex')).not.toBeNull()
})
