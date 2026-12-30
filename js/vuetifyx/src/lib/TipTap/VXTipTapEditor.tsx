import {genericComponent, type GenericProps, propsFactory, useRender} from 'vuetify/lib/util/index'

import {computed, inject, markRaw, onBeforeUnmount, ModelRef, PropType, ref, Ref, shallowRef, toValue, useId, useModel, watch} from 'vue'
import {VAlert, VBtn, VCard, VCardText, VDialog, VDivider, VIcon, VMessages, VToolbar, VToolbarTitle, VTooltip} from 'vuetify/components'

import {makeComponentProps} from 'vuetify/lib/composables/component'
import {type DensityProps, makeDensityProps} from 'vuetify/lib/composables/density'
import {makeThemeProps} from 'vuetify/lib/composables/theme'
import {useI18n} from '@/lib/locale'
import {mdkitWords} from '@/lib/locale/mdkit'
import {HelpDialog, HelpPanel, LinkIcon, configure as configureMdkit, withCodeMirror} from '@rvq/mdkit'
import {tiptapPlugins} from './plugins'
import type {AnnotationEvent, AnnotationsConfig} from './plugins/annotations/extension'
import AnnotationsPanel from './components/AnnotationsPanel.vue'
import StructurePanel from './components/StructurePanel.vue'
import NotesPanel from './components/NotesPanel.vue'
import CitationsPanel from './components/CitationsPanel.vue'
import {EditorPanels, type EditorPanelDef, type EditorPanelsApi} from './EditorPanels'
import {EditorStudio} from './EditorStudio'
import studio from './extensions/studio'

import {Heading as TiptapHeading, Level as TiptapHeadingLevel} from '@tiptap/extension-heading'
import {Blockquote as TiptapBlockquote} from '@tiptap/extension-blockquote'

import { Portal } from '@rvq/portal'
import {unrefElement, useResizeObserver} from '@vueuse/core'

// https://github.com/go-rvq/vuetify-pro-tiptap
import {
  BaseKit,
  BlockquoteMenuItem,
  BlockTypeSelector,
  Bold,
  BulletList,
  Clear,
  CodeBlockMenuItem,
  Color,
  defaultBubbleList,
  FontSize,
  Highlight,
  History,
  HorizontalRule,
  Image,
  Indent,
  Italic,
  Link,
  locale as ttLocale,
  OrderedList,
  Strike,
  SubAndSuperScript,
  Table,
  TaskList,
  TextAlign,
  Underline,
  Video,
  useContext,
  VuetifyTiptap
} from 'vuetify-pro-tiptap'

import './VXTipTapEditor.scss'

// The editor has no theme of its own: "std", a theme it has not — its
// colors and marks off —, so the content looks as it is read, the admin's
// standard content (web.StdContentCSS). The theme is the plugin's (its
// prop is read only when it changes).
useContext().state.defaultMarkdownTheme = 'std'

import preview from './extensions/preview'
import help from './extensions/help'
import sourcecode from './extensions/sourcecode'
import {Iframe} from './extensions/iframe'
import LinkDialog from './components/LinkDialog.vue'
import {imageOpener, linkOpener, toolDialog, videoOpener} from './components/toolDialogs'
import {selectTable, tableView} from './components/collapsedTable'
import {default as ImageTab} from './components/Image'
import StoreImageTab from './components/StoreImageTab.vue'
import {type MediaStore, putTo, toDisplay, toStored} from './components/mediaStores'

import 'vuetify-pro-tiptap/style.css'
import 'vuetify-pro-tiptap/styles/editor.css'
import 'vuetify-pro-tiptap/styles/markdown.css'
import './styles/markdown/github.scss'

import {Editor, JSONContent} from '@tiptap/core'
import {makeInputProps} from '../util'
import {InlineTemplateCode} from '@/lib/TipTap/extensions/script/extension'
import {TemplateCodeValue} from '@/lib/TipTap/extensions/script-value/extension'
import {ToolsButton} from '@/lib/TipTap/extensions/tools-button/extension'
import {CopyAndPasteContentItem} from '@/lib/TipTap/extensions/tools-button/tools/CopyAndPasteContent'
import {CodeBlock} from '@/lib/TipTap/extensions/codeblock/types'
import {ScriptBlockMenuItemBuilder} from '@/lib/TipTap/extensions/script-block/extension'
import {ScriptBlock} from '@/lib/TipTap/extensions/script-block/types'
import {VXBtn} from '@/lib/VXBtn'
import {asCard, cardName} from '@/lib/compare/cards'
import {CompareMarks, compareSlotKey, tiptapSide} from '@/lib/compare/sides'

