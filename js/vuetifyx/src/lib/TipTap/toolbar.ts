// The bar of a small editor (the property toolbar): the names of its extensions.

// kit are the extensions no bar leaves out.
const kit = ['base-kit', 'vxCompareMarks']

/** inToolbar says the extension name is of the bar of those names (none, all):
 * the history by its own name, undoRedo the one TipTap gives it. */
export function inToolbar(name: string | undefined, names?: string[]): boolean {
  if (!names?.length || kit.includes(name ?? '')) return true
  return names.includes(name === 'undoRedo' ? 'history' : name ?? '')
}
