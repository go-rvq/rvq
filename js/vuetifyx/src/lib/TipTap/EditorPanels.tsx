// EditorPanels — the compact host of the panels of an editor (go-rvq/rvq#37):
// the strips of fixed buttons around it (the IDE's DockStrips, no dockview)
// and, in the middle, the editor with one panel per side (left, right,
// below), resizable, each with ⤢ (expanded over the editor) and ✕.
//   - a fixed panel (EditorPanelDef: the annotations…) has its button in its
//     strip, always; it stays drawn while closed (v-show);
//   - a tool (tool(): the formula, the link, the table…) opens for a while in
//     the right panel — one at a time, another takes its place —, its
//     button in the right strip only while it is open (⤢ ✕); it is a
//     panel of mdkit (panelOf), its header the host's (chrome false: its
//     title and actions given by its event panel);
//   - on a phone, the strips are a bar below and a panel takes the screen;
//   - in an area too narrow for the panels beside the editor (a dialog not
//     expanded: its own width, not the window's), the panels are folded —
//     the editor alone, the strips at its sides —; opened again, a panel
//     floats over the editor (one at a time; ✕ folds it again) — or, fixed
//     by the pin of its header (kept, each panel's), in its place —, and
//     wide again, the panels open are back in their places; a bit narrow,
//     the panels open shrink (their sizes kept) so the editor keeps its room;
//   - in a wide area too, a panel open floats over the editor, unless
//     floatWide is false (fixed beside it); fixed by its pin, in its place;
//     ✕ closes it;
//   - its footer (the slot footer: the words of the text…) below the whole
//     dock, its strips included;
//   - Esc closes a panel, and the focus goes back to the editor.
// The panels open (fixed ones) are kept by storageKey.
import {computed, defineComponent, h, InjectionKey, nextTick, onBeforeUnmount, onMounted, PropType, provide, reactive, ref, shallowRef, watch, type VNode} from 'vue'
import {useDisplay} from 'vuetify'
import {VBtn, VIcon} from 'vuetify/components'
import {DockStrips, type StripButton, type StripSide} from '@gad-lang/ide-vuetify/dock'
import {ResizeHandle, useStoredSize} from '@gad-lang/git-vuetify/resize'
import {useI18n} from '@/lib/locale'

/** An action of a panel (mdkit's shells: their panel's actions). */
export interface EditorPanelAction {
  id: string
  title: string
  icon?: string
  onClick?: () => void
  primary?: boolean
  disabled?: boolean
  color?: string
  variant?: string
  iconOnly?: boolean
  href?: string
  attrs?: Record<string, any>
}

/** A fixed panel of the editor: its button always in its strip. */
export interface EditorPanelDef {
  id: string
  label: string
  icon: string
  side: StripSide
  /** open when nothing was kept of its side (the annotations) */
  open?: boolean
  /** a count on its button (the annotations open) */
  badge?: () => number | string | undefined
  /** what it draws */
  render: () => VNode | VNode[] | null | undefined
  /** its actions, in its header */
  actions?: () => EditorPanelAction[]
}

/** A tool's window: a panel of mdkit (panelOf), opened with its open(…). */
export interface EditorTool {
  id: string
  label: string
  icon: string
  component: any
  props?: Record<string, any>
}

export interface EditorPanelsApi {
  open: (id: string) => void
  close: (id: string) => void
  isOpen: (id: string) => boolean
  /** tool opens w in the right panel, its form opened with args: the shell
   * (its form(): the form drawn) */
  tool: (w: EditorTool, ...args: any[]) => Promise<any>
}

export const EditorPanelsKey: InjectionKey<EditorPanelsApi> = Symbol('vx-editor-panels')

// compactWidth: an area narrower, the phone's layout; minEditor: the room
// the editor keeps beside the panels open
const compactWidth = 720
const minEditor = 320

