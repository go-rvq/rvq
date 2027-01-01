// <vx-chart>: a chart (line, bars, stacked, horizontal bars, ring) drawn
// by Apache ECharts — a tooltip at each point with every series, a legend
// that turns a series off — or the list of the series beside it, with their
// totals, when they have one (total) —, a range dragged zooms in it (↺ back to all), a
// point clicked opened (point: its drill). ECharts (js/echarts) is not in
// this bundle: src is loaded the first time one is shown, once for the
// page (window.RvqECharts).
import { defineComponent, h, nextTick, onBeforeUnmount, onMounted, ref, resolveComponent, watch, type PropType } from 'vue'
import { useTheme } from 'vuetify'
import { chartOption, defaultFormat, numberFormat, seriesColor, sum, themeOf, zoomable, type ChartKind, type ChartSeries, type NumberFormat } from './chart-option'

declare const window: Window & { RvqECharts?: any }

const loading: Record<string, Promise<void>> = {}

// once is the script src loaded once for the page
const once = (src: string): Promise<void> =>
  (loading[src] ??= new Promise<void>((resolve, reject) => {
    const el = document.createElement('script')
    el.src = src
    el.onload = () => resolve()
    el.onerror = () => {
      delete loading[src]
      reject(new Error('the charts could not be loaded: ' + src))
    }
    document.head.appendChild(el)
  }))

