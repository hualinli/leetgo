import { useEffect, useState, type ComponentProps } from 'react'
import ReactMarkdown, { type Components } from 'react-markdown'
import remarkGfm from 'remark-gfm'

type PluggableList = NonNullable<ComponentProps<typeof ReactMarkdown>['remarkPlugins']>

type MathPlugins = {
  remarkMath: PluggableList[number]
  rehypeKatex: PluggableList[number]
}

let mathPluginsCache: MathPlugins | null = null

const markdownComponents: Components = {
  h1: ({ children }) => (
    <h1 className="mt-6 mb-3 text-xl font-semibold tracking-tight text-ink first:mt-0">{children}</h1>
  ),
  h2: ({ children }) => (
    <h2 className="mt-6 mb-2.5 text-lg font-semibold tracking-tight text-ink first:mt-0">{children}</h2>
  ),
  h3: ({ children }) => (
    <h3 className="mt-5 mb-2 text-base font-semibold text-ink first:mt-0">{children}</h3>
  ),
  p: ({ children }) => (
    <p className="my-3 leading-7 text-ink first:mt-0 last:mb-0">{children}</p>
  ),
  ul: ({ children }) => (
    <ul className="my-3 list-disc space-y-1.5 pl-6 leading-7 text-ink">{children}</ul>
  ),
  ol: ({ children }) => (
    <ol className="my-3 list-decimal space-y-1.5 pl-6 leading-7 text-ink">{children}</ol>
  ),
  li: ({ children }) => <li className="leading-7">{children}</li>,
  blockquote: ({ children }) => (
    <blockquote className="my-4 border-l-2 border-accent-line bg-canvas py-1 pl-4 pr-3 text-muted">
      {children}
    </blockquote>
  ),
  pre: ({ children }) => (
    <pre className="my-4 overflow-x-auto rounded-xl border border-line bg-canvas p-3.5 font-mono text-sm leading-6 text-ink [&_code]:rounded-none [&_code]:border-0 [&_code]:bg-transparent [&_code]:p-0">
      {children}
    </pre>
  ),
  code: ({ children }) => (
    <code className="rounded bg-elevated px-1.5 py-0.5 font-mono text-[0.875em] text-ink">
      {children}
    </code>
  ),
  table: ({ children }) => (
    <div className="my-4 overflow-x-auto rounded-xl border border-line">
      <table className="w-full border-collapse text-left text-sm">{children}</table>
    </div>
  ),
  thead: ({ children }) => (
    <thead className="border-b border-line bg-elevated text-muted">{children}</thead>
  ),
  th: ({ children }) => <th className="px-3.5 py-2 font-medium">{children}</th>,
  td: ({ children }) => <td className="border-t border-line px-3.5 py-2 text-ink">{children}</td>,
  a: ({ href, children }) => (
    <a
      href={href}
      target="_blank"
      rel="noreferrer noopener"
      className="font-medium text-accent underline underline-offset-4 hover:text-accent-strong"
    >
      {children}
    </a>
  ),
  hr: () => <hr className="my-6 border-line" />,
}

export function ProblemMarkdown({ content }: { content: string }) {
  const hasMath = content.includes('$')
  const [mathPlugins, setMathPlugins] = useState<MathPlugins | null>(() =>
    hasMath ? mathPluginsCache : null,
  )

  useEffect(() => {
    if (!hasMath || mathPluginsCache) return
    let cancelled = false
    void Promise.all([
      import('remark-math'),
      import('rehype-katex'),
      import('katex/dist/katex.min.css'),
    ]).then(([remarkMathMod, rehypeKatexMod]) => {
      const loaded: MathPlugins = {
        remarkMath: remarkMathMod.default,
        rehypeKatex: rehypeKatexMod.default,
      }
      mathPluginsCache = loaded
      if (!cancelled) setMathPlugins(loaded)
    })
    return () => {
      cancelled = true
    }
  }, [hasMath])

  const activeMath = hasMath ? (mathPlugins ?? mathPluginsCache) : null
  const remarkPlugins: PluggableList = activeMath
    ? [remarkGfm, activeMath.remarkMath]
    : [remarkGfm]
  const rehypePlugins: PluggableList = activeMath ? [activeMath.rehypeKatex] : []

  return (
    <div className="min-w-0 wrap-break-word text-[15px]">
      <ReactMarkdown
        remarkPlugins={remarkPlugins}
        rehypePlugins={rehypePlugins}
        components={markdownComponents}
      >
        {content}
      </ReactMarkdown>
    </div>
  )
}
