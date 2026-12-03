<template>
  <Teleport :to="panel || 'body'" :disabled="!out || !panel || grow">
    <div
      ref="el"
      class="vx-action-bar__item"
      :class="{ 'vx-action-bar__item--pinned': pinned, 'vx-action-bar__item--grow': grow }"
      :style="{ order }"
    >
      <slot />
    </div>
  </Teleport>
</template>

<script setup lang="ts">
// An action of a vx-action-bar: in its row while it fits, in its menu when
// not — the same component, moved (Teleport), its state kept. Out of a bar,
// just its content.
import { inject, onBeforeUnmount, onMounted, ref } from 'vue'

import { ActionBarItem, actionBarKey } from '@/lib/action-bar'

// grow: it takes the room the others leave (a bar of its own inside: the
// actions of a portal) — never out, its width none of the bar's count
const props = withDefaults(defineProps<{ pinned?: boolean; priority?: number; grow?: boolean }>(), {
  pinned: false,
  priority: 0,
  grow: false
})

const ctx = inject(actionBarKey, null)
const el = ref<HTMLElement | null>(null)
const out = ref(false)
// its place in the menu: the slot's (the items go there in the order they go out)
const order = ref(0)
const panel = ctx ? ctx.panel : ref<HTMLElement | null>(null)
let item: ActionBarItem | null = null

// its width in the bar now (the bar measures it there)
const measure = () => (props.grow || !el.value ? 0 : el.value.offsetWidth)

// its width changed while in the bar (its label, its styles loaded): the bar
// again — not while out, where it is not the bar's
let last = -1
let observer: ResizeObserver | null = null
onMounted(() => {
  if (!ctx) {
    return
  }
  item = ctx.register({ pinned: props.pinned || props.grow, priority: props.priority, out, measure })
  order.value = item.seq
  observer = new ResizeObserver(() => {
    if (out.value || !el.value) {
      return
    }
    // against the width it was seen with last (a pinned one is its icon's
    // alone while some are out: the bar's own doing, not again)
    const w = el.value.offsetWidth
    if (w !== last) {
      const first = last < 0
      last = w
      if (!first) {
        ctx.layout()
      }
    }
  })
  if (el.value) {
    observer.observe(el.value)
  }
})

onBeforeUnmount(() => {
  observer?.disconnect()
  if (ctx && item) {
    ctx.unregister(item)
  }
})

defineExpose({ out })
</script>
