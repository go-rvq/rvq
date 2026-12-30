// A file of the diff browser (@gad-lang/git-vuetify's DiffFile), as far as a
// comparison of settings makes one.
export interface DiffFile {
  path: string
  status?: string
  language?: string
  old?: string
  new?: string
  editKey?: string
}

/** statusOf is as folders compared: put in, taken out, changed. */
export const statusOf = (old: string, current: string) => (!old ? 'A' : !current ? 'D' : 'M')
