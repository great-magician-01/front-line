import ReactMarkdown, { type Components } from 'react-markdown'
import remarkGfm from 'remark-gfm'
import rehypeSanitize, { defaultSchema } from 'rehype-sanitize'

const sanitizeSchema = {
  ...defaultSchema,
  tagNames: [
    'p',
    'br',
    'h1',
    'h2',
    'h3',
    'h4',
    'h5',
    'h6',
    'strong',
    'em',
    'del',
    'blockquote',
    'ul',
    'ol',
    'li',
    'a',
    'code',
    'pre',
    'hr',
    'table',
    'thead',
    'tbody',
    'tr',
    'th',
    'td',
  ],
  attributes: {
    a: ['href', 'title'],
    th: ['align'],
    td: ['align'],
  },
  protocols: {
    href: ['http', 'https'],
    src: [],
    cite: [],
  },
  clobber: ['name', 'id', 'className', 'style'],
  clobberPrefix: 'fl-',
  strip: ['script', 'style', 'iframe', 'object', 'embed', 'form', 'svg', 'math', 'template', 'input', 'button'],
}

const markdownComponents: Components = {
  a: ({ node: _node, ...props }) => <a {...props} target="_blank" rel="noopener noreferrer nofollow" />,
}

interface MarkdownProps {
  content: string
  className?: string
}

export function Markdown({ content, className = 'brief-copy' }: MarkdownProps) {
  if (!content || !content.trim()) return null
  return (
    <div className={className}>
      <ReactMarkdown
        remarkPlugins={[remarkGfm]}
        rehypePlugins={[[rehypeSanitize, sanitizeSchema]]}
        components={markdownComponents}
      >
        {content}
      </ReactMarkdown>
    </div>
  )
}
