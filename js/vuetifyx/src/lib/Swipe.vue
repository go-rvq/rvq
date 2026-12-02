<template>
  <div class="vx-swipe" :class="{ 'vx-swipe--moving': dx !== 0 }">
    <!-- what a swipe to the right does, under the content it uncovers -->
    <div v-if="dx > 0" class="vx-swipe__action vx-swipe__action--right" :class="'bg-' + rightColor">
      <v-icon v-if="rightIcon" :icon="rightIcon" size="small" />
      <span v-if="rightLabel" class="ms-2">{{ rightLabel }}</span>
    </div>
    <!-- and to the left -->
    <div v-if="dx < 0" class="vx-swipe__action vx-swipe__action--left" :class="'bg-' + leftColor">
      <span v-if="leftLabel" class="me-2">{{ leftLabel }}</span>
      <v-icon v-if="leftIcon" :icon="leftIcon" size="small" />
    </div>
    <div
      ref="content"
      class="vx-swipe__content"
      :style="{ transform: dx ? `translateX(${dx}px)` : undefined, transition: tracking ? 'none' : 'transform .15s' }"
      @pointerdown="down"
      @pointermove="move"
      @pointerup="up"
      @pointercancel="reset"
      @click.capture="click"
    >
      <slot />
    </div>
  </div>
</template>

<script setup lang="ts">
// A content swiped to a side — by the mouse or a finger —: past the
// threshold, "swipe-right" or "swipe-left" (the side it went to), the action
// of that side under it while it moves (its icon, its label, its color). A
// side with no icon nor label is not swiped to. A vertical move scrolls, as
// ever; a click after a swipe is not a click.
import { ref } from 'vue'

const props = withDefaults(
  defineProps<{
    rightIcon?: string
    rightLabel?: string
    rightColor?: string
    leftIcon?: string
    leftLabel?: string
    leftColor?: string
    // threshold: the part of its width it goes to act (0.3), at least 64px
    threshold?: number
    disabled?: boolean
  }>(),
  {
    rightIcon: '',
    rightLabel: '',
    rightColor: 'primary',
    leftIcon: '',
    leftLabel: '',
    leftColor: 'error',
    threshold: 0.3,
    disabled: false
  }
)

const emit = defineEmits<{ (e: 'swipe-right'): void; (e: 'swipe-left'): void }>()

const content = ref<HTMLElement>()
const dx = ref(0)
const tracking = ref(false)
let startX = 0
let startY = 0
// null: not told yet; true, a horizontal move (a swipe); false, a scroll
let horizontal: boolean | null = null
let swiped = false

const canRight = () => !!(props.rightIcon || props.rightLabel)
const canLeft = () => !!(props.leftIcon || props.leftLabel)

const down = (e: PointerEvent) => {
  if (props.disabled || e.button !== 0) {
    return
  }
  startX = e.clientX
  startY = e.clientY
  horizontal = null
  tracking.value = true
}

const move = (e: PointerEvent) => {
  if (!tracking.value) {
    return
  }
  const x = e.clientX - startX
  const y = e.clientY - startY
  if (horizontal === null) {
    if (Math.abs(x) < 8 && Math.abs(y) < 8) {
      return
    }
    horizontal = Math.abs(x) > Math.abs(y)
    if (!horizontal) {
      tracking.value = false
      return
    }
    content.value?.setPointerCapture?.(e.pointerId)
  }
  if ((x > 0 && !canRight()) || (x < 0 && !canLeft())) {
    dx.value = 0
    return
  }
  dx.value = x
}

const limit = () => Math.max(64, (content.value?.offsetWidth || 0) * props.threshold)

const up = () => {
  if (!tracking.value) {
    return
  }
  const x = dx.value
  if (horizontal) {
    swiped = x !== 0
    if (x >= limit()) {
      emit('swipe-right')
    } else if (-x >= limit()) {
      emit('swipe-left')
    }
  }
  reset()
}

const reset = () => {
  tracking.value = false
  horizontal = null
  dx.value = 0
}

const click = (e: MouseEvent) => {
  if (swiped) {
    swiped = false
    e.stopPropagation()
    e.preventDefault()
  }
}
</script>

<style scoped>
.vx-swipe {
  position: relative;
  overflow: hidden;
  width: 100%;
}
.vx-swipe__content {
  position: relative;
  touch-action: pan-y;
  background: rgb(var(--v-theme-surface));
}
.vx-swipe--moving .vx-swipe__content {
  user-select: none;
}
.vx-swipe__action {
  position: absolute;
  inset: 0;
  display: flex;
  align-items: center;
  padding: 0 16px;
}
.vx-swipe__action--right {
  justify-content: flex-start;
}
.vx-swipe__action--left {
  justify-content: flex-end;
}
</style>
