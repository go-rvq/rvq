<template>
  <div class="vx-dynamic-sheet">
    <!-- the header: a tree of groups over the columns (their names) -->
    <div class="d-flex align-center flex-wrap ga-2 mb-1">
      <div class="text-subtitle-2">{{ L.header }}</div>
      <v-spacer />
      <v-btn size="small" variant="tonal" prepend-icon="mdi-folder-plus-outline" data-act="group" @click="addGroup">{{ L.addGroup }}</v-btn>
      <v-menu>
        <template #activator="{props: p}">
          <v-btn v-bind="p" size="small" variant="tonal" prepend-icon="mdi-table-column-plus-after" :disabled="!unused.length" data-act="column">{{ L.addColumn }}</v-btn>
        </template>
        <v-list density="compact">
          <v-list-item v-for="c in unused" :key="c.name" :title="labelOf(c.name)" :subtitle="c.name" @click="addLeaf(c.name)" />
        </v-list>
      </v-menu>
      <v-btn size="small" variant="text" prepend-icon="mdi-restore" data-act="restore" @click="restore">{{ L.restore }}</v-btn>
    </div>
    <div class="text-caption text-medium-emphasis mb-2">{{ L.headerHint }}</div>
    <vx-tree-draggable :items="tree" item-key="id" leaf-key="leaf" icon-key="icon" @change="changed">
      <template #item="{item}">
        <template v-if="item.leaf">
          <v-chip size="small" :color="missing(item.column) ? 'error' : 'primary'" variant="tonal" class="me-1 flex-shrink-0" :title="hintOf(item.column)">
            {{ item.column }}<span v-if="missing(item.column)">&nbsp;· {{ L.missing }}</span>
          </v-chip>
          <input v-model="item.title" class="vx-dynamic-sheet__in" :placeholder="labelOf(item.column)" :aria-label="L.title" @change="changed" />
          <input v-model="item.hint" class="vx-dynamic-sheet__in vx-dynamic-sheet__in--hint" :placeholder="hintOf(item.column) || L.hint" :aria-label="L.hint" @change="changed" />
          <v-btn icon="mdi-eye-off-outline" size="x-small" variant="text" :title="L.hide" data-act="hide" @click="remove(item)" />
        </template>
        <template v-else>
          <input v-model="item.title" class="vx-dynamic-sheet__in vx-dynamic-sheet__in--group" :placeholder="L.group" :aria-label="L.group" @change="changed" />
          <input v-model="item.hint" class="vx-dynamic-sheet__in vx-dynamic-sheet__in--hint" :placeholder="L.hint" :aria-label="L.hint" @change="changed" />
          <v-btn icon="mdi-folder-remove-outline" size="x-small" variant="text" :title="L.ungroup" data-act="ungroup" @click="remove(item)" />
        </template>
      </template>
    </vx-tree-draggable>

    <!-- the calculated columns -->
    <div class="d-flex align-center mt-4 mb-1">
      <div class="text-subtitle-2">{{ L.computed }}</div>
      <v-spacer />
      <v-btn size="small" variant="tonal" prepend-icon="mdi-function-variant" data-act="computed" @click="addComputed">{{ L.addComputed }}</v-btn>
    </div>
    <div v-for="(c, i) in state.computed" :key="'c' + i" class="mb-1">
    <div class="d-flex align-center ga-2 vx-dynamic-sheet__computed">
      <input v-model="c.name" class="vx-dynamic-sheet__in vx-dynamic-sheet__in--name" :placeholder="L.name" :aria-label="L.name" @change="renameComputed(i, c)" />
      <input v-model="c.title" class="vx-dynamic-sheet__in" :placeholder="L.title" :aria-label="L.title" @change="changed" />
      <!-- gad's: in CodeMirror, the place of its error marked -->
      <div v-if="state.formulas === 'gad'" class="vx-dynamic-sheet__code">
        <code-mirror
          language="gad"
          min-height="0"
          max-height="9rem"
          :model-value="c.formula"
          :diagnostics="marksOf(computedKey(c), c.formula)"
          data-act="formula-code"
          @update:model-value="(v: string) => setFormula(c, v)"
        />
      </div>
      <input v-else v-model="c.formula" class="vx-dynamic-sheet__in vx-dynamic-sheet__in--formula" placeholder="=[@valor]*[@qtd]" :aria-label="L.formula" @change="changed" />
      <v-btn icon="mdi-delete-outline" size="x-small" variant="text" :title="L.remove" @click="removeComputed(i)" />
    </div>
    <div v-if="whyOf(computedKey(c), c.formula)" class="vx-dynamic-sheet__error" data-problem>{{ whyOf(computedKey(c), c.formula) }}</div>
    </div>
    <div class="text-caption text-medium-emphasis">{{ L.computedHint }}</div>

    <!-- the rows before and after the data -->
    <template v-for="side in sides" :key="side">
      <div class="d-flex align-center mt-4 mb-1">
        <div class="text-subtitle-2">{{ side === 'before' ? L.before : L.after }}</div>
        <v-spacer />
        <v-btn size="small" variant="tonal" prepend-icon="mdi-table-row-plus-after" :data-act="'row-' + side" :disabled="!shown.length" @click="addRow(side)">{{ L.addRow }}</v-btn>
      </div>
      <div v-if="state[side].length" class="vx-dynamic-sheet__rows">
        <table>
          <thead>
            <tr>
              <th v-for="n in shown" :key="n">{{ shownLabel(n) }}</th>
              <th />
            </tr>
          </thead>
          <tbody>
            <tr v-for="(r, i) in state[side]" :key="side + i">
              <td v-for="n in shown" :key="n">
                <input
                  v-model="r[n]"
                  class="vx-dynamic-sheet__in"
                  :class="{'vx-dynamic-sheet__in--error': whyOf(cellKey(side, i, n), r[n])}"
                  :title="whyOf(cellKey(side, i, n), r[n]) || undefined"
                  :aria-label="shownLabel(n)"
                  @change="changed"
                />
                <div v-if="whyOf(cellKey(side, i, n), r[n])" class="vx-dynamic-sheet__error" data-problem>{{ whyOf(cellKey(side, i, n), r[n]) }}</div>
              </td>
              <td><v-btn icon="mdi-delete-outline" size="x-small" variant="text" :title="L.remove" @click="removeRow(side, i)" /></td>
            </tr>
          </tbody>
        </table>
      </div>
    </template>
    <div class="text-caption text-medium-emphasis mt-1">{{ L.rowsHint }}</div>

    <!-- the formulas: their style, the table's name -->
    <div class="d-flex align-center flex-wrap ga-4 mt-4">
      <v-btn-toggle :model-value="state.formulas" density="compact" variant="outlined" divided>
        <v-btn value="sheet" size="small" data-act="style-sheet" @click="setStyle('sheet')">{{ L.styleSheet }}</v-btn>
        <v-btn value="gad" size="small" data-act="style-gad" @click="setStyle('gad')">{{ L.styleGad }}</v-btn>
      </v-btn-toggle>
      <label class="d-flex align-center ga-2 text-body-2">
        {{ L.tableName }}
        <input v-model="state.name" class="vx-dynamic-sheet__in vx-dynamic-sheet__in--name" placeholder="T" @change="changed" />
      </label>
    </div>
  </div>
