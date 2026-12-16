// EditorStudio — the studio of an editor of a text (go-rvq/rvq#37): the whole
// screen, the same strips as the compact host (EditorPanels) and, in the
// middle, a dock (the gad IDE's DockShell: dockview) of panels dragged,
// tabbed, maximized and floated — the editor, the structure, the
// annotations, the tools' windows (their actions in their group's header).
// The dock is the gad IDE's script (gadide.js, gadide.css: the meta
// mdkit-vendor's), loaded the first time the studio opens. Its layout is
// kept by storageKey; the tools open as in the compact host
// (EditorPanelsKey: tool()).
import {computed, defineComponent, h, nextTick, onBeforeUnmount, onMounted, PropType, provide, ref, shallowRef} from 'vue'
import {useTheme} from 'vuetify'
import {VBtn, VIcon, VProgressLinear} from 'vuetify/components'
import {loadVendor} from '@rvq/mdkit'
import {DockStrips, type PanelAction, type StripButton} from '@gad-lang/ide-vuetify/dock'
import {useI18n} from '@/lib/locale'
import {EditorPanelsKey, type EditorPanelAction, type EditorPanelDef, type EditorPanelsApi, type EditorTool} from './EditorPanels'

declare const window: Window & { GadIde?: { studio?: { DockShell: any, createDockState: () => any } } }

// what a layout restored keeps: the panels this studio has (not a tool's)
const TOOL = 'tool'

// asAction is a panel's action as the dock's (an icon always: the main one a
// check, a removal a bin)
function asAction(a: EditorPanelAction): PanelAction {
  const icon = a.icon || (a.primary ? 'mdi-check' : a.color === 'error' ? 'mdi-delete-outline' : 'mdi-circle-small')
  return {id: a.id, icon, title: a.title, primary: a.primary, disabled: a.disabled,
    onClick: () => { if (a.href) window.open(a.href, '_blank', 'noopener'); else a.onClick?.() }}
}

