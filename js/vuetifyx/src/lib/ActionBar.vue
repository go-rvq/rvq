<template>
  <div ref="bar" class="vx-action-bar" :class="{ 'vx-action-bar--tight': tight }">
    <slot />
    <v-btn
      v-show="outCount > 0"
      ref="more"
      class="vx-action-bar__more"
      icon="mdi-dots-vertical"
      variant="text"
      :title="moreLabel"
      :aria-label="moreLabel"
      aria-haspopup="menu"
      :aria-expanded="open"
      @click.stop="toggle"
    />
    <!-- the items out of the bar: the same ones, moved here (Teleport), at
    the body so no box of the bar clips it -->
    <Teleport to="body">
      <v-card
        v-show="open && outCount > 0"
        ref="panelCard"
        class="vx-action-bar__overflow"
        role="menu"
        elevation="8"
        :style="pos"
        @click="clicked"
      />
    </Teleport>
  </div>
</template>

<script setup lang="ts">
// A row of actions that does not cut them: what does not fit in its width
// goes, from the end, to a menu (⋮) at its end — the same components, moved
// (vx-action-bar-item), each with its state —; the pinned ones never (the one
// in evidence, its icon alone while some are out). Its width is the room its
// box gives it, not its content's: measured as it changes.
import { computed, nextTick, onBeforeUnmount, onMounted, provide, ref, shallowReactive } from 'vue'

import { ActionBarItem, actionBarKey, split } from '@/lib/action-bar'

const props = withDefaults(defineProps<{ moreLabel?: string; gap?: number }>(), {
  moreLabel: 'More',
  gap: 4
})

const bar = ref<HTMLElement | null>(null)
const more = ref<any>(null)
const panelCard = ref<any>(null)
const panel = ref<HTMLElement | null>(null)
// shallow: an item's out stays its ref (a reactive one would unwrap it)
const items = shallowReactive<ActionBarItem[]>([])
const open = ref(false)
const tight = ref(false)
const pos = ref<Record<string, string>>({})
let seq = 0

const outCount = computed(() => items.filter((it) => it.out.value).length)

// the button of the menu: its width when shown (40, an icon's, before it
// is measured)
const moreWidth = () => {
  const el = more.value?.$el as HTMLElement | undefined
  return (el && el.offsetWidth) || 40
}

// a layout a frame, however many asked it: every item back in the bar and
// measured there (its width now: the styles, the fonts loaded after it was
// first); not all fitting, the pinned ones by their icons alone (tight) and
// measured so; still not, which go out — all before the frame is painted
let pending = false
let frame = 0
const layout = () => {
  if (pending) {
    return
  }
  pending = true
  frame = requestAnimationFrame(async () => {
    unlabel()
    for (const it of items) {
      it.out.value = false
    }
    tight.value = false
    await nextTick()
    pending = false
    if (!bar.value) {
      return
    }
    const measure = (only?: (it: ActionBarItem) => boolean) => {
      for (const it of items) {
        if (it.measure && (!only || only(it))) {
          it.width = it.measure()
        }
      }
    }
    measure()
    const avail = bar.value.clientWidth
    if (items.reduce((s, it) => s + it.width + props.gap, 0) - props.gap > avail) {
      tight.value = true
      await nextTick()
      measure((it) => it.pinned)
    }
    const out = split(items, avail, moreWidth() + props.gap, props.gap)
    for (const it of items) {
      it.out.value = out.has(it)
    }
    if (!out.size) {
      open.value = false
    } else if (open.value) {
      // laid out again with the menu open (an item registered, the bar
      // resized): its names, taken off above, back
      await nextTick()
      labels()
    }
  })
}

provide(actionBarKey, {
  register(it) {
    const item = { ...it, seq: seq++, width: 0 }
    items.push(item)
    layout()
    return item
  },
  unregister(item) {
    const i = items.indexOf(item)
    if (i >= 0) {
      items.splice(i, 1)
    }
    layout()
  },
  layout,
  panel,
  tight
})

const place = () => {
  const el = more.value?.$el as HTMLElement | undefined
  if (!el) {
    return
  }
  const r = el.getBoundingClientRect()
  pos.value = { top: `${r.bottom + 4}px`, right: `${Math.max(window.innerWidth - r.right, 8)}px` }
}

// labels names, in the menu, the actions of an icon alone — by their label
// or their title (their tooltip's text) —, a span of their own; none in the
// bar
const LABEL = 'vx-action-bar__label'
const unlabel = () => {
  for (const el of [bar.value, panel.value]) {
    el?.querySelectorAll('.' + LABEL).forEach((x) => x.remove())
  }
}
const labels = () => {
  panel.value?.querySelectorAll(':scope > .vx-action-bar__item').forEach((it) => {
    const btn = it.querySelector('.v-btn, button, a') as HTMLElement | null
    if (!btn || btn.querySelector('.' + LABEL) || (btn.innerText ?? btn.textContent ?? '').trim() !== '') {
      return
    }
    const name = btn.getAttribute('aria-label') || btn.getAttribute('title') || ''
    if (name) {
      const span = document.createElement('span')
      span.className = LABEL
      span.textContent = name
      ;(btn.querySelector('.v-btn__content') || btn).after(span)
    }
  })
}