export type ModelType = string | JSONContent

export type VXTipTapEditorSlotProps<T> = {
  sorting: ModelRef<boolean>
  label: Ref<string | undefined>
  items: Ref<T[]>
  itemTitle: (item: T) => any
  itemKey: (item: T) => any
}

export const makeProps = propsFactory({
  label: { type: String, default: '' },
  // helpHref: the address of the guide of the editor (a ? beside the label)
  helpHref: { type: String, default: '' },
  // sheetsHelpHref: the address of the guide of the Sheets (the help of the
  // formulas of the table builder)
  sheetsHelpHref: { type: String, default: '' },
  // formulasHelpHref: the address of the guide of the formulas (the help of
  // the formula panel)
  formulasHelpHref: { type: String, default: '' },
  // helpDoc: where the guide is asked as data (rvq userdocs DocHandler):
  // the ? opens it in a dialog (mdkit's help dialog), helpHref its page
  helpDoc: { type: String, default: '' },
  placeHolder: { type: String, default: '' },
  modelValue: { default: () => '' },
  readonly: { type: Boolean, default: false },
  template: { type: Boolean, default: false },
  output: {
    type: String as PropType<'html' | 'json' | 'text'>, default: 'json'
  },
  outlined: { type: Boolean, default: true },
  dense: { type: Boolean, default: false },
  hideToolbar: { type: Boolean, default: false },
  disableToolbar: { type: Boolean, default: false },
  /** maxWidth: no longer of the text — in the host of its panels (its IDE
   * mode) the text takes the whole width, no margin */
  maxWidth: { type: Number, default: 900 },
  maxHeight: { type: Number, default: 500 },
  /** fill: the editor takes the height of its area (a form that fills it,
   * go-rvq/rvq#41) — no max height, the scroll in the text */
  fill: { type: Boolean, default: false },
  /** panelsFloatWide: in a wide area too, its panels (the structure, the
   * annotations) float over the text — false: beside it (EditorPanels
   * floatWide) */
  panelsFloatWide: { type: Boolean, default: true },
  readonlyClass: { type: String, default: '' },
  headings: { type: Array<TiptapHeadingLevel>, default: [1, 2, 3, 4, 5, 6] },
  viewerProps: { type: Object, default: () => ({}) },
  // plugins are the names of the plugins of the editor (plugins/index.ts:
  // footnotes, tables, an application's)
  plugins: { type: Array as PropType<string[]>, default: () => [] },
  // citations are the references the text may cite (the plugin citations):
  // their key and title
  citations: { type: Array as PropType<{ key: string, title: string }[]>, default: () => [] },
  // annotations are the annotations of the text (the plugin annotations,
  // go-rvq/rvq#30): theirs, who reads, what they may do; only, annotate only
  // (the text not changed). null, none: the editor as it is
  annotations: { type: Object as PropType<AnnotationsConfig | null>, default: null },
  // mediaStores are the stores of media of the text (rvq admin/mediastore):
  // each a tab of the image (its images), its files shown at its display
  // base and kept as "store:<name>/<path>"; uploadStore, the one an image
  // sent (dropped, pasted, chosen) goes to — checked by the page's guard
  // first —; none, kept in the text (a data URL)
  mediaStores: { type: Array as PropType<MediaStore[]>, default: () => [] },
  uploadStore: { type: String, default: '' },
  // citationTitles are the names of the keys of citations, resolved by the
  // application (go-rvq/rvq#31): its event "citations" asks them for keys it
  // has none of; citationPrefixes, the prefixes of keys typed as text that
  // become citations (pub:, sec:…)
  citationTitles: { type: Object as PropType<Record<string, any> | null>, default: null },
  citationPrefixes: { type: Array as PropType<string[]>, default: () => [] },
  // citationSources are the sources of citations of the application: tabs
  // of the dialog of a citation (another publication, a cross-reference…)
  citationSources: { type: Array as PropType<any[]>, default: () => [] },
  // fields are the fields of the plugin fields (go-rvq/rvq#45): groups of
  // them (label, fields: name, label, hint, sample); changed, the editor's too
  fields: { type: Array as PropType<any[]>, default: () => [] },
  // toolbar: the names of the extensions of the bar of a small editor (bold,
  // italic, underline, textAlign, fontSize, history…) — none, all; the
  // plugins' always
  toolbar: { type: Array as PropType<string[]>, default: () => [] },
  ...makeComponentProps(),
  ...makeDensityProps(),
  ...makeThemeProps(),
  ...makeInputProps()
}, 'VXTipTapEditor')