// the panels open, kept in the browser by key
function readOpen(key: string): Record<string, string> {
  if (!key) return {}
  try { return JSON.parse(localStorage.getItem(key) || '{}') || {} } catch (e) { return {} }
}
function keepOpen(key: string, v: Record<string, string>) {
  if (!key) return
  try { localStorage.setItem(key, JSON.stringify(v)) } catch (e) { /* not kept */ }
}
// the panels fixed in an area narrow (not floating), kept by key
function readDocked(key: string): Record<string, boolean> {
  if (!key) return {}
  try { return JSON.parse(localStorage.getItem(key + '.docked') || '{}') || {} } catch (e) { return {} }
}
function keepDocked(key: string, v: Record<string, boolean>) {
  if (!key) return
  try { localStorage.setItem(key + '.docked', JSON.stringify(v)) } catch (e) { /* not kept */ }
}

export const EditorPanels = defineComponent({
  name: 'VXEditorPanels',
  props: {
    panels: {type: Array as PropType<EditorPanelDef[]>, default: () => []},
    /** where the panels open are kept (none: not kept) */
    storageKey: {type: String, default: ''},
    /** the height of the middle (the editor's): the side panels' */
    height: {type: Number, default: 0},
    /** in a wide area too, the panels float over the editor (false: beside
     *  it; a narrow area, floating always) */
    floatWide: {type: Boolean, default: true},
    /** the focus back to the editor (a panel closed) */
    onFocusEditor: {type: Function as PropType<() => void>, default: undefined},
  },
  setup(props, {slots, expose}) {
    const {t} = useI18n()
    const {smAndDown} = useDisplay()
    // the panel open of each side (a fixed one's id, or the tool's)
    // the panels open: those kept (a side never kept: its panel open by
    // default, if any)
    const kept = readOpen(props.storageKey)
    const first = (side: StripSide) => {
      if (kept[side] !== undefined) return props.panels.some((p) => p.id === kept[side]) ? kept[side] : ''
      return props.panels.find((p) => p.side === side && p.open)?.id || ''
    }
    const open = reactive<Record<StripSide, string>>({left: first('left'), right: first('right'), bottom: first('bottom')})
    const maximized = ref('')
    // the tool open: its window, its form's args, its shell, its header
    const tool = shallowRef<{ w: EditorTool, args: any[], seq: number } | null>(null)
    const toolInfo = shallowRef<any>(null)
    const toolShell = ref<any>(null)
    let seq = 0
    const widths = {
      left: useStoredSize('vx-editor-panels.left', 280, 180, 1600),
      right: useStoredSize('vx-editor-panels.right', 360, 220, 1600),
    }
    const heightB = useStoredSize('vx-editor-panels.bottom', 220, 100, 1200)

    // the width of its area (the editor's and its side panels'): narrow, the
    // panels folded, floating when opened (with a margin, not to swing at
    // the edge); else the panels open shrink to leave the editor minEditor
    const root = ref<HTMLElement | null>(null)
    const areaW = ref(0)
    const narrowArea = ref(false)
    let ro: ResizeObserver | null = null
    onMounted(() => {
      if (!root.value || typeof ResizeObserver === 'undefined') return
      ro = new ResizeObserver(([e]) => {
        const w = Math.round(e.contentRect.width)
        if (!w) return
        areaW.value = w
        if (w < compactWidth) narrowArea.value = true
        else if (w > compactWidth + 60) narrowArea.value = false
      })
      ro.observe(root.value)
    })
    onBeforeUnmount(() => ro?.disconnect())
    // narrow: the phone's layout; floating: the area narrow, the panels
    // folded (suppressed: of each side, not shown though open), a panel
    // opened over the editor
    const narrow = computed(() => smAndDown.value)
    const floating = computed(() => !smAndDown.value && (narrowArea.value || props.floatWide))
    const suppressed = reactive<Record<StripSide, boolean>>({left: false, right: false, bottom: false})
    // docked: the panels fixed in their places in an area narrow (by
    // default, floating)
    const docked = reactive<Record<string, boolean>>(readDocked(props.storageKey))
    const isDocked = (side: StripSide) => !!open[side] && !!docked[open[side]]
    // floats says the panel of side floats: the area narrow, not fixed
    const floats = (side: StripSide) => floating.value && !isDocked(side)
    // the area narrow: the floating ones folded; wide again, none
    watch(narrowArea, (v) => {
      for (const sd of ['left', 'right', 'bottom'] as StripSide[]) suppressed[sd] = v && !smAndDown.value && !isDocked(sd)
    })
    // shownId is the panel shown of side: the one open, unless folded
    const shownId = (side: StripSide) => (floating.value && suppressed[side] ? '' : open[side])
    // floatOnly shows side alone of the floating ones (the other floating
    // ones folded; the fixed ones stay)
    const floatOnly = (side: StripSide) => {
      if (!floats(side) || !narrowArea.value) {
        suppressed[side] = false
        return
      }
      for (const sd of ['left', 'right', 'bottom'] as StripSide[]) suppressed[sd] = sd !== side && floats(sd)
    }
    // toggleDock fixes the panel id in its place, or makes it float again
    const toggleDock = (id: string) => {
      docked[id] = !docked[id]
      keepDocked(props.storageKey, {...docked})
      const s = sideOf(id)
      if (s) floatOnly(s)
    }
    const minWidths = {left: 180, right: 220}
    // sideWidth is the width of the panel of side: its size, shrunk with
    // the other's when both and the editor do not fit
    const sideWidth = (side: 'left' | 'right') => {
      const size = widths[side].size.value
      const shown = (s: 'left' | 'right') => !!shownId(s) && !maximized.value && !floats(s)
      const sum = (shown('left') ? widths.left.size.value : 0) + (shown('right') ? widths.right.size.value : 0)
      const room = areaW.value - minEditor
      if (!areaW.value || sum <= room) return size
      return Math.max(minWidths[side], Math.floor(size * room / sum))
    }

    const fixed = (id: string) => props.panels.find((p) => p.id === id)
    const sideOf = (id: string): StripSide | '' =>
      fixed(id)?.side || (tool.value && tool.value.w.id === id ? 'right' : '')
    const isOpen = (id: string) => {
      const s = sideOf(id)
      return !!s && shownId(s) === id
    }
    const save = () => {
      // a tool is not kept: the fixed panel it took the place of
      const v: Record<string, string> = readOpen(props.storageKey)
      for (const s of ['left', 'right', 'bottom'] as StripSide[]) {
        if (!props.panels.some((p) => p.side === s)) continue
        v[s] = open[s] && fixed(open[s]) ? open[s] : ''
      }
      keepOpen(props.storageKey, v)
    }
    function show(id: string) {
      const s = sideOf(id)
      if (!s) return
      // a fixed panel in the tool's place: the tool cancelled
      if (s === 'right' && tool.value && open.right === tool.value.w.id && id !== tool.value.w.id) closeTool()
      floatOnly(s)
      if (open[s] === id) return
      open[s] = id
      save()
    }
    function close(id: string) {
      const s = sideOf(id)
      if (!s || open[s] !== id) return
      if (tool.value && tool.value.w.id === id) return closeTool()
      // floating in an area narrow: folded again, still open (wide again,
      // in its place)
      if (floats(s) && narrowArea.value) {
        suppressed[s] = true
        if (maximized.value === id) maximized.value = ''
        props.onFocusEditor?.()
        return
      }
      open[s] = ''
      if (maximized.value === id) maximized.value = ''
      save()
      props.onFocusEditor?.()
    }
    // closeTool: the tool's window gone (its form cancelled, done not called)
    function closeTool() {
      const w = tool.value?.w
      if (!w) return
      const shell = toolShell.value
      tool.value = null
      toolInfo.value = null
      if (open.right === w.id) open.right = ''
      if (maximized.value === w.id) maximized.value = ''
      try { const f = shell?.form?.(); if (f && f.formOpen) f.cancel() } catch (e) { /* gone */ }
      save()
      props.onFocusEditor?.()
    }
    async function openTool(w: EditorTool, ...args: any[]) {
      if (tool.value) closeTool()
      tool.value = {w, args, seq: ++seq}
      open.right = w.id
      floatOnly('right')
      await nextTick()
      for (let i = 0; i < 5 && !toolShell.value; i++) await nextTick()
      const shell = toolShell.value
      if (shell) await shell.open(...args)
      return shell
    }
    const api: EditorPanelsApi = {open: show, close, isOpen, tool: openTool}
    provide(EditorPanelsKey, api)
    expose(api)

    // toggleMax: ⤢ — the panel over the editor (in its place, as tall as the
    // dock was: maxHeight), or back
    const maxHeight = ref(0)
    const toggleMax = (id: string) => {
      if (maximized.value !== id) {
        maxHeight.value = root.value?.offsetHeight || 0
        // a panel not open opened first: maximized, it is what is seen (else
        // the editor hidden, nothing in its place)
        if (!isOpen(id)) show(id)
      }
      maximized.value = maximized.value === id ? '' : id
    }
    const onToggle = (id: string, on: boolean) => (on ? show(id) : close(id))

    // the strips' buttons: the fixed panels', then the tool's (temporary); on
    // a phone, all below
    const buttons = computed<StripButton[]>(() => {
      const bs: StripButton[] = props.panels.map((p) => ({
        id: p.id, label: p.label, icon: p.icon, side: p.side, badge: p.badge?.()}))
      if (tool.value) bs.push({id: tool.value.w.id, label: tool.value.w.label, icon: tool.value.w.icon, side: 'right', temporary: true})
      return narrow.value ? bs.map((b) => ({...b, side: 'bottom' as StripSide})) : bs
    })

    // an action's button: the main one with its title; the others with an
    // icon, the icon alone (the title their tooltip) — a narrow panel
    const actionBtn = (a: EditorPanelAction) => (a.iconOnly || (!a.primary && !!a.icon))
      ? <VBtn key={a.id} icon={a.icon} title={a.title} size="x-small" variant="text" color={a.color} disabled={a.disabled}
              href={a.href} target={a.href ? '_blank' : undefined} {...({'data-panel-action': a.id, ...(a.attrs || {})} as any)}
              onClick={() => a.onClick?.()}/>
      : <VBtn key={a.id} size="small" class="text-none" prependIcon={a.icon} disabled={a.disabled}
              variant={(a.variant || (a.primary ? 'flat' : 'text')) as any} color={a.color || (a.primary ? 'primary' : undefined)}
              href={a.href} target={a.href ? '_blank' : undefined} {...({'data-panel-action': a.id, ...(a.attrs || {})} as any)}
              onClick={() => a.onClick?.()}>{a.title}</VBtn>

    // header: the panel's icon, title, actions, ⤢ and ✕
    const header = (id: string, icon: string, label: string, actions: EditorPanelAction[], subtitle = '') => {
      const max = maximized.value === id
      return <div class="vx-ep__header" data-ep-header={id}>
        <VIcon icon={icon} size="small"/>
        <span class="vx-ep__title" data-ep-title>{label}</span>
        {subtitle && <span class="text-caption text-medium-emphasis text-no-wrap">{subtitle}</span>}
        <span class="vx-ep__spacer"/>
        {actions.map(actionBtn)}
        {floating.value && sideOf(id) && <VBtn icon={docked[id] ? 'mdi-pin-off-outline' : 'mdi-pin-outline'} size="x-small"
              variant="text" title={docked[id] ? t('floatPanel') : t('dockPanel')} {...({'data-ep-dock': id} as any)}
              onClick={() => toggleDock(id)}/>}
        <VBtn icon={max ? 'mdi-arrow-collapse' : 'mdi-arrow-expand'} size="x-small" variant="text"
              title={max ? t('collapse') : t('expand')} {...({'data-ep-expand': id} as any)} onClick={() => toggleMax(id)}/>
        <VBtn icon="mdi-close" size="x-small" variant="text" title={t('close')} {...({'data-ep-close': id} as any)}
              onClick={() => close(id)}/>
      </div>
    }

    // the tool over the editor (⤢), or back: its form told (its panel's
    // expand: the formula's CodeMirror…), its own action expand not drawn
    watch(() => !!tool.value && maximized.value === tool.value.w.id, (on) => toolInfo.value?.expand?.(on))

    // the tool's actions: the form's (its panel), Cancel the ✕'s
    const toolActions = (): EditorPanelAction[] => ((toolInfo.value && toolInfo.value.actions) || [])
      .filter((a: any) => a.id !== 'cancel' && !(a.id === 'expand' && toolInfo.value.expand))

    // a side's host: its fixed panels (shown the one open) and the tool
    const hostOf = (side: StripSide) => {
      const id = shownId(side)
      const fixedHere = props.panels.filter((p) => p.side === side)
      const toolHere = side === 'right' && tool.value
      if (!id && !fixedHere.length) return null
      // the whole screen: on a phone only; ⤢ (max) is over the editor, in its
      // row — not floating, as tall as the dock was
      const full = narrow.value
      const max = !!maximized.value && maximized.value === id
      const hidden = !id || (!!maximized.value && maximized.value !== id)
      const float = floats(side) && !full && !max
      const style: Record<string, string> = {}
      if (float && side !== 'bottom') style.width = Math.min(widths[side as 'left' | 'right'].size.value, Math.max(areaW.value - 48, 160)) + 'px'
      else if (!full && side !== 'bottom') style.width = sideWidth(side as 'left' | 'right') + 'px'
      if (!full && side === 'bottom') style.height = heightB.size.value + 'px'
      if (!full && side !== 'bottom' && props.height) style.maxHeight = props.height + 'px'
      if (max && !full && maxHeight.value) style.minHeight = maxHeight.value + 'px'
      const resize = !full && !max && !float && !hidden && (side === 'bottom'
        ? h(ResizeHandle, {direction: 'row', onStart: heightB.begin, onDrag: (d: number) => heightB.drag(d, -1), onReset: heightB.reset})
        : h(ResizeHandle, {onStart: widths[side as 'left' | 'right'].begin,
          onDrag: (d: number) => widths[side as 'left' | 'right'].drag(d, side === 'left' ? 1 : -1),
          onReset: widths[side as 'left' | 'right'].reset}))
      const box = <div class={['vx-ep__host', 'vx-ep__host--' + side, {'vx-ep__host--full': full, 'vx-ep__host--float': float}]} style={style}
                       v-show={!hidden} data-ep-host={side} data-ep-open={id || undefined}
                       onKeydown={(e: KeyboardEvent) => { if (e.key === 'Escape' && id) { e.stopPropagation(); close(id) } }}>
        {fixedHere.map((p) => <div key={p.id} class="vx-ep__panel" v-show={id === p.id} data-ep-panel={p.id}>
          {header(p.id, p.icon, p.label, p.actions?.() || [])}
          <div class="vx-ep__body">{p.render()}</div>
        </div>)}
        {toolHere && <div key={'tool:' + tool.value!.seq} class="vx-ep__panel" v-show={id === tool.value!.w.id}
                          data-ep-panel={tool.value!.w.id} data-ep-tool>
          {header(tool.value!.w.id, (toolInfo.value && toolInfo.value.icon) || tool.value!.w.icon,
            (toolInfo.value && toolInfo.value.title) || tool.value!.w.label, toolActions(),
            (toolInfo.value && toolInfo.value.subtitle) || '')}
          <div class="vx-ep__body">
            {h(tool.value!.w.component, {
              ...(tool.value!.w.props || {}), chrome: false, ref: toolShell,
              onPanel: (p: any) => { toolInfo.value = p },
              onClose: () => { if (tool.value) closeTool() },
            })}
          </div>
        </div>}
      </div>
      if (side === 'left') return [box, resize]
      return [resize, box]
    }

    return () => {
      const max = maximized.value
      const dock = <DockStrips buttons={buttons.value} isOpen={isOpen} maximized={max}
                         titles={{expand: t('expand'), restore: t('collapse'), close: t('close')}}
                         onToggle={onToggle} onExpand={toggleMax} onClose={(id: string) => close(id)}
                         v-slots={{default: () => (
        <div ref={root} class={['vx-ep', {'vx-ep--max': !!max, 'vx-ep--floating': floating.value}]} data-vx-editor-panels>
          <div class="vx-ep__row">
            {hostOf('left')}
            <div class="vx-ep__editor" v-show={!max}>{slots.default?.()}</div>
            {hostOf('right')}
          </div>
          {hostOf('bottom')}
        </div>)}}/>
      if (!slots.footer) return dock
      return <div class="vx-ep-frame">
        {dock}
        <div class="vx-ep__footer" data-ep-footer>{slots.footer()}</div>
      </div>
    }
  },
})

export default EditorPanels