const toggle = async () => {
  open.value = !open.value
  if (open.value) {
    place()
    await nextTick()
    labels()
  }
}

// a click on an item closes the menu — not on one that opens its own (a
// menu: aria-haspopup), which would lose where it opens from
const clicked = (e: MouseEvent) => {
  const t = e.target as HTMLElement | null
  if (t && t.closest('[aria-haspopup]')) {
    return
  }
  open.value = false
}

const outside = (e: Event) => {
  if (!open.value) {
    return
  }
  const t = e.target as Node
  const moreEl = more.value?.$el as HTMLElement | undefined
  if (panel.value?.contains(t) || moreEl?.contains(t)) {
    return
  }
  // a menu of an item, opened over the page (an overlay): not out of it
  if (t instanceof Element && t.closest('.v-overlay')) {
    return
  }
  open.value = false
}
const esc = (e: KeyboardEvent) => {
  if (e.key === 'Escape') {
    open.value = false
  }
}
const resized = () => {
  open.value = false
}

let observer: ResizeObserver | null = null
onMounted(async () => {
  await nextTick()
  panel.value = (panelCard.value?.$el as HTMLElement) || null
  observer = new ResizeObserver(layout)
  if (bar.value) {
    observer.observe(bar.value)
  }
  document.addEventListener('pointerdown', outside, true)
  document.addEventListener('keydown', esc)
  window.addEventListener('resize', resized)
  // the styles and the fonts of the page, loaded after it: the widths again
  window.addEventListener('load', layout)
  document.fonts?.ready.then(layout)
  layout()
})

onBeforeUnmount(() => {
  observer?.disconnect()
  cancelAnimationFrame(frame)
  document.removeEventListener('pointerdown', outside, true)
  document.removeEventListener('keydown', esc)
  window.removeEventListener('resize', resized)
  window.removeEventListener('load', layout)
})

defineExpose({ items, open, tight, layout })
</script>

<style>
.vx-action-bar {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 4px;
  /* the room its box gives it, not its content's */
  flex: 1 1 0;
  min-width: 0;
  overflow: hidden;
}
.vx-action-bar > .vx-action-bar__item,
.vx-action-bar > .vx-action-bar__more {
  flex: 0 0 auto;
}
/* the button of the menu after the items (their order: the slot's) */
.vx-action-bar > .vx-action-bar__more {
  order: 2147483647;
}
.vx-action-bar > .vx-action-bar__item--grow,
.vx-action-bar > .vx-action-bar__item--grow > * {
  flex: 1 1 0;
  min-width: 0;
  display: flex;
  justify-content: flex-end;
}
/* in a toolbar (a dialog's, a drawer's): the title its own width, up to a
   half, the actions the rest — not the half each of Vuetify's title */
.v-toolbar__content:has(> .vx-action-bar) > .v-toolbar-title {
  flex: 0 1 auto;
  max-width: 50%;
}
/* the pinned ones while not all fit: a button of an icon and a title, its
   icon alone; what says it is wide (.vx-action-bar__wide: a user's name
   beside their avatar), not shown */
.vx-action-bar--tight > .vx-action-bar__item--pinned .v-btn:not(.v-btn--icon):has(> .v-btn__prepend) > .v-btn__content {
  display: none;
}
.vx-action-bar--tight > .vx-action-bar__item--pinned .v-btn:not(.v-btn--icon):has(> .v-btn__prepend) > .v-btn__prepend {
  margin-inline: 0;
}
.vx-action-bar--tight > .vx-action-bar__item--pinned .v-btn:not(.v-btn--icon):has(> .v-btn__prepend) {
  min-width: 0;
  padding-inline: 8px;
}
.vx-action-bar--tight > .vx-action-bar__item--pinned .vx-action-bar__wide {
  display: none !important;
}

/* over Vuetify's .v-card (relative) */
.v-card.vx-action-bar__overflow {
  position: fixed;
  z-index: 2400;
  display: flex;
  flex-direction: column;
  min-width: 200px;
  max-width: calc(100vw - 16px);
  max-height: 70vh;
  overflow-x: hidden;
  overflow-y: auto;
  padding: 4px 0;
}
/* an action in the menu: a line of it — its icon, its title (an icon's
   alone: its label) */
.vx-action-bar__overflow > .vx-action-bar__item {
  display: flex;
  flex-direction: column;
}
.vx-action-bar__overflow > .vx-action-bar__item .v-btn {
  display: flex !important;
  justify-content: flex-start;
  width: 100% !important;
  height: 40px !important;
  min-width: 0;
  border-radius: 0;
  padding: 0 16px;
  text-transform: none;
  letter-spacing: normal;
}
.vx-action-bar__overflow > .vx-action-bar__item .v-btn .v-btn__content {
  justify-content: flex-start;
}
.vx-action-bar__overflow > .vx-action-bar__item .v-btn .v-btn__prepend {
  margin-inline: 0 12px;
}
/* the name of an action of an icon alone (its label, its title): beside it
   (labels(), a span of its own — Vuetify's ::after is its overlay) */
.vx-action-bar__overflow > .vx-action-bar__item .v-btn .vx-action-bar__label {
  margin-inline-start: 12px;
  font-size: 0.875rem;
  font-weight: 400;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
</style>