</template>

<script setup lang="ts">
// The dynamic mode of a Sheet (go-rvq/rvq#38): what its writer tells of a
// table given — an export, its columns (name, title, hint) and its header —,
// the JSON of v-model (x/sheet/dynamic's Overrides): its header rewritten (a
// tree of groups over the columns by their names: renamed, grouped,
// reordered; a column out of it hidden), calculated columns, rows before and
// after the data (their cells by the names of the columns: reordered or
// hidden, each under its column still), the style of its formulas and the
// table's name. The rows of the data are never here: the host makes them (its source), and the same overrides
// apply when they are made again.
import {computed, reactive, ref, watch} from 'vue'
import CodeMirror, {type CodeDiagnostic} from '@/lib/CodeMirror'

defineOptions({name: 'VxDynamicSheet'})

type Column = {name: string; title?: string; hint?: string}
type Node = {column?: string; title?: string; hint?: string; children?: Node[]}
type Computed = {name: string; title?: string; hint?: string; formula: string}
type Row = Record<string, string>
// a formula that failed, as x/sheet/dynamic's Build tells it: the calculated
// column, or the cell of a row before or after the data (row: of those written)
type Problem = {kind: string; column?: string; detail?: string; side?: string; row?: number; at?: {line: number; column: number}}
type TreeItem = {id: string; leaf: boolean; icon: string; column?: string; title: string; hint: string; children: TreeItem[]}

