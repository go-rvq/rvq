<script setup lang="ts">
import { computed, ref } from 'vue'

// A filter item that presents its options as a checkbox tree. The options are
// flat paths ("PageOptions", "PageOptions.Layout", "Tags[0].Name"); this builds
// the tree from them, and the selected values are the chosen paths.

class Item {
  text: string = ''
  value: string = ''
  unknown?: boolean
}

class Model {
  options: Item[] = []
  valuesAre: string[] = []
  modifier: String = 'in'
}

const props = defineProps<{
  translations: any
}>()

const model = defineModel<Model>()

if (!model.value) {
  model.value = new Model()
}
if (!model.value.options) {
  model.value.options = []
}
if (!model.value.valuesAre) {
  model.value.valuesAre = []
}
if (!model.value.modifier) {
  model.value.modifier = 'in'
}

// The text of an option is its labels, from the top, joined by LABEL_SEP —
// "Configurações › Página › Margens › Superior" —: the tree is the trail, so a
// node shows its own label (the last) and a chip of its own key (the last
// segment of its path: "top"), not repeated when it is its label; an unknown
// option (Item.unknown: a field recorded, no longer of the form) shows its key
// in a chip of the warning's color, its label beside it while a translation
// still has one. The
// search finds a node by any of its labels or its whole path.
const LABEL_SEP = ' › '

interface TreeNode {
  title: string
  value: string
  key: string
  labels: string[]
  unknown: boolean
  children?: TreeNode[]
}

// splitPath breaks "a.b[0].c" into ["a","b","b[0]","b[0].c"] cumulative segments,
// so each level of the tree is a valid path to the value at that level.
function segments(path: string): { title: string; full: string }[] {
  const out: { title: string; full: string }[] = []
  // tokens split on '.', but a '[n]' stays attached to its field.
  const parts = path.split('.')
  let acc = ''
  for (const p of parts) {
    // p may be "field" or "field[0]" or "field[0][1]"
    const m = p.match(/^([^[]*)((\[\d+\])*)$/)
    const name = m ? m[1] : p
    const idx = m ? m[2] : ''
    if (name) {
      acc = acc ? acc + '.' + name : name
      out.push({ title: name, full: acc })
    }
    if (idx) {
      // one node per index segment
      for (const im of idx.matchAll(/\[(\d+)\]/g)) {
        acc = acc + '[' + im[1] + ']'
        out.push({ title: '[' + im[1] + ']', full: acc })
      }
    }
  }
  return out
}

// labelsOf are the labels of an option's text; none when its text is its
// path (no labels given).
function labelsOf(opt: Item): string[] {
  if (!opt.text || opt.text === opt.value) return []
  return opt.text.split(LABEL_SEP)
}

const tree = computed<TreeNode[]>(() => {
  const roots: TreeNode[] = []
  const byPath = new Map<string, TreeNode>()
  const textOf = new Map<string, string[]>()
  const unknownOf = new Set<string>()
  for (const opt of model.value!.options) {
    textOf.set(opt.value, labelsOf(opt))
    if (opt.unknown) unknownOf.add(opt.value)
  }
  for (const opt of model.value!.options) {
    const segs = segments(opt.value)
    let parent: TreeNode[] = roots
    for (const s of segs) {
      let node = byPath.get(s.full)
      if (!node) {
        const labels = textOf.get(s.full) || []
        node = { title: labels.length ? labels[labels.length - 1] : s.title, value: s.full, key: s.title, labels, unknown: unknownOf.has(s.full) }
        byPath.set(s.full, node)
        parent.push(node)
      }
      if (!node.children) node.children = []
      parent = node.children
    }
  }
  // drop empty children arrays so leaves are leaves
  byPath.forEach((n) => {
    if (n.children && n.children.length === 0) delete n.children
  })
  return roots
})

// search: a node is found by its labels or its path ("top", "Superior")
const search = ref('')
function filterNode(_value: string, query: string, item?: any): boolean {
  const n: TreeNode | undefined = item?.raw
  if (!n || !query) return true
  const q = query.toLowerCase()
  return n.value.toLowerCase().includes(q) || n.labels.some((l) => l.toLowerCase().includes(q))
}

const selected = computed<string[]>({
  get: () => model.value!.valuesAre || [],
  set: (v) => {
    model.value!.valuesAre = v
  }
})
</script>

<template>
  <div>
    <v-text-field
      v-model="search"
      density="compact"
      variant="outlined"
      hide-details
      clearable
      prepend-inner-icon="mdi-magnify"
      :placeholder="translations?.search || 'Search'"
      class="mb-2"
    />
    <v-treeview
      :items="tree"
      item-value="value"
      item-title="title"
      select-strategy="independent"
      selectable
      open-all
      density="compact"
      :search="search"
      :custom-filter="filterNode"
      v-model:selected="selected"
    >
      <template #title="{ item }">
        <div class="d-flex align-center flex-wrap ga-1">
          <!-- an unknown field — recorded, no longer of the form —: its key in a
               chip of the warning's color, its label beside it while a
               translation still has it -->
          <template v-if="item.unknown">
            <span v-if="item.labels && item.labels.length">{{ item.title }}</span>
            <v-chip size="x-small" variant="flat" color="warning" label class="font-monospace">
              {{ item.key }}
            </v-chip>
          </template>
          <template v-else>
            <span>{{ item.title }}</span>
            <v-chip v-if="item.title !== item.key" size="x-small" variant="tonal" label class="font-monospace">
              {{ item.key }}
            </v-chip>
          </template>
        </div>
      </template>
    </v-treeview>
  </div>
</template>
