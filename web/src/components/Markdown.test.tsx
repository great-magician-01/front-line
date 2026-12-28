import { render } from '@testing-library/react'
import { Markdown } from './Markdown'

describe('Markdown renderer', () => {
  it('renders safe markdown and forces external links to open safely', () => {
    const { container } = render(
      <Markdown
        content={'## 标题\n\n这是 **重点**，详见 [报告](https://example.com/a)。\n\n- 条目一\n- 条目二'}
        className="article-body"
      />,
    )
    expect(container.querySelector('h2')?.textContent).toBe('标题')
    expect(container.querySelector('strong')?.textContent).toBe('重点')
    expect(container.querySelectorAll('li')).toHaveLength(2)
    const link = container.querySelector('a')!
    expect(link.getAttribute('href')).toBe('https://example.com/a')
    expect(link.getAttribute('target')).toBe('_blank')
    expect(link.getAttribute('rel')).toContain('noopener')
  })

  it('strips scripts, raw html and javascript links', () => {
    const content = [
      '正常文字',
      '',
      '<script>window.__xss = 1</script>',
      '',
      '<img src=x onerror="alert(1)">',
      '',
      '[危险链接](javascript:alert(1))',
      '',
      '[数据链接](data:text/html,hi)',
      '',
      '[安全链接](https://example.com/ok)',
    ].join('\n')
    const { container } = render(<Markdown content={content} className="article-body" />)
    expect(container.querySelector('script')).toBeNull()
    expect(container.querySelector('img')).toBeNull()
    const links = [...container.querySelectorAll('a')]
    expect(links.some((a) => (a.getAttribute('href') || '').toLowerCase().startsWith('javascript:'))).toBe(false)
    expect(links.some((a) => (a.getAttribute('href') || '').toLowerCase().startsWith('data:'))).toBe(false)
    expect(links.some((a) => a.getAttribute('href') === 'https://example.com/ok')).toBe(true)
    expect((window as unknown as { __xss?: number }).__xss).toBeUndefined()
  })

  it('renders nothing for empty content', () => {
    const { container } = render(<Markdown content="   " />)
    expect(container.firstChild).toBeNull()
  })
})
