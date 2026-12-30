// The dynamic mode of a Sheet (go-rvq/rvq#38): the export's header followed
// until the writer touches it; a group, a column hidden, a calculated column
// (in the header, renamed there), rows before and after under the columns
// shown, the style of the formulas: all in the JSON of v-model; a column of
// the overrides not in the export "missing".
import {describe, expect, it, vi} from 'vitest'
import {nextTick} from 'vue'
import DynamicSheet from '../DynamicSheet.vue'
import TreeDraggable from '../TreeDraggable.vue'
import {mount as vmount} from '@vue/test-utils'
import {createVuetify} from 'vuetify'
import * as components from 'vuetify/components'
import * as directives from 'vuetify/directives'

// jsdom draws nothing: CodeMirror measures its text
Range.prototype.getClientRects ??= () => [] as unknown as DOMRectList

global.ResizeObserver ??= require('resize-observer-polyfill')
const vuetify = createVuetify({components, directives})

const columns = [
  {name: 'item', title: 'Item'},
  {name: 'valor', title: 'Valor', hint: 'R$'},
  {name: 'qtd'}
]

async function mount(value = '', header: any = null) {
  const got: string[] = []
  const w = vmount(DynamicSheet, {
    props: {modelValue: value, columns, header, 'onUpdate:modelValue': (v: string) => got.push(v)} as any,
    global: {plugins: [vuetify], components: {VxTreeDraggable: TreeDraggable}}
  })
  await nextTick()
  return {w, got, vm: w.vm as any, last: () => (got.length ? JSON.parse(got[got.length - 1] || '{}') : null)}
}

describe('vx-dynamic-sheet', () => {
  it('follows the export, then the writer', async () => {
    const {vm, got, last, w} = await mount()
    expect(vm.shown).toEqual(['item', 'valor', 'qtd'])
    expect(got.length).toBe(0)
    // a calculated column: in the header (still the default: no header saved)
    await w.find('[data-act="computed"]').trigger('click')
    expect(vm.shown).toEqual(['item', 'valor', 'qtd', 'calc1'])
    expect(last()).toEqual({computed: [{name: 'calc1', title: '', formula: ''}]})
    // hide qtd: the header now the writer's
    vm.tree.splice(2, 1)
    vm.state.computed[0].formula = '=[@valor]*2'
    await w.find('[data-act="group"]').trigger('click')
    const o = last()
    expect(o.header.map((n: any) => n.column ?? 'group')).toEqual(['item', 'valor', 'calc1', 'group'])
    expect(o.computed[0].formula).toBe('=[@valor]*2')
  })

  it('reads its overrides, rows under the columns shown', async () => {
    const value = JSON.stringify({
      header: [{column: 'item', title: 'Produto'}, {title: 'Vendas', children: [{column: 'valor'}, {column: 'sumiu'}]}],
      after: [{item: 'Total', valor: '=SUM(T[valor])'}],
      formulas: 'gad',
      name: 'V'
    })
    const {vm, w, last} = await mount(value)
    expect(vm.shown).toEqual(['item', 'valor', 'sumiu'])
    expect(w.html()).toContain('missing')
    expect(vm.state.formulas).toBe('gad')
    await w.find('[data-act="row-before"]').trigger('click')
    vm.state.before[0].item = 'Título'
    await w.find('[data-act="restore"]').trigger('click')
    const o = last()
    expect(o.header).toBeUndefined()
    expect(o.before).toEqual([{item: 'Título'}])
    expect(o.after).toEqual([{item: 'Total', valor: '=SUM(T[valor])'}])
    expect(o.name).toBe('V')
    expect(vm.shown).toEqual(['item', 'valor', 'qtd'])
  })

  // the formulas that failed, told by the host: the calculated column's marked
  // in its editor, a cell's of the rows under it (the rows of nothing not
  // counted); written again, not told
  it('marks the problems of its formulas', async () => {
    const value = JSON.stringify({
      computed: [{name: 'x', formula: '=row.valor + nada'}, {name: 'y', formula: '=1'}],
      after: [{item: 'Total', valor: '=zz'}],
      formulas: 'gad'
    })
    const {vm, w} = await mount(value)
    await w.find('[data-act="row-after"]').trigger('click')
    await w.setProps({
      problems: [
        {kind: 'formula', column: 'x', detail: 'unresolved "nada"', at: {line: 1, column: 14}},
        {kind: 'formula', column: 'valor', side: 'after', detail: 'unresolved "zz"', at: {line: 1, column: 2}},
        {kind: 'missing', column: 'sumiu'}
      ]
    } as any)
    await vi.waitFor(() => expect(w.findAll('.cm-lintRange-error').map((x) => x.text())).toEqual(['nada']), {timeout: 5000})
    const told = () => w.findAll('[data-problem]').map((x) => x.text())
    expect(told()).toEqual(['Line 1, column 14: unresolved "nada"', 'Line 1, column 2: unresolved "zz"'])
    vm.state.computed[0].formula = '=row.valor'
    vm.state.after[0].valor = '=1'
    await nextTick()
    expect(told()).toEqual([])
    await vi.waitFor(() => expect(w.findAll('.cm-lintRange-error').length).toBe(0))
  })
})