const props = withDefaults(
  defineProps<{
    modelValue?: string
    columns?: Column[]
    // the export's header (none: its columns)
    header?: Node[]
    labels?: Record<string, string>
    // the formulas that failed, as the host calculated them: each marked where
    // it is written, until it is written again
    problems?: Problem[]
  }>(),
  {modelValue: '', columns: () => [], header: () => [], labels: () => ({}), problems: () => []}
)
const emit = defineEmits<{(e: 'update:modelValue', v: string): void}>()

const English: Record<string, string> = {
  header: 'Header',
  headerHint: 'Drag to reorder or to put a column into a group; a column out of the tree is hidden.',
  addGroup: 'Group',
  addColumn: 'Column',
  restore: 'Restore',
  missing: 'missing',
  title: 'Title',
  hint: 'Hint',
  hide: 'Hide',
  group: 'Group title',
  ungroup: 'Undo the group',
  computed: 'Calculated columns',
  addComputed: 'Calculated column',
  computedHint: 'A formula of each row: [@valor]*[@qtd]; the column then in the header.',
  name: 'name',
  formula: 'Formula',
  remove: 'Remove',
  before: 'Rows before the data',
  after: 'Rows after the data',
  addRow: 'Row',
  rowsHint: 'Titles, totals, notes: =SUM(T[valor]) sums the data, never these rows.',
  styleSheet: 'Spreadsheet',
  styleGad: 'Gad',
  tableName: 'Table name',
  place: 'Line {line}, column {column}'
}
const L = computed(() => ({...English, ...props.labels}))
const sides = ['before', 'after'] as const

let seq = 0
const nextId = () => 'n' + ++seq

const parse = (s: string) => {
  try {
    const o = s ? JSON.parse(s) : {}
    return o && typeof o === 'object' ? o : {}
  } catch {
    return {}
  }
}

const state = reactive({
  header: [] as Node[],
  computed: [] as Computed[],
  before: [] as Row[],
  after: [] as Row[],
  formulas: 'sheet',
  name: ''
})
const tree = ref<TreeItem[]>([])

const toItem = (n: Node): TreeItem =>
  n.column
    ? {id: nextId(), leaf: true, icon: 'mdi-table-column', column: n.column, title: n.title || '', hint: n.hint || '', children: []}
    : {id: nextId(), leaf: false, icon: 'mdi-folder-outline', title: n.title || '', hint: n.hint || '', children: (n.children || []).map(toItem)}

const toNode = (i: TreeItem): Node => {
  const n: Node = i.leaf ? {column: i.column} : {children: i.children.map(toNode)}
  if (i.title) n.title = i.title
  if (i.hint) n.hint = i.hint
  return n
}

// the header shown when the overrides tell none: the export's, then the
// calculated columns
const defaultHeader = (): Node[] => {
  // (null from the host: none)
  const out: Node[] = props.header?.length ? JSON.parse(JSON.stringify(props.header)) : (props.columns || []).map((c) => ({column: c.name}))
  for (const c of state.computed) if (c.name) out.push({column: c.name})
  return out
}

// custom: the header is the writer's (else the default, followed)
const custom = ref(false)
let last: string | null = null

const load = (s: string) => {
  const o = parse(s)
  state.computed = Array.isArray(o.computed) ? o.computed : []
  const rows = (x: any): Row[] => (Array.isArray(x) ? x.filter((r) => r && typeof r === 'object' && !Array.isArray(r)) : [])
  state.before = rows(o.before)
  state.after = rows(o.after)
  state.formulas = o.formulas === 'gad' ? 'gad' : 'sheet'
  state.name = o.name || ''
  custom.value = Array.isArray(o.header) && o.header.length > 0
  tree.value = (custom.value ? o.header : defaultHeader()).map(toItem)
}

watch(
  () => props.modelValue,
  (s) => {
    if (s !== last) load((last = s || ''))
  },
  {immediate: true}
)
watch(
  () => [props.columns, props.header],
  () => {
    if (!custom.value) tree.value = defaultHeader().map(toItem)
  },
  {deep: true}
)

