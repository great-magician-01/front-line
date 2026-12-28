export interface SelectionAnchor {
  selected_text: string
  prefix: string
  suffix: string
  start_offset: number
  end_offset: number
}

export interface AnchorLike {
  start_offset: number
  end_offset: number
  selected_text: string
}

function selectionInside(container: HTMLElement, range: Range): boolean {
  if (range.collapsed) return false
  const ancestor = range.commonAncestorContainer
  if (ancestor === container) return true
  return container.contains(ancestor)
}

export function captureSelectionAnchor(
  container: HTMLElement,
  range: Range,
  contextLength = 48,
): SelectionAnchor | null {
  if (!selectionInside(container, range)) return null
  const pre = document.createRange()
  pre.selectNodeContents(container)
  pre.setEnd(range.startContainer, range.startOffset)
  const rawStart = pre.toString().length
  const raw = range.toString()
  const trimmedStart = raw.trimStart()
  const selected = trimmedStart.trimEnd()
  if (!selected) return null
  const leading = raw.length - trimmedStart.length
  const start = rawStart + leading
  const end = start + selected.length
  const plain = container.textContent ?? ''
  if (start < 0 || end > plain.length + 1 || end <= start) return null
  return {
    selected_text: selected,
    prefix: plain.slice(Math.max(0, start - contextLength), start),
    suffix: plain.slice(end, end + contextLength),
    start_offset: start,
    end_offset: end,
  }
}

export function captureWindowSelection(container: HTMLElement, contextLength = 48): SelectionAnchor | null {
  const selection = window.getSelection()
  if (!selection || selection.rangeCount === 0) return null
  return captureSelectionAnchor(container, selection.getRangeAt(0), contextLength)
}

export interface TextSegment {
  node: Text
  start: number
  end: number
}

export function collectTextSegments(container: HTMLElement): TextSegment[] {
  const segments: TextSegment[] = []
  const walker = document.createTreeWalker(container, NodeFilter.SHOW_TEXT)
  let offset = 0
  let node = walker.nextNode()
  while (node) {
    const textNode = node as Text
    const length = textNode.data.length
    if (length > 0) {
      segments.push({ node: textNode, start: offset, end: offset + length })
      offset += length
    }
    node = walker.nextNode()
  }
  return segments
}

export function createRangeForOffsets(segments: TextSegment[], start: number, end: number): Range | null {
  if (start < 0 || end <= start) return null
  let startNode: Text | null = null
  let startOffset = 0
  let endNode: Text | null = null
  let endOffset = 0
  for (const segment of segments) {
    if (!startNode && start >= segment.start && start < segment.end) {
      startNode = segment.node
      startOffset = start - segment.start
    }
    if (end > segment.start && end <= segment.end) {
      endNode = segment.node
      endOffset = end - segment.start
      break
    }
  }
  if (!startNode || !endNode) return null
  const range = document.createRange()
  range.setStart(startNode, startOffset)
  range.setEnd(endNode, endOffset)
  return range
}

export function rangeForAnchor(container: HTMLElement, anchor: AnchorLike, segments?: TextSegment[]): Range | null {
  const list = segments ?? collectTextSegments(container)
  const plain = container.textContent ?? ''
  const direct = createRangeForOffsets(list, anchor.start_offset, anchor.end_offset)
  if (direct && plain.slice(anchor.start_offset, anchor.end_offset) === anchor.selected_text) return direct
  // Fallback: locate the selected text nearest to the recorded offset if rendering whitespace differs.
  if (anchor.selected_text) {
    const all = plain.indexOf(anchor.selected_text)
    if (all >= 0) {
      let best = all
      let cursor = plain.indexOf(anchor.selected_text, all + 1)
      while (cursor >= 0) {
        if (Math.abs(cursor - anchor.start_offset) < Math.abs(best - anchor.start_offset)) best = cursor
        cursor = plain.indexOf(anchor.selected_text, cursor + 1)
      }
      return createRangeForOffsets(list, best, best + anchor.selected_text.length)
    }
  }
  return direct
}

interface HighlightRegistry {
  set(name: string, highlight: unknown): void
  delete(name: string): void
}

type HighlightConstructor = new (...ranges: Range[]) => unknown

const HIGHLIGHT_NAME = 'fl-follow'

export function applyFollowHighlights(
  container: HTMLElement,
  anchors: AnchorLike[],
  name = HIGHLIGHT_NAME,
): () => void {
  const css = (globalThis as { CSS?: { highlights?: HighlightRegistry } }).CSS
  const registry = css?.highlights
  const HighlightCtor = (globalThis as { Highlight?: HighlightConstructor }).Highlight
  if (!registry || !HighlightCtor) return () => {}
  const segments = collectTextSegments(container)
  const ranges: Range[] = []
  for (const anchor of anchors) {
    const range = rangeForAnchor(container, anchor, segments)
    if (range) ranges.push(range)
  }
  if (ranges.length === 0) {
    registry.delete(name)
    return () => {}
  }
  const highlight = new HighlightCtor(...ranges)
  registry.set(name, highlight)
  return () => {
    registry.delete(name)
  }
}
