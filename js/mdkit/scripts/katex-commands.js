// bun scripts/katex-commands.js: src/math-commands.js — the commands KaTeX
// draws, by name (for the suggestion of a command it does not know:
// math-errors.js) — made of its docs (the copy of the user docs,
// _sources/katex), each one asked to the KaTeX of the editors.
import { readFileSync, writeFileSync } from 'node:fs'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'
import katex from 'katex'

const here = dirname(fileURLToPath(import.meta.url))
const docs = join(here, '../../../admin/userdocs/user_docs/_sources/katex/v' + katex.version)

/** known says KaTeX knows the command (\name), whatever it asks after it. */
export function known(command) {
  for (const latex of [command, `\\text{${command}}`]) {
    try {
      katex.renderToString(latex, { throwOnError: true, strict: 'ignore' })
      return true
    } catch (e) {
      if (!String(e.rawMessage || '').startsWith('Undefined control sequence')) return true
    }
  }
  return false
}

if (import.meta.main) {
  const text = ['supported.md', 'support_table.md'].map((f) => readFileSync(join(docs, f), 'utf8')).join('\n')
  const names = [...new Set([...text.matchAll(/\\([A-Za-z]{2,})/g)].map((m) => m[1]))].filter((n) => known('\\' + n)).sort()
  writeFileSync(join(here, '../src/math-commands.js'),
    `// The commands KaTeX ${katex.version} draws, by name (generated: bun scripts/katex-commands.js)\n` +
    `export const commands = '${names.join(' ')}'.split(' ')\n`)
  console.log(names.length + ' commands')
}