const leavesOf = (items: TreeItem[], out: string[] = []) => {
  for (const i of items) {
    if (i.leaf) out.push(i.column!)
    else leavesOf(i.children, out)
  }
  return out
}
const shown = computed(() => leavesOf(tree.value))

const byName = computed(() => {
  const m: Record<string, Column> = {}
  for (const c of props.columns || []) m[c.name] = c
  for (const c of state.computed) if (c.name) m[c.name] = {name: c.name, title: c.title, hint: c.hint}
  return m
})
const labelOf = (n: string) => byName.value[n]?.title || n
const hintOf = (n: string) => byName.value[n]?.hint || ''
// shownLabel: a column's title as the header shows it (the tree's, else its own)
const shownLabel = (n: string) => {
  const find = (list: TreeItem[]): string =>
    list.reduce((t, x) => t || (x.leaf ? (x.column === n ? x.title : '') : find(x.children)), '')
  return find(tree.value) || labelOf(n)
}
const missing = (n?: string) => !!n && !byName.value[n]
const unused = computed(() => Object.values(byName.value).filter((c) => !shown.value.includes(c.name)))

const emitNow = () => {
  const o: any = {}
  if (custom.value) o.header = tree.value.map(toNode)
  const comp = state.computed.filter((c) => c.name || c.formula)
  if (comp.length) o.computed = comp
  // each row its cells written (an empty one out), a row of none out
  const trim = (rows: Row[]) =>
    rows
      .map((r) => Object.fromEntries(Object.entries(r).filter(([, v]) => v)))
      .filter((r) => Object.keys(r).length)
  if (trim(state.before).length) o.before = trim(state.before)
  if (trim(state.after).length) o.after = trim(state.after)
  if (state.formulas === 'gad') o.formulas = 'gad'
  if (state.name) o.name = state.name
  last = Object.keys(o).length ? JSON.stringify(o) : ''
  emit('update:modelValue', last)
}

// changed: the tree (or a field) touched — the header the writer's
const changed = () => {
  custom.value = true
  emitNow()
}

const addGroup = () => {
  tree.value.push({id: nextId(), leaf: false, icon: 'mdi-folder-outline', title: '', hint: '', children: []})
  changed()
}
const addLeaf = (name: string) => {
  tree.value.push(toItem({column: name}))
  changed()
}
const restore = () => {
  custom.value = false
  tree.value = defaultHeader().map(toItem)
  emitNow()
}

// remove takes item out of the tree: a column hidden; a group undone (its
// children in its place)
const remove = (item: TreeItem) => {
  const walk = (list: TreeItem[]): boolean => {
    const i = list.indexOf(item)
    if (i >= 0) {
      list.splice(i, 1, ...(item.leaf ? [] : item.children))
      return true
    }
    return list.some((x) => !x.leaf && walk(x.children))
  }
  walk(tree.value)
  changed()
}

const addComputed = () => {
  let k = state.computed.length + 1
  while (byName.value['calc' + k]) k++
  const c = {name: 'calc' + k, title: '', formula: ''}
  state.computed.push(c)
  if (custom.value) tree.value.push(toItem({column: c.name}))
  else tree.value = defaultHeader().map(toItem)
  emitNow()
}
// renameComputed: the column renamed in the tree too
let names: string[] = []
watch(
  () => state.computed.length,
  () => (names = state.computed.map((c) => c.name)),
  {immediate: true}
)
const renameComputed = (i: number, c: Computed) => {
  const old = names[i]
  const walk = (list: TreeItem[]) =>
    list.forEach((x) => {
      if (x.leaf && x.column === old) x.column = c.name
      else if (!x.leaf) walk(x.children)
    })
  if (old && old !== c.name) walk(tree.value)
  names = state.computed.map((x) => x.name)
  emitNow()
}
const removeComputed = (i: number) => {
  const old = state.computed[i].name
  state.computed.splice(i, 1)
  const walk = (list: TreeItem[]) => {
    for (let j = list.length - 1; j >= 0; j--) {
      if (list[j].leaf && list[j].column === old) list.splice(j, 1)
      else if (!list[j].leaf) walk(list[j].children)
    }
  }
  walk(tree.value)
  emitNow()
}

