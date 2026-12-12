// $storage: the browser's localStorage in the templates of the pages
// (go-rvq/rvq#33) — what a template's expression cannot reach (Vue gives it
// none of the window): a choice kept by who uses a page (the tabs at the
// side or on top). Never an error: a private window, storage blocked, full,
// a read is null and a write nothing.
export interface Storage {
  get(key: string): string | null
  set(key: string, value: string): void
  remove(key: string): void
}

export function createStorage(s: () => globalThis.Storage = () => window.localStorage): Storage {
  return {
    get(key) {
      try {
        return s().getItem(key)
      } catch (e) {
        return null
      }
    },
    set(key, value) {
      try {
        s().setItem(key, value)
      } catch (e) {
        // not kept
      }
    },
    remove(key) {
      try {
        s().removeItem(key)
      } catch (e) {
        // not removed
      }
    }
  }
}
