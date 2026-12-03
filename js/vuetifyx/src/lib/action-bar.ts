// The parts of a vx-action-bar its items (vx-action-bar-item) share.
import { InjectionKey, Ref } from 'vue'

// ActionBarItem is an item as its bar sees it: its place (seq, the order it
// was registered in, the order of the slot), its width when last in the bar,
// whether it never goes out (pinned), the one kept before the others
// (priority, higher first), and out — whether it is in the menu.
export interface ActionBarItem {
  seq: number
  width: number
  pinned: boolean
  priority: number
  out: Ref<boolean>
  // measure is its width in the bar now (0: none of the bar's count)
  measure?: () => number
}

export interface ActionBarContext {
  register(item: Omit<ActionBarItem, 'seq' | 'width'>): ActionBarItem
  unregister(item: ActionBarItem): void
  // layout: which go out again (an item's width changed)
  layout(): void
  // the element of the menu the items out go to (null before it is mounted)
  panel: Ref<HTMLElement | null>
  // tight: not all fitting — the pinned ones by their icons alone
  tight: Ref<boolean>
}

export const actionBarKey: InjectionKey<ActionBarContext> = Symbol('vx-action-bar')

// split is which items go out to the menu: all in when they fit in avail;
// else the pinned ones and, in order of priority (then of the slot), the
// others while they fit beside the button of the menu (more) — the first
// that does not fit and all after it out (no gaps filled: the order kept).
export function split(items: ActionBarItem[], avail: number, more: number, gap: number): Set<ActionBarItem> {
  const out = new Set<ActionBarItem>()
  const sum = (xs: ActionBarItem[]) => xs.reduce((s, it) => s + it.width + gap, 0)
  if (sum(items) - gap <= avail) {
    return out
  }
  let budget = avail - more - sum(items.filter((it) => it.pinned))
  const others = items
    .filter((it) => !it.pinned)
    .sort((a, b) => b.priority - a.priority || a.seq - b.seq)
  let full = false
  for (const it of others) {
    if (!full && it.width + gap <= budget) {
      budget -= it.width + gap
      continue
    }
    full = true
    out.add(it)
  }
  return out
}