const setStyle = (s: string) => {
  state.formulas = s
  emitNow()
}

// the problems of the formulas by where each is written (key), with the formula
// that has it: another written there, it is no more told
const computedKey = (c: Computed) => 'c ' + c.name.trim()
// (the rows of nothing are not saved: not counted)
const written = (r: Row) => Object.values(r).some((v) => v)
const cellKey = (side: 'before' | 'after', i: number, name: string) =>
  side + ' ' + state[side].slice(0, i).filter(written).length + ' ' + name
const failed = ref<Record<string, {formula: string; problem: Problem}>>({})
watch(
  () => props.problems,
  (list) => {
    const out: typeof failed.value = {}
    for (const p of list || []) {
      if (p.kind !== 'formula' || !p.column) continue
      if (p.side === 'before' || p.side === 'after') {
        const r = state[p.side].filter(written)[p.row || 0]
        if (r) out[p.side + ' ' + (p.row || 0) + ' ' + p.column] = {formula: r[p.column] || '', problem: p}
      } else {
        const c = state.computed.find((x) => x.name.trim() === p.column)
        if (c) out[computedKey(c)] = {formula: c.formula, problem: p}
      }
    }
    failed.value = out
  },
  {immediate: true, deep: true}
)
const problemOf = (key: string, formula?: string) => {
  const f = failed.value[key]
  return f && formula && f.formula === formula ? f.problem : null
}
const whyOf = (key: string, formula?: string) => {
  const p = problemOf(key, formula)
  if (!p) return ''
  const at = p.at ? L.value.place.replace('{line}', '' + p.at.line).replace('{column}', '' + p.at.column) + ': ' : ''
  return at + (p.detail || '')
}
const none: CodeDiagnostic[] = []
const marks = computed(() => {
  const m: Record<string, CodeDiagnostic[]> = {}
  for (const [key, {problem: p}] of Object.entries(failed.value)) if (p.at) m[key] = [{...p.at, message: p.detail || ''}]
  return m
})
const marksOf = (key: string, formula: string) => (problemOf(key, formula) && marks.value[key]) || none

const setFormula = (c: Computed, v: string) => {
  if (v === c.formula) return
  c.formula = v
  changed()
}

const addRow = (side: 'before' | 'after') => {
  state[side].push({})
}
const removeRow = (side: 'before' | 'after', i: number) => {
  state[side].splice(i, 1)
  emitNow()
}

defineExpose({state, tree, shown})
</script>

<style scoped>
.vx-dynamic-sheet__in {
  min-width: 0;
  flex: 1;
  padding: 2px 6px;
  border: 1px solid rgba(var(--v-border-color), var(--v-border-opacity));
  border-radius: 4px;
  font: inherit;
  font-size: 0.875rem;
  background: transparent;
  color: inherit;
}
.vx-dynamic-sheet__in--hint {
  flex: 0.8;
  opacity: 0.85;
}
.vx-dynamic-sheet__in--group {
  font-weight: 600;
}
.vx-dynamic-sheet__in--name {
  flex: 0 0 9em;
  font-family: monospace;
}
.vx-dynamic-sheet__in--formula {
  flex: 2;
  font-family: monospace;
}
.vx-dynamic-sheet__code {
  flex: 2;
  min-width: 0;
}
.vx-dynamic-sheet__in--error {
  border-color: rgb(var(--v-theme-error));
}
.vx-dynamic-sheet__error {
  color: rgb(var(--v-theme-error));
  font-size: 0.75rem;
  white-space: pre-wrap;
  overflow-wrap: anywhere;
}
.vx-dynamic-sheet__rows {
  overflow-x: auto;
}
.vx-dynamic-sheet__rows table {
  border-collapse: collapse;
  width: 100%;
}
.vx-dynamic-sheet__rows th {
  text-align: start;
  font-weight: 500;
  font-size: 0.75rem;
  padding: 2px 4px;
  white-space: nowrap;
}
.vx-dynamic-sheet__rows td {
  padding: 2px 4px;
}
.vx-dynamic-sheet__rows td .vx-dynamic-sheet__in {
  width: 100%;
  min-width: 6em;
}
</style>
