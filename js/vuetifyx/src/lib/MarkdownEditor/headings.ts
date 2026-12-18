// markdownHeadings are the headings of a text of Markdown (ATX: # … ######),
// out of its blocks of code (``` or ~~~): their level, text and line (from 0).
export interface MarkdownHeading {
  level: number
  text: string
  line: number
}

export function markdownHeadings(text: string): MarkdownHeading[] {
  const out: MarkdownHeading[] = []
  let fence = ''
  text.split('\n').forEach((raw, line) => {
    const f = /^\s{0,3}(`{3,}|~{3,})/.exec(raw)
    if (f) {
      if (!fence) fence = f[1][0]
      else if (f[1][0] === fence) fence = ''
      return
    }
    if (fence) return
    const m = /^\s{0,3}(#{1,6})\s+(.*?)\s*#*\s*$/.exec(raw)
    if (m && m[2]) out.push({level: m[1].length, text: m[2], line})
  })
  return out
}