export const EditorStudio = defineComponent({
  name: 'VXEditorStudio',
  props: {
    panels: {type: Array as PropType<EditorPanelDef[]>, default: () => []},
    /** the editor, drawn in its panel */
    renderEditor: {type: Function as PropType<() => any>, required: true},
    title: {type: String, default: ''},
    /** where the layout is kept */
    storageKey: {type: String, default: 'vx-tiptap.studio'},
    onExit: {type: Function as PropType<() => void>, default: undefined},
  },
  setup(props) {
    const {t} = useI18n()
    const theme = useTheme()
    const lib = shallowRef<any>(null)
    const error = ref('')
    let dock: any = null
    const tool = shallowRef<{ w: EditorTool, seq: number } | null>(null)
    const toolInfo = shallowRef<any>(null)
    const toolShell = ref<any>(null)
    let seq = 0

    const fixed = (id: string) => props.panels.find((p) => p.id === id)
    const dv = () => dock?.api.value
    const isOpen = (id: string) => !!dock && dock.isOpen(id)

    // add puts the panel id in the dock by the editor (its side), active
    function add(id: string) {
      const api = dv()
      if (!api) return
      if (!api.getPanel(id)) {
        const def = fixed(id)
        const side = id === 'editor' ? '' : def ? def.side : 'right'
        const ref = api.getPanel('editor') ? 'editor' : api.panels[0]?.id
        const direction = side === 'left' ? 'left' : side === 'bottom' ? 'below' : 'right'
        const title = id === 'editor' ? t('editor') : def ? def.label : tool.value?.w.label || id
        api.addPanel({id, component: def || id === 'editor' ? 'panel' : TOOL, title,
          ...(ref && side ? {position: {referencePanel: ref, direction}} : {})})
        // beside the editor: a side's width, a part of the height below
        // (a third of the dock at most)
        if (ref && side) api.getPanel(id)?.api.setSize(side === 'bottom' ? {height: Math.round(api.height / 3)}
          : {width: Math.min(side === 'left' ? 300 : 420, Math.round(api.width / 3))})
      }
      api.getPanel(id)?.api.setActive()
      dock.sync()
    }
    function remove(id: string) {
      const p = dv()?.getPanel(id)
      if (p) dv().removePanel(p)
      dock?.sync()
    }
    // closeTool: the tool's window gone (its form cancelled, done not called)
    function closeTool() {
      const w = tool.value?.w
      if (!w) return
      const shell = toolShell.value
      tool.value = null
      toolInfo.value = null
      try { const f = shell?.form?.(); if (f && f.formOpen) f.cancel() } catch (e) { /* gone */ }
      remove(w.id)
    }
    async function openTool(w: EditorTool, ...args: any[]) {
      if (tool.value) closeTool()
      tool.value = {w, seq: ++seq}
      toolShell.value = null
      add(w.id)
      for (let i = 0; i < 8 && !toolShell.value; i++) await nextTick()
      const shell = toolShell.value
      if (shell) await shell.open(...args)
      return shell
    }
    const api: EditorPanelsApi = {open: add, close: (id) => (tool.value?.w.id === id ? closeTool() : remove(id)), isOpen, tool: openTool}
    provide(EditorPanelsKey, api)

    // the panels' components: each draws its own (the editor, a fixed panel)
    // — the host's API given again (a panel is mounted by the dock, apart)
    const PanelBody = defineComponent({
      props: {params: {type: Object, required: true}},
      setup(p: any) {
        provide(EditorPanelsKey, api)
        return () => {
          const id = p.params.api.id
          if (id === 'editor') return h('div', {class: 'vx-studio__editor', 'data-studio-editor': ''}, props.renderEditor())
          const def = fixed(id)
          return h('div', {class: 'vx-studio__panel', 'data-studio-panel': id}, (def ? def.render() : null) as any)
        }
      },
    })
    const ToolBody = defineComponent({
      props: {params: {type: Object, required: true}},
      setup() {
        provide(EditorPanelsKey, api)
        return () => tool.value && h('div', {class: 'vx-studio__panel', 'data-studio-tool': tool.value.w.id},
          h(tool.value.w.component, {...(tool.value.w.props || {}), key: tool.value.seq, chrome: false, ref: toolShell as any,
            onPanel: (p: any) => { toolInfo.value = p; dv()?.getPanel(tool.value!.w.id)?.api.setTitle(p?.title || tool.value!.w.label) },
            onClose: () => { if (tool.value) closeTool() }} as any))
      },
    })

    // the actions of a panel in its group's header: a fixed one's, the tool's
    // (Cancel: the ✕)
    const panelActions = (id: string): PanelAction[] | undefined => {
      if (tool.value && tool.value.w.id === id) {
        return ((toolInfo.value && toolInfo.value.actions) || []).filter((a: any) => a.id !== 'cancel').map(asAction)
      }
      return fixed(id)?.actions?.().map(asAction)
    }

    // the layout kept (the tools not)
    const load = () => {
      try { return JSON.parse(localStorage.getItem(props.storageKey) || 'null') } catch (e) { return null }
    }
    let saving: any = null
    const save = () => {
      clearTimeout(saving)
      saving = setTimeout(() => {
        const a = dv()
        if (!a) return
        try { localStorage.setItem(props.storageKey, JSON.stringify(a.toJSON())) } catch (e) { /* not kept */ }
      }, 300)
    }
    let offs: any[] = []
    function ready(e: any) {
      const a = e.api
      const known = (id: string) => id === 'editor' || !!fixed(id)
      let restored = false
      const saved = load()
      if (saved && saved.grid) {
        try {
          a.fromJSON(saved)
          for (const p of [...a.panels]) if (!known(p.id)) a.removePanel(p)
          restored = !!a.getPanel('editor')
        } catch (err) {
          a.clear()
        }
      }
      // the default: the editor, and its panels by it — once the dock has
      // its size (the studio opens in a transition: none until then), their
      // sizes taken from it
      const build = () => {
        a.clear()
        a.addPanel({id: 'editor', component: 'panel', title: t('editor')})
        for (const p of props.panels) if (p.open || p.side === 'left') add(p.id)
        a.getPanel('editor')?.api.setActive()
      }
      if (!restored) {
        const t0 = Date.now()
        const when = () => (a.width > 200 || Date.now() - t0 > 2000 ? build() : requestAnimationFrame(when))
        when()
      }
      offs = [
        a.onDidLayoutChange(save),
        // a tool closed by its tab: gone
        a.onDidRemovePanel((p: any) => { if (tool.value && p.id === tool.value.w.id) { tool.value = null; toolInfo.value = null } }),
      ]
    }
    onBeforeUnmount(() => { offs.forEach((o) => o.dispose()); clearTimeout(saving) })

    onMounted(async () => {
      try {
        await Promise.all([loadVendor('gadide-css', ''), loadVendor('gadide', 'GadIde')])
        const s = window.GadIde?.studio
        if (!s) throw new Error('the studio did not register (gadide.js)')
        dock = s.createDockState()
        lib.value = s
      } catch (e: any) {
        error.value = String(e && e.message ? e.message : e)
      }
    })

    // the strips: the editor and the fixed panels, the tool's while open
    const buttons = computed<StripButton[]>(() => {
      dock?.visible.size
      const bs: StripButton[] = [{id: 'editor', label: t('editor'), icon: 'mdi-file-document-edit-outline', side: 'left'},
        ...props.panels.map((p) => ({id: p.id, label: p.label, icon: p.icon, side: p.side, badge: p.badge?.()}))]
      if (tool.value) bs.push({id: tool.value.w.id, label: tool.value.w.label, icon: tool.value.w.icon, side: 'right', temporary: true})
      return bs
    })
    const components = {panel: PanelBody, [TOOL]: ToolBody}

    return () => <div class="vx-studio" data-vx-studio>
      <div class="vx-studio__bar">
        <VIcon icon="mdi-view-dashboard-edit-outline" size="small"/>
        <span class="vx-studio__title">{props.title || t('editor')}</span>
        <span class="vx-ep__spacer"/>
        <VBtn size="small" variant="text" prependIcon="mdi-fullscreen-exit" class="text-none" text={t('close')}
              {...({'data-studio-exit': ''} as any)} onClick={() => props.onExit?.()}/>
      </div>
      {error.value ? <pre class="text-error pa-4" data-studio-error>{error.value}</pre>
        : !lib.value ? <VProgressLinear indeterminate color="primary"/>
          : <DockStrips buttons={buttons.value} isOpen={(id: string) => dock.isOpen(id)} maximized={dock.maximized.value}
                        titles={{expand: t('expand'), restore: t('collapse'), close: t('close')}}
                        onToggle={(id: string, show: boolean) => (show ? add(id) : api.close(id))}
                        onExpand={(id: string) => dock.toggleMaximized(id)} onClose={(id: string) => api.close(id)}
                        v-slots={{default: () => h(lib.value.DockShell, {
                          components, state: dock, dark: theme.global.current.value.dark, panelActions,
                          groupActions: {maximize: true, float: true, close: true},
                          titles: {expand: t('expand'), restore: t('collapse'), close: t('close'), float: t('studioFloat')},
                          onReady: ready,
                        })}}/>}
    </div>
  },
})

export default EditorStudio
