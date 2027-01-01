// A month as a value: yyyy-MM.

/** isMonth says v is a month. */
export const isMonth = (v: unknown): v is string => typeof v === 'string' && /^\d{4}-(0[1-9]|1[0-2])$/.test(v)

const write = (year: number, month0: number) => `${String(year).padStart(4, '0')}-${String(month0 + 1).padStart(2, '0')}`

/** thisMonth is the current month, where the browser is. */
export function thisMonth(now = new Date()): string {
  return write(now.getFullYear(), now.getMonth())
}

/** monthPlus is the month n months after m (before, when negative). */
export function monthPlus(m: string, n: number): string {
  const [y, mm] = m.split('-').map(Number)
  const all = y * 12 + mm - 1 + n
  return write(Math.floor(all / 12), ((all % 12) + 12) % 12)
}

/** monthName is the month m by name, and its year; names from January on. */
export function monthName(m: string, names: string[]): string {
  const [y, mm] = m.split('-')
  const name = names[Number(mm) - 1] ?? mm
  return `${name.charAt(0).toUpperCase()}${name.slice(1)} ${y}`
}
