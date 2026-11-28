<template>
  <draggable
    :list="list"
    :item-key="itemKey"
    :animation="150"
    :force-fallback="true"
    :fallback-on-body="true"
    :disabled="disabled"
    handle=".vx-sortable-list__handle"
    ghost-class="vx-sortable-list__ghost"
    tag="div"
    class="vx-sortable-list"
    :class="{ 'vx-sortable-list--divided': divided }"
    @end="changed"
  >
    <template #item="{ element }">
      <div class="vx-sortable-list__item d-flex align-center py-1" :data-id="element[itemKey]">
        <!-- the handle, at its start: the only place that drags (a touch
             there drags, not scrolls — on a phone too) -->
        <span v-if="!disabled" class="vx-sortable-list__handle me-2">
          <v-icon size="small" icon="mdi-drag" />
        </span>
        <div class="vx-sortable-list__content flex-grow-1">
          <slot name="item" :item="element">{{ element[titleKey] }}</slot>
        </div>
      </div>
    </template>
  </draggable>
</template>

<script setup lang="ts">
// A flat list whose items are dragged and dropped in another place — never
// into another (a tree: vx-tree-draggable) —: after each drop, "change" with
// the keys of the items in their new order (the items themselves, in
// "update:items").
import draggable from 'vuedraggable'
import { ref, watch } from 'vue'

defineOptions({ name: 'VxSortableList' })

const props = withDefaults(
  defineProps<{
    items: any[]
    itemKey?: string
    titleKey?: string
    disabled?: boolean
    // a line between the items
    divided?: boolean
  }>(),
  { itemKey: 'id', titleKey: 'title', disabled: false, divided: false }
)

const emit = defineEmits<{
  (e: 'change', keys: any[]): void
  (e: 'update:items', items: any[]): void
}>()

const list = ref<any[]>([...(props.items || [])])
watch(
  () => props.items,
  (v) => (list.value = [...(v || [])])
)

const changed = () => {
  emit('update:items', list.value)
  emit(
    'change',
    list.value.map((i) => i[props.itemKey])
  )
}

defineExpose({ list, changed })
</script>

<style scoped>
.vx-sortable-list__handle {
  cursor: grab;
  touch-action: none;
}
.vx-sortable-list--divided > .vx-sortable-list__item + .vx-sortable-list__item {
  border-top: thin solid rgba(var(--v-border-color), var(--v-border-opacity));
}
.vx-sortable-list__ghost {
  opacity: 0.4;
}
</style>
