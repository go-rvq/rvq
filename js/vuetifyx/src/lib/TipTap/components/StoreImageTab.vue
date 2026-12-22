<script setup lang="ts">
// A tab of the image of the rich text: the images of a store of media
// (mediaStores.ts) — searched, as a grid of thumbnails, more as asked —; one
// clicked, the image of the form (its display address, its alternative
// text).
import {onMounted, ref, watch} from 'vue'
import {useVxMessages} from '@/lib/locale'
import {listOf, type MediaStore, type StoreItem} from './mediaStores'

const props = defineProps<{
  modelValue?: Record<string, any>
  store: MediaStore
  upload?: unknown
  t?: unknown
}>()
const emit = defineEmits<{'update:modelValue': [Record<string, any>]}>()

const vx = useVxMessages()
const q = ref('')
const items = ref<StoreItem[]>([])
const total = ref(0)
const busy = ref(false)
const error = ref('')

async function load(more = false) {
  busy.value = true
  error.value = ''
  try {
    const r = await listOf(props.store, q.value, more ? items.value.length : 0)
    items.value = more ? [...items.value, ...r.items] : r.items
    total.value = r.total
  } catch (e: any) {
    error.value = String(e && e.message ? e.message : e)
  } finally {
    busy.value = false
  }
}

let timer: any
watch(q, () => {
  clearTimeout(timer)
  timer = setTimeout(() => load(), 300)
})
onMounted(() => load())

function choose(it: StoreItem) {
  emit('update:modelValue', {...(props.modelValue || {}), src: it.url, alt: (props.modelValue && props.modelValue.alt) || it.alt || it.name})
}
</script>

<template>
  <div class="vx-tiptap-store-tab" :data-tiptap-store="store.name">
    <v-text-field
      v-model="q"
      :label="vx.mediaStoreSearch"
      prepend-inner-icon="mdi-magnify"
      density="compact"
      variant="outlined"
      hide-details
      clearable
      class="mb-2"
      data-tiptap-store-search
    />
    <v-alert v-if="error" type="error" variant="tonal" density="compact" class="mb-2">{{ error }}</v-alert>
    <div v-if="!busy && !items.length && !error" class="text-body-2 text-medium-emphasis pa-4 text-center">{{ vx.mediaStoreEmpty }}</div>
    <div class="vx-tiptap-store-grid">
      <button
        v-for="it in items"
        :key="it.path"
        type="button"
        class="vx-tiptap-store-item"
        :class="{chosen: modelValue && modelValue.src === it.url}"
        :title="it.name"
        data-tiptap-store-item
        @click="choose(it)"
      >
        <img :src="it.thumb || it.url" :alt="it.alt || it.name" loading="lazy" />
        <span class="text-caption text-truncate">{{ it.name }}</span>
      </button>
    </div>
    <v-progress-linear v-if="busy" indeterminate color="primary" class="mt-2" />
    <div v-if="items.length < total && !busy" class="d-flex justify-center mt-2">
      <v-btn variant="text" size="small" data-tiptap-store-more @click="load(true)">{{ vx.mediaStoreMore }}</v-btn>
    </div>
  </div>
</template>

<style scoped>
.vx-tiptap-store-tab {
  width: 100%;
  min-width: 310px;
}
.vx-tiptap-store-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(96px, 1fr));
  gap: 8px;
  max-height: 320px;
  overflow: auto;
}
.vx-tiptap-store-item {
  display: flex;
  flex-direction: column;
  gap: 2px;
  padding: 4px;
  border: 2px solid transparent;
  border-radius: 6px;
  background: none;
  cursor: pointer;
  min-width: 0;
}
.vx-tiptap-store-item.chosen,
.vx-tiptap-store-item:focus-visible {
  border-color: rgb(var(--v-theme-primary));
}
.vx-tiptap-store-item img {
  width: 100%;
  height: 72px;
  object-fit: contain;
  background: rgba(var(--v-theme-on-surface), 0.04);
  border-radius: 4px;
}
</style>
