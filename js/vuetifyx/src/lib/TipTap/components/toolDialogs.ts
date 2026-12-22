// The windows of vuetify-pro-tiptap's buttons (Link, Image, Video: their
// dialogComponent) and of the preview in the panel of the editor's host
// (go-rvq/rvq#37): with a host (EditorPanels, the studio), the click on the
// button opens the tool in its right panel — a form of mdkit's shape
// (formMixin: open(…, done), its `panel`) in panelOf —; without, the dialog
// of before (the fallback, drawn as the button's child: activator parent).
import {defineComponent, h, inject, markRaw, onBeforeUnmount, onMounted, ref, type Component} from 'vue'
import type {Editor} from '@tiptap/vue-3'
import {NodeSelection, TextSelection} from '@tiptap/pm/state'
import {VTab, VTabs, VTextField, VWindow, VWindowItem} from 'vuetify/components'
import {useLocale} from 'vuetify-pro-tiptap'
import {formMixin, LinkPickerPanel, panelOf} from '@rvq/mdkit'
import {useI18n} from '@/lib/locale'
import {mdkitWords} from '@/lib/locale/mdkit'
import {EditorPanelsKey, type EditorPanelsApi} from '../EditorPanels'

type Opener = (host: EditorPanelsApi, attrs: Record<string, any>) => void

// toolDialog is the dialogComponent of a button: the fallback's dialog, or —
// with a host — a hidden mark whose button (its .v-btn) opens the tool by
// opener (made in the setup: setupOpener)
export function toolDialog(fallback: Component, setupOpener: () => Opener) {
  return markRaw(defineComponent({
    name: 'VXTipTapToolDialog',
    inheritAttrs: false,
    setup(_, {attrs}) {
      const host = inject(EditorPanelsKey, null)
      const mark = ref<HTMLElement | null>(null)
      const opener = setupOpener()
      let btn: HTMLElement | null = null
      const onClick = () => host && opener(host, attrs)
      onMounted(() => {
        if (!host || !mark.value) return
        btn = mark.value.closest('.v-btn')
        btn?.addEventListener('click', onClick)
      })
      onBeforeUnmount(() => btn?.removeEventListener('click', onClick))
      return () => host ? h('span', {ref: mark, hidden: true, 'data-tool-dialog': ''}) : h(fallback, attrs)
    }
  }))
}

// keepSelection: the selection of editor now, put back by the function
// returned (the text changed meanwhile: what is left of it) — a panel is not
// modal, the cursor may move while it is open
export function keepSelection(editor: Editor) {
  const sel = editor.state.selection
  const node = sel instanceof NodeSelection
  const {from, to} = sel
  return () => {
    const size = editor.state.doc.content.size
    if (from > size) return
    try {
      const tr = editor.state.tr.setSelection(node ? NodeSelection.create(editor.state.doc, from) : TextSelection.create(editor.state.doc, from, Math.min(to, size)))
      editor.view.dispatch(tr)
    } catch (e) { /* no longer there: where the cursor is */ }
  }
}

// linkOpener: rvq mdkit's link picker (LinkDialog's form) in the panel
export const linkOpener = (): Opener => {
  const {t} = useI18n()
  const words = mdkitWords(t).link
  return (host, {editor}: Record<string, any>) => {
    const ed = editor as Editor
    ed.chain().extendMarkRange('link').run()
    const {from, to} = ed.state.selection
    const text = ed.state.doc.textBetween(from, to, ' ')
    const a = ed.getAttributes('link')
    const back = keepSelection(ed)
    host.tool({id: 'link', label: words.title || 'Link', icon: 'mdi-link-variant', component: LinkPickerPanel,
      props: {words, targets: true, icons: true}},
    {href: a.href || '', target: a.href ? (a.target || '') : '_blank', text, icon: a.icon || ''},
    (link: { href: string, target: string | null, text?: string, icon?: string | null } | null) => {
      back()
      const chain = ed.chain().focus().extendMarkRange('link')
      if (!link) return chain.unsetLink().run()
      const attrs = {href: link.href, target: link.target, icon: link.icon || null}
      if (link.text && link.text !== text) chain.insertContent({type: 'text', text: link.text, marks: [{type: 'link', attrs}]}).run()
      else chain.setLink(attrs).run()
    })
  }
}

// ImageForm: the tabs of the image (the editor's imageTabs: the source, a
// library…) on its attributes; Apply sets the image
const ImageForm = defineComponent({
  name: 'VXTipTapImageForm',
  mixins: [formMixin],
  props: {
    imageTabs: {type: Array as () => any[], default: () => []},
    upload: {type: Function, default: undefined},
    cancelTitle: {type: String, default: 'Cancel'},
    applyTitle: {type: String, default: ''}
  },
  setup() {
    const {t} = useLocale()
    return {pt: t}
  },
  data: () => ({form: {} as Record<string, any>, tab: 0, key: 0}),
  computed: {
    panel(): any {
      const pt = (this as any).pt as (k: string) => string
      return {title: pt('editor.image.dialog.title'), icon: 'mdi-image-outline', flush: true,
        actions: [
          {id: 'cancel', title: (this as any).cancelTitle, onClick: () => (this as any).cancel()},
          {id: 'apply', primary: true, title: (this as any).applyTitle || pt('editor.image.dialog.button.apply'), disabled: !(this as any).form.src,
            attrs: {'data-image-apply': ''}, onClick: () => (this as any).finish({...(this as any).form})}
        ]}
    }
  },
  methods: {
    open(attrs: Record<string, any>, done: (v: any) => void) {
      const self = this as any
      self.form = {lockAspectRatio: true, ...(attrs || {})}
      self.done = done
      self.tab = 0
      self.key++
      self.formOpen = true
    }
  },
  render() {
    const self = this as any
    const tabs = self.imageTabs as any[]
    return h('div', {key: self.key, 'data-image-form': ''}, [
      tabs.length > 1 ? h(VTabs, {modelValue: self.tab, 'onUpdate:modelValue': (v: any) => (self.tab = v), density: 'compact'},
        () => tabs.map((it, i) => h(VTab, {value: i}, () => it.name))) : null,
      h(VWindow, {modelValue: self.tab, class: 'pa-3'}, () => tabs.map((it, i) => h(VWindowItem, {value: i}, () =>
        h(it.component, {...(it.props || {}), modelValue: self.form, 'onUpdate:modelValue': (v: any) => (self.form = v), upload: self.upload, t: self.pt}))))
    ])
  }
})
export const ImagePanel = markRaw(panelOf(ImageForm, {name: 'VXTipTapImagePanel', attrs: {'data-image-panel': ''}}))