type ItemType<T> = T extends readonly (infer U)[] ? U : never

export type VXTipTapEditorSlots<T> = {
  help: Object
  preview: Object
  viewer: Object
  message: Object
  details: Object
  'select-image': Object
}

// the windows of Link, Image, Video (go-rvq/rvq#37): in the panel of the
// editor's host, else pro-tiptap's dialogs (Image's and Video's own)
const linkDialog = toolDialog(LinkDialog, linkOpener)
const imageDialog = toolDialog((Image as any).options.dialogComponent(), imageOpener)
const videoDialog = toolDialog((Video as any).options.dialogComponent(), videoOpener)

// blockLines is an HTML a block a line: what a comparison of texts reads
const blockLines = (html: string) => {
  const box = document.createElement('template')
  box.innerHTML = html
  return [...box.content.childNodes].map((n) => (n as Element).outerHTML ?? n.textContent).filter((s) => s.trim()).join('\n')
}

const printScript = `this.classList.remove('overflow-y-auto');this.style.maxHeight='inherit'`

export interface PI extends DensityProps {
  label?: String
  placeHolder?: String
  hint?: String
  modelValue?: ModelType
  readonly?: Boolean
  output?: string
  outlined?: Boolean
  dense?: Boolean
  hideToolbar?: Boolean
  disableToolbar?: Boolean
  errorMessages?: string | string[] | null
  maxWidth?: Number
  maxHeight?: Number
  headings?: TiptapHeadingLevel[]
  viewerProps?: Object
  plugins?: string[]
  citations?: { key: string, title: string }[]
  'onUpdate:modelValue'?: (value: ModelType) => void
}

export interface Exposed {
  vuetifyTiptap: typeof VuetifyTiptap;
}