export default defineComponent({
  name: 'VxChart',
  props: {
    // the charts' code (x/ui/echarts: …/!assets/extra/echarts.js?v=…)
    src: { type: String, required: true },
    kind: { type: String as PropType<ChartKind>, default: 'line' },
    labels: { type: Array as PropType<string[]>, default: () => [] },
    series: { type: Array as PropType<ChartSeries[]>, default: () => [] },
    // the full label of each point
    hints: { type: Array as PropType<string[]>, default: () => [] },
    // the donut's parts' colors
    colors: { type: Array as PropType<string[]>, default: () => [] },
    // what opens each point (emitted with point); null: not opened
    drill: { type: Array as PropType<any[]>, default: () => [] },
    // its height, in pixels (0: by its kind)
    height: { type: Number, default: 0 },
    // its title, for the readers of the screen
    title: { type: String, default: '' },
    // the name of the total of the series turned on: a line over the steps,
    // and its value under the list of the series; '' none
    total: { type: String, default: '' },
    // the list of the series beside the chart, each turned on and off, with
    // its total: its title and the texts of its buttons (none: a legend)
    list: { type: Object as PropType<{ title?: string; all?: string; none?: string }>, default: undefined },
    // where the browser keeps what is turned on and off; '' not kept
    storageKey: { type: String, default: '' },
    // how the values are written
    number: { type: Object as PropType<NumberFormat>, default: undefined },
    // the step marked, what is said of it
    mark: { type: Number, default: -1 },
    markLabel: { type: String, default: '' },
    // the reset's text
    resetLabel: { type: String, default: 'Reset zoom' }
  },
  emits: ['point'],
  setup(props, { emit }) {
    const box = ref<HTMLElement>()
    const error = ref('')
    const ready = ref(false)
    const zoomed = ref(false)
    const theme = useTheme()
    // what was turned on and off, by the ids of the series: those that are
    // not as they begin
    const choice = ref<Record<string, boolean>>({})
    const readChoice = () => {
      choice.value = {}
      if (!props.storageKey) return
      try {
        choice.value = JSON.parse(localStorage.getItem(props.storageKey) || '{}') || {}
      } catch {
        // not ours, or no storage: as they begin
      }
    }
    readChoice()
    const idOf = (s: ChartSeries) => s.id || s.name
    const isOn = (s: ChartSeries) => !props.list || (choice.value[idOf(s)] ?? !s.off)
    const format = () => (props.number ? numberFormat(props.number) : defaultFormat)
    const turn = (on: (s: ChartSeries) => boolean) => {
      const next: Record<string, boolean> = {}
      for (const s of props.series) if (on(s) === !!s.off) next[idOf(s)] = on(s)
      choice.value = next
      if (props.storageKey) {
        try {
          localStorage.setItem(props.storageKey, JSON.stringify(next))
        } catch {
          // no storage: for this page alone
        }
      }
      draw()
    }
    // those turned on, each with the color it has among all of them
    const shown = () => {
      const t = themeOf(box.value!)
      return props.series.map((s, i) => ({ ...s, color: seriesColor(t, s, i) })).filter(isOn)
    }
    let chart: any = null
    let ro: ResizeObserver | null = null

    const heightOf = () => {
      if (props.height) return props.height
      if (props.kind === 'hbars') return Math.max(80, props.labels.length * 28 + 8)
      if (props.kind === 'donut') return 200
      return props.list ? 300 : 220
    }

    const draw = () => {
      if (!chart || !box.value) return
      chart.setOption(
        chartOption(
          {
            kind: props.kind,
            labels: props.labels,
            series: props.list ? shown() : props.series,
            hints: props.hints,
            colors: props.colors,
            format: props.number ? format() : undefined,
            total: props.total,
            mark: props.mark,
            markLabel: props.markLabel,
            listed: !!props.list
          },
          themeOf(box.value)
        ),
        true
      )
      if (zoomable(props.kind)) {
        // a drag selects the range zoomed in
        chart.dispatchAction({ type: 'takeGlobalCursor', key: 'dataZoomSelect', dataZoomSelectActive: true })
      }
      zoomed.value = false
    }

    const reset = () => {
      chart?.dispatchAction({ type: 'dataZoom', start: 0, end: 100 })
      zoomed.value = false
    }

    // the point under (x, y) of the chart: its index (by step), or -1
    const indexAt = (x: number, y: number): number => {
      if (!chart || !chart.containPixel({ gridIndex: 0 }, [x, y])) return -1
      const v = chart.convertFromPixel({ gridIndex: 0 }, [x, y])
      const i = Array.isArray(v) ? Math.round(v[0]) : -1
      return i >= 0 && i < props.labels.length ? i : -1
    }

    onMounted(async () => {
      try {
        await once(props.src)
        if (!window.RvqECharts) throw new Error('the charts did not register: ' + props.src)
        ready.value = true
        await nextTick()
        if (!box.value) return
        chart = window.RvqECharts.init(box.value, null, { renderer: 'svg' })
        draw()
        chart.on('datazoom', () => {
          const o = chart.getOption()?.dataZoom?.[0]
          zoomed.value = !!o && (o.start > 0 || o.end < 100)
        })
        // a point clicked: opened, when it has where (drill)
        chart.getZr().on('click', (e: any) => {
          let i = -1
          if (zoomable(props.kind)) i = indexAt(e.offsetX, e.offsetY)
          else if (e.target && typeof e.target.dataIndex === 'number') i = e.target.dataIndex
          if (i >= 0 && props.drill[i]) emit('point', { index: i, ...props.drill[i] })
        })
        chart.on('click', (x: any) => {
          if (!zoomable(props.kind) && props.drill[x.dataIndex]) emit('point', { index: x.dataIndex, ...props.drill[x.dataIndex] })
        })
        ro = new ResizeObserver(() => chart?.resize())
        ro.observe(box.value)
      } catch (e) {
        error.value = String(e instanceof Error ? e.message : e)
      }
    })

    onBeforeUnmount(() => {
      ro?.disconnect()
      chart?.dispose()
      chart = null
    })

    watch(() => props.storageKey, readChoice)
    watch(
      () => [props.kind, props.labels, props.series, props.hints, props.colors, props.total, props.list, props.number, props.mark, props.markLabel],
      draw,
      { deep: true }
    )
    // the theme changed (light, dark): its colors read again
    watch(() => theme.global.name.value, () => nextTick(draw))

    // the list: each series with its box, its color, its total; the total of
    // those turned on
    const listOf = () => {
      const f = format()
      const all = (text: string | undefined, on: boolean) =>
        h('button', { type: 'button', class: 'text-primary text-caption', 'data-chart-all': String(on), onClick: () => turn(() => on) }, text || '')
      const amount = (v: number, strong = false) =>
        h('div', { class: ['text-caption', strong ? 'font-weight-bold' : 'text-medium-emphasis'], style: { whiteSpace: 'nowrap' } }, f(v))
      const rows = props.series.map((s, i) => {
        const on = isOn(s)
        return h('label', { key: idOf(s), class: 'd-flex ga-2 mb-2', style: { cursor: 'pointer', opacity: on ? 1 : 0.6 }, 'data-chart-source': idOf(s) }, [
          h('input', {
            type: 'checkbox',
            checked: on,
            style: { accentColor: cssOf(s, i), width: '16px', height: '16px', flexShrink: 0, marginTop: '2px' },
            onChange: (e: Event) => {
              const v = (e.target as HTMLInputElement).checked
              turn((x) => (idOf(x) === idOf(s) ? v : isOn(x)))
            }
          }),
          h('div', { style: { minWidth: 0 } }, [
            h('div', { class: 'd-flex align-center ga-1 text-body-2' }, [
              h('span', { style: { display: 'inline-block', width: '10px', height: '10px', borderRadius: '2px', flexShrink: 0, background: cssOf(s, i) } }),
              h('span', { class: 'text-truncate' }, s.name)
            ]),
            amount(sum(s.values))
          ])
        ])
      })
      const children: any[] = [
        h('div', { class: 'd-flex align-center ga-2 mb-2' }, [
          h('span', { class: 'text-body-2 font-weight-medium flex-grow-1' }, props.list?.title || ''),
          all(props.list?.all, true),
          all(props.list?.none, false)
        ]),
        h('div', { style: { display: 'grid', gridTemplateColumns: 'repeat(auto-fill, minmax(125px, 1fr))', columnGap: '12px' } }, rows)
      ]
      if (props.total) {
        children.push(
          h('div', { class: 'border-t pt-1', 'data-chart-total': '' }, [
            h('div', { class: 'text-body-2 font-weight-medium' }, props.total),
            amount(sum(props.series.filter(isOn).flatMap((s) => s.values)), true)
          ])
        )
      }
      return h('div', { class: 'vx-chart-list', role: 'group', 'aria-label': props.list?.title, style: { flex: '1 1 170px', maxWidth: '100%' } }, children)
    }
    // a color of the theme in CSS, for the list
    const cssOf = (s: ChartSeries, i: number) => {
      const c = seriesColor({ color: (n: string) => n } as any, s, i)
      return /^[a-z][a-z0-9-]*$/.test(c) ? `rgb(var(--v-theme-${c}))` : c
    }

    return () => {
      if (error.value) return h('div', { class: 'text-error text-caption', 'data-chart-error': '' }, error.value)
      const children: any[] = []
      if (!ready.value) children.push(h(resolveComponent('v-progress-linear'), { indeterminate: true, color: 'primary', height: 2 }))
      children.push(
        h('div', {
          ref: box,
          role: 'img',
          'aria-label': props.title,
          style: { width: '100%', height: heightOf() + 'px', cursor: props.drill.some(Boolean) ? 'pointer' : undefined }
        })
      )
      if (zoomed.value) {
        children.push(
          h(resolveComponent('v-btn'), {
            icon: 'mdi-restore',
            size: 'x-small',
            variant: 'tonal',
            title: props.resetLabel,
            'aria-label': props.resetLabel,
            'data-chart-reset': '',
            style: { position: 'absolute', top: '2px', right: '2px', zIndex: 2 },
            onClick: reset
          })
        )
      }
      if (props.list) {
        return h('div', { class: 'vx-chart d-flex flex-wrap ga-4', 'data-chart': props.kind }, [
          listOf(),
          h('div', { style: { position: 'relative', flex: '6 1 420px', minWidth: 0 } }, children)
        ])
      }
      return h('div', { class: 'vx-chart', style: { position: 'relative' }, 'data-chart': props.kind }, children)
    }
  }
})