// imageOpener: the image selected (its attributes), set by the form's
export const imageOpener = (): Opener => {
  const {t} = useLocale()
  const lw = mdkitWords(useI18n().t).link
  return (host, {editor, imageTabs, hiddenTabs, upload}: Record<string, any>) => {
    const ed = editor as Editor
    const sel = ed.state.selection as NodeSelection
    const node = sel instanceof NodeSelection && sel.node.type.name === 'image' ? sel.node : null
    const back = keepSelection(ed)
    // the tabs of pro-tiptap of their own (url, upload) are hidden by the
    // editor: its own tabs only
    const tabs = (imageTabs || []).filter((it: any) => !it.type || !(hiddenTabs || []).includes(it.type))
    host.tool({id: 'image', label: t.value('editor.image.tooltip'), icon: 'mdi-image-outline', component: ImagePanel,
      props: {imageTabs: tabs, upload, cancelTitle: lw.cancel, applyTitle: lw.apply}}, node ? {...node.attrs} : {}, (form: Record<string, any>) => {
      if (!form?.src) return
      back()
      ed.chain().focus().setImage({...form, src: form.src, height: form.lockAspectRatio ? undefined : form.height}).run()
    })
  }
}

// VideoForm: the address of the video
const VideoForm = defineComponent({
  name: 'VXTipTapVideoForm',
  mixins: [formMixin],
  props: {
    cancelTitle: {type: String, default: 'Cancel'},
    applyTitle: {type: String, default: ''}
  },
  setup() {
    const {t} = useLocale()
    return {pt: t}
  },
  data: () => ({url: '', key: 0}),
  computed: {
    panel(): any {
      const pt = (this as any).pt as (k: string) => string
      return {title: pt('editor.video.dialog.title'), icon: 'mdi-video-outline',
        actions: [
          {id: 'cancel', title: (this as any).cancelTitle, onClick: () => (this as any).cancel()},
          {id: 'apply', primary: true, title: (this as any).applyTitle || pt('editor.video.dialog.button.apply'), disabled: !(this as any).url,
            attrs: {'data-video-apply': ''}, onClick: () => (this as any).finish((this as any).url)}
        ]}
    }
  },
  methods: {
    open(src: string, done: (v: any) => void) {
      const self = this as any
      self.url = src || ''
      self.done = done
      self.key++
      self.formOpen = true
    }
  },
  render() {
    const self = this as any
    return h(VTextField, {key: self.key, modelValue: self.url, 'onUpdate:modelValue': (v: string) => (self.url = v),
      label: self.pt('editor.video.dialog.link'), hideDetails: true, autofocus: true, 'data-video-url': ''})
  }
})
export const VideoPanel = markRaw(panelOf(VideoForm, {name: 'VXTipTapVideoPanel', attrs: {'data-video-panel': ''}}))

// videoOpener: the video there (its address), set by the form's
export const videoOpener = (): Opener => {
  const {t} = useLocale()
  const lw = mdkitWords(useI18n().t).link
  return (host, {editor}: Record<string, any>) => {
    const ed = editor as Editor
    const back = keepSelection(ed)
    host.tool({id: 'video', label: t.value('editor.video.tooltip'), icon: 'mdi-video-outline', component: VideoPanel,
      props: {cancelTitle: lw.cancel, applyTitle: lw.apply}},
      ed.getAttributes('video').src || '', (src: string) => {
        if (!src) return
        back()
        ed.chain().focus().setVideo({src}).run()
      })
  }
}

// PreviewForm: the preview of the text (the editor's slot preview), drawn
// while it is open; nothing to apply
const PreviewForm = defineComponent({
  name: 'VXTipTapPreviewForm',
  mixins: [formMixin],
  props: {
    title: {type: String, default: 'Preview'},
    component: {type: [Object, Function], default: undefined},
    editor: {type: Object, default: undefined},
    componentProps: {type: Object, default: undefined},
    t: {type: Function, default: undefined}
  },
  data: () => ({key: 0}),
  computed: {
    panel(): any {
      return {title: (this as any).title, icon: 'mdi-eye', actions: []}
    }
  },
  methods: {
    open(done?: (v: any) => void) {
      const self = this as any
      self.done = done || null
      self.key++
      self.formOpen = true
    }
  },
  render() {
    const self = this as any
    if (!self.formOpen || !self.component) return null
    return h('div', {key: self.key, 'data-preview-panel-body': ''},
      [h(self.component, {editor: self.editor, t: self.t, ...(self.componentProps || {})})])
  }
})
export const PreviewPanel = markRaw(panelOf(PreviewForm, {name: 'VXTipTapPreviewPanel', attrs: {'data-preview-panel': ''}}))