export const VXTipTapEditor = genericComponent<new <T extends readonly any[]>(
  props: PI,
  slots: VXTipTapEditorSlots<ItemType<T>>
) => GenericProps<typeof props, typeof slots>>()({
  name: 'VXTipTapEditor',

  props: makeProps(),

  emits: {
    'update:modelValue': (value: any) => true,
    'editor': (value: Editor) => true,
    // an annotation made, changed, resolved…; the anchors where they are now
    'annotation': (value: AnnotationEvent) => true,
    // the keys of citations with no name: the application resolves them
    'citations': (keys: string[]) => true
  },

  setup(props, { expose, slots, emit }) {
    // what the editor emitted last: as it was (lastRaw), as the field got it (lastOut)
    let lastRaw: any
    // the cursor to restore in the editor of the other mode (switchStudio)
    let caret: { from: number, to: number } | null = null
    let lastOut: any
    const { t, locale } = useI18n()
    // a side of a comparison (vx-editor-compare): the editor alone, whole, its
    // blocks marked there
    const compare = inject(compareSlotKey, null)
    // in it, what draws much is a card (compare/cards.ts)
    const cardWords = () => ({video: t('diffVideo'), embed: t('diffEmbed')})
    const cardTitle = (n: any) => cardName(n, t)

    ttLocale.setLang((locale.value as any) as string)

    // the guide of the Sheets, the table builder's help
    if (props.sheetsHelpHref) configureMdkit({sheetsHelp: props.sheetsHelpHref})
    if (props.formulasHelpHref) configureMdkit({formulasHelp: props.formulasHelpHref})
    // the plugins of the editor, and the HTML the field keeps by them
    const plugins = tiptapPlugins(props.annotations ? [...props.plugins, 'annotations'] : props.plugins),
      // annotate only: no bar, no bubble of formatting
      annotateOnly = !!props.annotations?.only,
      // the files of the stores: kept as their references (toStored), shown at
      // their display addresses (toDisplay)
      stores = (): MediaStore[] => props.mediaStores || [],
      output = (v: any) => {
        if (typeof v !== 'string') return v
        const html = toStored(plugins.reduce((html, p) => p.output ? p.output(html) : html, v), stores())
        return compare?.lines ? blockLines(html) : html
      }

    const imageTabs: any[] = [
      { name: t('home'), component: markRaw(ImageTab as Object) }
    ]

    // a tab of each store of media: its images
    for (const st of (props.mediaStores || [])) {
      imageTabs.push({ name: st.title, props: { store: st }, component: markRaw(StoreImageTab as Object) })
    }

    if (slots['select-image']) {
      imageTabs.push({
        name: t('select'),
        component: markRaw(slots['select-image'] as Object)
      })
    }

    const toSize = (str: any) => {
        const s = '' + str
        return /^\d+$/.test(s) ? s + 'px' : s
      },
      model = useModel(props, 'modelValue'),
      // the editor's value: its own (lastRaw) when the field's is what it
      // emitted (lastOut: made by the plugins' output) — its echo, no change
      inner = () => (lastOut !== undefined && model.value === lastOut ? lastRaw : toDisplay(model.value, stores())),
      helpVisible = ref(false),
      // the dialog of the guide (helpDoc)
      helpDialog = ref<any>(null),
      helpExpanded = ref(false),
      extensions = [
        BaseKit.configure({
          placeholder: {
            placeholder: props.placeHolder
          },
          bubble: {
            defaultBubbleList: editor => {
              // You can customize the bubble menu here
              return annotateOnly ? [] : defaultBubbleList(editor) // default customize bubble list
            }
          }
        }),
        BlockTypeSelector.configure({
          headingLevels: props.headings,
          items: ({ editor, t: tt }) => [
            BlockquoteMenuItem({ editor, t: tt }),
            CodeBlockMenuItem({ editor, t: tt }),
            ...(props.template ? [ScriptBlockMenuItemBuilder(editor, t)] : [])
          ]
        }),
        Bold,
        Italic,
        Underline,
        Strike,
        sourcecode.configure({
          divider: true
        }),
        ...(props.template ? [
          InlineTemplateCode.configure({}),
          TemplateCodeValue.configure({ divider: true })
        ] : []),
        TiptapHeading,
        // its code blocks edited by CodeMirror, their language chosen (rvq
        // mdkit) — not a template's, whose blocks hold its script nodes
        props.template ? CodeBlock.configure({ template: true }) : withCodeMirror(CodeBlock).configure({ template: false }),
        TiptapBlockquote,
        ScriptBlock,
        TextAlign,
        FontSize,
        Color,
        Highlight.configure({
          divider: true
        }),
        SubAndSuperScript.configure({
          divider: true
        }),
        Clear.configure({
          divider: true
        }),
        BulletList,
        OrderedList,
        TaskList,
        Indent.configure({
          divider: true
        }),
        // Link, Image, Video: in the panel of the host (go-rvq/rvq#37), else
        // their dialogs
        Link.configure({
          dialogComponent: () => linkDialog
        }),
        // the icon of a link (data-icon: rvq mdkit's)
        LinkIcon,
        Image.configure({
          imageTabs: imageTabs,
          width: 500,
          hiddenTabs: ['url', 'upload'],
          allowBase64: true,
          // an image sent: to the store of upload (its display address:
          // kept as its reference by output), else in the text
          upload(file: File) {
            const st = stores().find(s => s.name === props.uploadStore)
            if (st) return putTo(st, file).then(it => it.url)
            const url = URL.createObjectURL(file)
            return Promise.resolve(url)
          },
          dialogComponent: () => imageDialog
        }),
        Video.configure({
          dialogComponent: () => videoDialog
        }),
        Iframe,
        Table.configure({
          divider: true,
          cellMinWidth: 100,
          // a table collapsed: a card in the editor (go-rvq/rvq#37)
          View: tableView({
            // whole: only read, or annotating only
            all: !!compare,
            whole: !!props.readonly || annotateOnly || (!!compare && !compare.editable),
            words: () => ({table: t('editorCollapsedTable'), sheet: t('editorCollapsedSheet'), rowsCols: t('editorCollapsedSize'),
              formulas: t('editorCollapsedFormulas'), pinned: t('editorCollapsedPinned'), open: t('editorCollapsedOpen'),
              show: t('editorCollapsedShow'), uncollapse: t('editorCollapsedUncollapse')}),
            open: (view, pos) => {
              selectTable(view, pos)
              ;(editor.value?.storage as any)?.mdkitTables?.open?.()
            }
          }) as any
        }),
        HorizontalRule,
        // CodeBlock.configure({ divider: true }),
        History.configure({ divider: true }),
        preview.configure({ spacer: true, component: slots['preview'] }),
        // ⛶: the editor in its studio (go-rvq/rvq#37)
        ...(compare ? [] : [studio.configure({
          onOpen: () => switchStudio(true)
        })]),
        ...(slots.help ? [help.configure({
          modelValue: helpVisible
        })] : []),
        ToolsButton.configure({
          items: [CopyAndPasteContentItem()]
        }),
        ...(compare ? [CompareMarks] : []),
      ].filter((e: any) => {
        // a small bar (toolbar): the kit and the ones named
        const only = props.toolbar as string[]
        return !only?.length || e?.name === 'base-kit' || only.includes(e?.name) || e?.name === 'vxCompareMarks'
      }).concat(
        // the plugins' (their buttons after the editor's own), always
        plugins.flatMap((p) => p.extensions?.({
          t, plugins: props.plugins as string[], citations: props.citations as any,
          annotations: props.annotations as any, emit: (name: string, v: any) => emit(name as any, v),
          citationTitles: props.citationTitles as any, citationPrefixes: props.citationPrefixes as string[],
          citationSources: props.citationSources as any, fields: props.fields as any
        }) ?? []) as any[]
      ).map((e: any) => (compare ? asCard(e, cardWords) : e)),
      messages = computed(() => {
        if (props.errorMessages?.length) {
          return props.errorMessages
        } else if (props.hint) {
          return props.hint
        } else {
          return props.messages
        }
      }),
      uid = useId(),
      id = computed(() => props.id || `input-${uid}`),
      messagesId = computed(() => `${id.value}-messages`),
      slotProps = computed(() => ({
        id,
        messagesId,
        density: props.density
      })),
      // the editor drawn: in its place, or in the studio (a panel of the dock
      // draws it there: a ref of each)
      studioOn = ref(false),
      // switchStudio: into the studio (on) or back, the cursor kept (the
      // other mode's editor is another)
      switchStudio = (on: boolean) => {
        const sel = editor.value?.state.selection
        caret = sel ? {from: sel.from, to: sel.to} : null
        studioOn.value = on
      },
      compactTiptap = shallowRef<any>(null),
      studioTiptap = shallowRef<any>(null),
      vuetifyTiptap = computed<any>(() => (studioOn.value ? studioTiptap.value : compactTiptap.value)),
      editor = computed(() => vuetifyTiptap.value?.editor),
      // the editor made: the panel of the annotations drawn
      editorReady = computed(() => !!vuetifyTiptap.value?.editor),
      // the host of its panels (go-rvq/rvq#37): the annotations open (their
      // count on the strip), the panels
      panelsHost = ref<EditorPanelsApi | null>(null),
      annotCount = ref(0),
      hasPlugin = (name: string) => !annotateOnly && ((props.plugins || []) as string[]).includes(name),
      panelDefs = computed<EditorPanelDef[]>(() => [
        {id: 'structure', label: t('editorStructure'), icon: 'mdi-format-list-bulleted-type', side: 'left',
          render: () => editorReady.value ? <StructurePanel editor={editor.value} /> : null},
        ...(props.annotations ? [{id: 'annotations', label: t('annotTitle'), icon: 'mdi-comment-text-multiple-outline',
          side: 'right' as const, open: true, badge: () => annotCount.value,
          render: () => editorReady.value ? <AnnotationsPanel editor={editor.value}
            onCount={(n: number) => (annotCount.value = n)} onReveal={() => panelsHost.value?.open('annotations')} /> : null}] : []),
        // below: the footnotes, the citations of the text (their plugins on)
        ...(hasPlugin('footnotes') ? [{id: 'notes', label: t('editorNotes'), icon: 'mdi-format-superscript', side: 'bottom' as const,
          render: () => editorReady.value ? <NotesPanel editor={editor.value} /> : null,
          actions: () => [{id: 'new', title: t('editorNoteNew'), icon: 'mdi-plus', iconOnly: true, attrs: {'data-notes-new': ''},
            onClick: () => (editor.value?.storage as any)?.mdkitFootnotes?.open?.()}]}] : []),
        ...(hasPlugin('citations') ? [{id: 'citations', label: t('editorCitations'), icon: 'mdi-format-quote-open', side: 'bottom' as const,
          render: () => editorReady.value ? <CitationsPanel editor={editor.value} /> : null,
          actions: () => [{id: 'new', title: t('editorCitationNew'), icon: 'mdi-plus', iconOnly: true, attrs: {'data-citations-new': ''},
            onClick: () => (editor.value?.storage as any)?.citations?.open?.()}]}] : [])
      ]),
      // openHelp: the guide of the editor — in a panel of the host, else its
      // dialog
      openHelp = () => {
        if (panelsHost.value) panelsHost.value.tool({id: 'help', label: mdkitWords(t).blocks.editorGuide, icon: 'mdi-help-circle-outline',
          component: HelpPanel, props: {href: props.helpHref, words: mdkitWords(t).help}}, props.helpDoc)
        else helpDialog.value?.open(props.helpDoc)
      },
      editorHeight = ref(0)

    // observed its element only: the root of the editor's component may be
    // a fragment's text or comment node, which ResizeObserver refuses
    useResizeObserver(() => {
      const el = unrefElement(vuetifyTiptap)
      return el instanceof HTMLElement ? el : null
    }, (entries) => {
      const entry = entries        [0]
      editorHeight.value = entry.contentRect.height
    })

    const targets = computed(() => {
      return unrefElement(toValue(vuetifyTiptap))
    })

    const stopWatch = watch(
      targets,
      (el: HTMLElement) => {
        if (el) {
          editorHeight.value = el.offsetHeight
        }
      },
      { immediate: true, flush: 'post' }
    )

    useRender(() => {
      const hasMessages = messages.value.length > 0
      const hasDetails = hasMessages
      const isError = props.error || props.errorMessages?.length
      const color = isError ? 'error' : undefined
      const messagesComp = () => (<>
          <VMessages
            active={hasMessages}
            messages={messages.value}
            v-slots={{ message: slots.message }}
          />

          {slots.details?.(slotProps.value)}
        </>
      )
      const detailComp = hasDetails && (
          (props.errorMessages?.length ? <><VAlert
            density="compact"
            icon="$error"
            type="error"
            variant="tonal"
            class="rounded-0"
          >
            {messagesComp()}
          </VAlert></> : <>
            <div
              id={messagesId.value}
              class="v-input__details py-2 px-3"
              role="alert"
              aria-live="polite"
            >
              {messagesComp()}
            </div>
          </>)
        ),
        makeEditor = (inStudio: boolean) => (
          <VuetifyTiptap
            class={props.label ? 'rounded-t-0' : (detailComp ? 'rounded-b-0' : undefined)}
            model-value={inner()}
            onUpdate:modelValue={(v: any) => {
              lastRaw = v
              lastOut = output(v)
              emit('update:modelValue', lastOut)
            }}
            output={props.output}
            dense={props.dense}
            max-height={inStudio || props.fill || compare ? undefined : props.maxHeight}
            max-width={undefined}
            extensions={extensions}
            hide-toolbar={props.hideToolbar || annotateOnly || (!!compare && !compare.editable)}
            disabled={!!compare && !compare.editable}
            ref={(el: any) => { if (inStudio) studioTiptap.value = el; else compactTiptap.value = el }}
            style="width:100%"
            v-slots={inStudio ? undefined : {bottom: noBottom}}
          />),
        // its bar below (the words), not drawn: in the footer of the host of
        // its panels (an element: an empty slot would draw the default)
        noBottom = () => <span style="display:none" data-vx-no-bottom/>,
        // the words of the text: the footer of the host of its panels (its
        // counter's, when it has one)
        counter = () => {
          const ed: any = editor.value
          const cc = ed?.storage?.characterCount
          if (!cc) return null
          return <>
            <span class="text-overline" data-vx-words>{cc.words()} {t('editorWords')}</span>
            <span class="text-overline" data-vx-characters>{cc.characters()} {t('editorCharacters')}</span>
          </>
        },
        editorComp = studioOn.value ? null : makeEditor(false),
        // the editor in the host of its panels (go-rvq/rvq#37): the strips
        // around it, a panel each side — the structure, the annotations,
        // the windows of the tools
        annotated = studioOn.value ? (
          <div class="vx-studio-here pa-4 text-body-2 text-medium-emphasis d-flex align-center ga-2" data-vx-studio-here>
            <VIcon icon="mdi-view-dashboard-edit-outline"/>{t('studioHere')}
            <VBtn {...({size: 'small', variant: 'tonal', class: 'text-none', prependIcon: 'mdi-fullscreen-exit', text: t('close'),
                  onClick: () => switchStudio(false)} as any)}/>
            <VDialog modelValue fullscreen persistent noClickAnimation scrim={false} {...({'data-vx-studio-dialog': ''} as any)}>
              <EditorStudio panels={panelDefs.value} title={props.label || t('studio')}
                            renderEditor={() => (
                              <div class={['vx-annotated', { 'vx-annotated--only': annotateOnly }]} data-vx-annotated>{makeEditor(true)}</div>)}
                            onExit={() => switchStudio(false)}/>
            </VDialog>
          </div>
        ) : (
          <EditorPanels ref={panelsHost} panels={panelDefs.value} storageKey="vx-tiptap.panels" floatWide={props.panelsFloatWide}
                        height={props.maxHeight && !props.fill ? props.maxHeight + 60 : 0}
                        onFocusEditor={() => editor.value?.commands.focus()}
                        v-slots={{default: () => (
            <div class={['vx-annotated', { 'vx-annotated--only': annotateOnly }]} data-vx-annotated>{editorComp}</div>),
                          footer: counter}}/>),
        helpBtn = (title:string, icon:string, action:()=>void) => <VXBtn class="rounded me-1 ms-0" density="comfortable" size="small" icon={'mdi-'+icon} title={t(title)} variant="text" {...{onClick:action}} />

      const defaultComp = (ro: boolean) => {
        return <>
          <VCard color={isError ? 'error' : undefined} class={['border v-input']}
                 density={props.density} {...(ro ? props.viewerProps : {})}
                 {...((ro || annotateOnly) ? {'data-fn-balloons': ''} : {})}>
            {props.label && <>
              <VToolbar color={color} density={props.density} height="36">
                <VToolbarTitle style="margin-inline-start: 0" class="px-3">{props.label}</VToolbarTitle>
                {props.helpDoc && !ro && (
                  <VBtn icon="mdi-help-circle-outline" size="small" variant="text" density="comfortable" class="me-1"
                        {...({'data-tiptap-help': ''} as any)} onClick={openHelp}>
                    <VIcon icon="mdi-help-circle-outline"/>
                    <VTooltip activator="parent" location="top" text={mdkitWords(t).blocks.editorGuide}/>
                    <HelpDialog ref={helpDialog} href={props.helpHref} words={mdkitWords(t).help}/>
                  </VBtn>
                )}
                {props.helpHref && !props.helpDoc && !ro && (
                  <VBtn icon="mdi-help-circle-outline" size="small" variant="text" density="comfortable" class="me-1"
                        href={props.helpHref} {...({target: '_blank', rel: 'noopener', 'data-tiptap-help': ''} as any)}>
                    <VIcon icon="mdi-help-circle-outline"/>
                    <VTooltip activator="parent" location="top" text={mdkitWords(t).blocks.editorGuide}/>
                  </VBtn>
                )}
              </VToolbar>
              {detailComp && (
                <div class={['v-toolbar', { 'd-block': isError }]}>{detailComp}</div>
              )}
              <VDivider />
            </>}
            {ro ? <VCardText data-print-script={printScript}
                             class={['overflow-y-auto', props.readonlyClass, { 'bg-white': isError }]}
                             style={props.maxHeight && !props.fill ? { maxHeight: toSize(props.maxHeight) } : {}}>
                <Portal model-value={model.value} />
              </VCardText>
              : slots.help ? (
                <>
                  <div class="d-flex">
                    {helpExpanded.value ? undefined : (<>
                      {annotated}
                      <VDivider vertical />
                    </>)}
                    {editorHeight.value && helpVisible.value ? (
                        <div class="d-flex flex-column" style={`height: ${editorHeight.value}px;width:${helpExpanded.value?'100%':'40%'}`}>
                            <VToolbar class="py-1" density="compact" height="24px" v-slots={{
                              append: () => (<>
                                {helpExpanded.value ?
                                  helpBtn('collapse' , 'arrow-collapse', () => helpExpanded.value = false):
                                  helpBtn('expand', 'arrow-expand', () => helpExpanded.value = true)
                                }
                                {helpBtn('close', 'close', () => {
                                  helpVisible.value = false
                                  helpExpanded.value = false
                                })}
                              </>),
                              default: () => (<VToolbarTitle class="text-subtitle-1">{t('help')}</VToolbarTitle>)
                            }}>
                            </VToolbar>
                          <VDivider />
                            <VCardText class="overflow-y-auto">
                              {slots.help({editor:editor.value})}
                            </VCardText>
                        </div>)
                      : undefined}
                  </div>
                </>
              ) : annotated}
            {!props.label && <>
              <VDivider />
              {detailComp && (
                <div class="bg-grey-lighten-3">{detailComp}</div>
              )}
            </>}
          </VCard>
        </>
      }

      if (compare) {
        return <div class={[props.class, 'vx-tiptap-editor', 'vx-tiptap-editor--compare']} style={props.style}>{makeEditor(false)}</div>
      }

      return <div class={[props.class, 'vx-tiptap-editor', { 'vx-tiptap-editor--error': isError, 'vx-tiptap-editor--fill': props.fill }]}
                  style={props.style} data-vx-fill={props.fill ? '' : undefined}>
        {props.readonly ? (slots.viewer ? slots.viewer({
          maxHeight: props.maxHeight,
          value: model.value, ...props.viewerProps
        }) : defaultComp(true)) : defaultComp(false)}
      </div>
    })

    if (compare) {
      watch(editor, (ed: any, _, onCleanup) => {
        if (!ed) return
        const changed = ({transaction}: any) => { if (transaction.docChanged) compare.changed() }
        ed.on('transaction', changed)
        onCleanup(() => ed.off('transaction', changed))
        compare.ready(tiptapSide(() => editor.value, {titleOf: cardTitle, textOf: props.output === 'json' ? undefined : output, editorProps: {
          // (tabs have none inside)
          plugins: ((props.plugins || []) as string[]).filter((p) => p !== 'tabs'), mediaStores: props.mediaStores, uploadStore: props.uploadStore
        }}))
      }, {immediate: true, flush: 'post'})
      onBeforeUnmount(() => compare.ready(null))
    }

    // the editor of the other mode (the studio, back in its place): the
    // cursor where it was
    watch(editor, (ed) => {
      if (!ed || !caret) return
      const c = caret
      caret = null
      // once its content is in (given after it is made)
      setTimeout(() => {
        if (ed.isDestroyed) return
        const size = ed.state.doc.content.size
        ed.chain().focus().setTextSelection({from: Math.min(c.from, size), to: Math.min(c.to, size)}).scrollIntoView().run()
      }, 300)
    })

    // the names of the citations again (the application's): the editor's
    // the fields changed (FieldsVar): the editor's, each field drawn again
    watch(() => props.fields, (f) => {
      (editor.value as any)?.commands?.setFields?.(f || [])
    }, {deep: true})
    watch(() => props.citationTitles, (c) => {
      if (c && editor.value && (editor.value.commands as any).setCitationTitles) editor.value.commands.setCitationTitles(c as any)
    }, { deep: true })

    // the annotations again (the application's): the editor's
    watch(() => props.annotations, (c) => {
      if (c && editor.value) editor.value.commands.setAnnotations(c)
    }, { deep: true })

    expose({
      vuetifyTiptap
    })

    return {}
  }
})

export type VXTipTapEditor = InstanceType<typeof VXTipTapEditor>

export default VXTipTapEditor
