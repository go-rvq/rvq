// A value as the text a comparison keeps it by: a text itself, any other JSON
// ("" none).

export function parseText(s: string, text: boolean): any {
  if (text) return s
  if (!s) return null
  try {
    return JSON.parse(s)
  } catch (e) {
    return s
  }
}

export function writeText(v: any, text: boolean): string {
  if (v == null) return ''
  return text && typeof v !== 'object' ? String(v) : JSON.stringify(v)
}

const sorted = (_: string, v: any) => (v && typeof v === 'object' && !Array.isArray(v)
  ? Object.fromEntries(Object.entries(v).sort(([a], [b]) => (a < b ? -1 : 1))) : v)

/** sameText says two of them are of the same value. */
export function sameText(a: string, b: string, text: boolean): boolean {
  return a === b || (!text && JSON.stringify(parseText(a, false), sorted) === JSON.stringify(parseText(b, false), sorted))
}

const isRecord = (v: any) => v && typeof v === 'object' && !Array.isArray(v)

/** filled is v with what it does not say as by has it: a record's, all the way
 * down. */
export function filled(v: any, by: any): any {
  if (v == null) return by === undefined ? v : JSON.parse(JSON.stringify(by))
  if (!isRecord(v) || !isRecord(by)) return v
  const out: Record<string, any> = {...v}
  for (const k of Object.keys(by)) out[k] = filled(v[k], by[k])
  return out
}
