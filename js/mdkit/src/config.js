// The configuration of mdkit, for the page (configure): the class of a text
// as it is shown (its look: textStyle) — the editors' and their previews' —,
// and the words of the editors when no component is given its own (by
// editor: rich, markdown, table, footnote, card; else window.mdkitWords, or
// window.hermonWords: a site of hermon's).
export const config = { textClass: 'mdkit-text', words: null, cardSearch: null, linkTitle: null, sheetsHelp: '', formulasHelp: '' }

// configure sets what options says (textClass, words, cardSearch: the search
// of the link card picker, linkTitle: the title of a page of another site,
// sheetsHelp: the guide of the Sheets, the table builder's help;
// formulasHelp: the guide of the formulas, the formula panel's).
export function configure(options = {}) {
  if (options.textClass) config.textClass = options.textClass
  if (options.words) config.words = options.words
  if (options.cardSearch) config.cardSearch = options.cardSearch
  if (options.linkTitle) config.linkTitle = options.linkTitle
  if (options.sheetsHelp) config.sheetsHelp = options.sheetsHelp
  if (options.formulasHelp) config.formulasHelp = options.formulasHelp
  return config
}

// wordsOf is the words of the editor name (rich, markdown, table, footnote).
export function wordsOf(name) {
  const all = config.words || (typeof window !== 'undefined' && (window.mdkitWords || window.hermonWords)) || {}
  return all[name] || {}
}
