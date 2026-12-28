import {
  applyFollowHighlights,
  captureSelectionAnchor,
  collectTextSegments,
  createRangeForOffsets,
  rangeForAnchor,
} from './anchor'

function buildFixture(): HTMLElement {
  const container = document.createElement('div')
  container.innerHTML = '<p>第一段 <strong>重点内容</strong> 结尾。</p><p>第二段用于划词。</p>'
  document.body.appendChild(container)
  return container
}

afterEach(() => {
  document.body.innerHTML = ''
})

describe('selection anchors', () => {
  it('captures trimmed text with UTF-16 plain-text offsets and context', () => {
    const container = buildFixture()
    const strongText = container.querySelector('strong')!.firstChild as Text
    const range = document.createRange()
    range.setStart(strongText, 1)
    range.setEnd(strongText, 3)
    const anchor = captureSelectionAnchor(container, range, 4)
    expect(anchor).not.toBeNull()
    expect(anchor!.selected_text).toBe('点内')
    expect(anchor!.start_offset).toBe(5)
    expect(anchor!.end_offset).toBe(7)
    expect(anchor!.prefix).toBe('一段 重')
    expect(anchor!.suffix).toBe('容 结尾')
    expect(container.textContent!.slice(anchor!.start_offset, anchor!.end_offset)).toBe(anchor!.selected_text)
  })

  it('adjusts offsets when the selection includes surrounding whitespace', () => {
    const container = buildFixture()
    const textNode = container.querySelector('p')!.firstChild as Text
    const range = document.createRange()
    range.setStart(textNode, 3)
    range.setEnd(textNode, 4)
    const anchor = captureSelectionAnchor(container, range, 3)
    expect(anchor).toBeNull()
  })

  it('rejects collapsed selections outside the container', () => {
    const container = buildFixture()
    const outside = document.createElement('p')
    outside.textContent = '外部文字'
    document.body.appendChild(outside)
    const range = document.createRange()
    range.setStart(outside.firstChild as Text, 0)
    range.setEnd(outside.firstChild as Text, 2)
    expect(captureSelectionAnchor(container, range)).toBeNull()
  })

  it('maps offsets back to DOM ranges and falls back to text search', () => {
    const container = buildFixture()
    const segments = collectTextSegments(container)
    const plain = container.textContent!
    expect(plain).toBe('第一段 重点内容 结尾。第二段用于划词。')
    const start = plain.indexOf('重点')
    const direct = createRangeForOffsets(segments, start, start + 2)
    expect(direct?.toString()).toBe('重点')
    const fallback = rangeForAnchor(container, { start_offset: 999, end_offset: 1001, selected_text: '划词' }, segments)
    expect(fallback?.toString()).toBe('划词')
    expect(
      applyFollowHighlights(container, [{ start_offset: start, end_offset: start + 2, selected_text: '重点' }]),
    ).toBeTypeOf('function')
  })
})
