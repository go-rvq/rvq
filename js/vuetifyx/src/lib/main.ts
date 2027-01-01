import {openRecordSelection} from '@/lib/record-selection'
import {App} from 'vue'

import Datepicker from '@/lib/Datepicker.vue'
import Datetimepicker from '@/lib/Datetimepicker.vue'
import Monthpicker from '@/lib/Monthpicker.vue'
import MonthStepper from '@/lib/MonthStepper.vue'
import LinkageSelect from '@/lib/LinkageSelect.vue'
import Autocomplete from '@/lib/Autocomplete.vue'
import TextDatepicker from '@/lib/TextDatepicker.vue'
import Filter from '@/lib/Filter/index.vue'
import RestoreScrollListener from '@/lib/RestoreScrollListener.vue'
import ScrollIframe from '@/lib/ScrollIframe.vue'
import draggable from 'vuedraggable'
import SendVariables from '@/lib/SendVariables.vue'
import MessageListener from '@/lib/MessageListener.vue'
import DragListener from '@/lib/DragListener.vue'
import AdvancedSelect from '@/lib/AdvancedSelect.vue'
import TreeDataTable from '@/lib/TreeDataTable.vue'
import PermissionInput from '@/lib/PermissionInput.vue'
import TreeRows from '@/lib/TreeRows.vue'
import TreeDraggable from '@/lib/TreeDraggable.vue'
import DynamicSheet from '@/lib/DynamicSheet.vue'
import Swipe from '@/lib/Swipe.vue'
import ActionBar from '@/lib/ActionBar.vue'
import ActionBarItem from '@/lib/ActionBarItem.vue'
import SortableList from '@/lib/SortableList.vue'
import EditorJS from '@/lib/EditorJS/EditorJS.vue'

import WebCamUI from '@/lib/ImageTools/webcam/WebCamUI.vue'
import FileUpload from '@/lib/upload/FileUpload.vue'
import {install as installLightbox} from '@/lib/Lightbox/lightbox'
import LayoutWatch from '@/lib/LayoutWatch.vue'
import NavigationDrawer from '@/lib/NavigationDrawer.vue'
import Dialog from '@/lib/Dialog.vue'
import Card from '@/lib/Card.vue'
import VXTipTapEditor from '@/lib/TipTap/VXTipTapEditor'
import VXMarkdownEditor from '@/lib/MarkdownEditor/VXMarkdownEditor.vue'
import VXContentEditor from '@/lib/ContentEditor/VXContentEditor.vue'
import {registerTiptapPlugin} from '@/lib/TipTap/plugins'
import {install as installMdKit, watchLinkCards, watchBlocks, watchDataRefs, footnoteBalloons} from '@rvq/mdkit'
import {VuetifyViewer} from 'vuetify-pro-tiptap'
import {VXBtn} from '@/lib/VXBtn'
import VXIconInput from '@/lib/VXIconInput'
import VXArraySorter from '@/lib/VXArraySorter'
import { Portal } from '@rvq/portal'
import Messages from '@/lib/Messages'
import CodeView from '@/lib/CodeView.vue'
import VXDiffBrowser from './VXDiffBrowser'
import EditorCompare from './compare/EditorCompare.vue'
import FieldEdit from './compare/FieldEdit.vue'
import 'dockview-vue/dist/styles/dockview.css'
import CodeMirror from '@/lib/CodeMirror'
import DiffHunks from '@/lib/DiffHunks.vue'
import SeoVars from '@/lib/SeoVars.vue'
import SeoVarZipcodes from '@/lib/SeoVarZipcodes.vue'
import AddressField from '@/lib/AddressField.vue'
import MapsKeyTest from '@/lib/MapsKeyTest.vue'
import GadIde from '@/lib/GadIde'
import VXChart from '@/lib/VXChart'
import GadCode from '@/lib/GadCode'
import ThemeToggle from '@/lib/ThemeToggle'
import ThemeSelect from '@/lib/ThemeSelect'
import TagChips from '@/lib/TagChips'

const vuetifyx = {
  install: (app: App) => {
    app.component('vx-datepicker', Datepicker)
    app.component('vx-file-upload', FileUpload)
    app.component('vx-datetimepicker', Datetimepicker)
    app.component('vx-monthpicker', Monthpicker)
    app.component('vx-month-stepper', MonthStepper)
    app.component('vx-advanced-select', AdvancedSelect)
    app.component('vx-linkageselect', LinkageSelect)
    app.component('vx-filter', Filter)
    app.component('vx-autocomplete', Autocomplete)
    app.component('vx-textdatepicker', TextDatepicker)
    app.component('vx-draggable', draggable)
    app.component('vx-restore-scroll-listener', RestoreScrollListener)
    app.component('vx-scroll-iframe', ScrollIframe)
    app.component('vx-send-variables', SendVariables)
    app.component('vx-messagelistener', MessageListener)
    app.component('vx-drag-listener', DragListener)
    app.component('vx-tree-rows', TreeRows)
    app.component('vx-tree-data-table', TreeDataTable)
    // a field of one permission (a line of x/perm), as the tree of its parts
    app.component('vx-permission-input', PermissionInput)
    // a tree of nodes dragged and dropped, among their siblings or into
    // another node (a child): the folders of a file system
    app.component('vx-tree-draggable', TreeDraggable)
    app.component('vx-dynamic-sheet', DynamicSheet)
    // a content swiped to a side: the action of that side (archive, delete)
    app.component('vx-swipe', Swipe)
    // a row of actions: what does not fit, from the end, in a menu at its end
    app.component('vx-action-bar', ActionBar)
    app.component('vx-action-bar-item', ActionBarItem)
    app.component('vx-sortable-list', SortableList)
    app.component('vx-editorjs', EditorJS)
    // the webcam: a camera chosen, a photo taken (photo-taken: its Picture, data the blob)
    app.component('vx-webcam', WebCamUI)
    // the lightbox: a click on [data-lightbox-src] (a group: data-lightbox)
    installLightbox(app)
    // says the layout of the browser's width (a phone's) when not the one drawn
    app.component('vx-layout-watch', LayoutWatch)
    app.component('vx-navigation-drawer', NavigationDrawer)
    app.component('vx-dialog', Dialog)
    app.component('vx-card', Card)
    app.component('vx-tiptap-editor', VXTipTapEditor)
    // a text in Markdown (rvq mdkit's editor, its words vx's): the
    // MarkdownBuilder's
    app.component('vx-markdown-editor', VXMarkdownEditor)
    app.component('vx-content-editor', VXContentEditor)
    app.component('vx-tiptap-viewer', VuetifyViewer)
    app.component('vx-btn', VXBtn)
    // an icon chosen: a dialog that searches the font's icons by name
    app.component('vx-icon-input', VXIconInput)
    app.component('vx-array-sorter', VXArraySorter)
    app.component('rvq-portal', Portal)
    app.component('vx-messages', Messages)
    app.component('vx-code', CodeView)
    // its words the page's vue-i18n's (vx)
    app.component('vx-diff-browser', VXDiffBrowser)
    // two versions of a text side by side, each in its own editor
    app.component('vx-editor-compare', EditorCompare)
    app.component('vx-field-edit', FieldEdit)
    app.component('vx-address-field', AddressField)
    app.component('vx-maps-key-test', MapsKeyTest)
    app.component('vx-codemirror', CodeMirror)
    app.component('vx-diff-hunks', DiffHunks)
    app.component('vx-seo-vars', SeoVars)
    app.component('vx-seo-var-zipcodes', SeoVarZipcodes)
    app.component('vx-gad-ide', GadIde)
    // a chart drawn by ECharts (loaded once, from its src): the dashboard's
    app.component('vx-chart', VXChart)
    app.component('vx-gad-code', GadCode)
    app.component('vx-theme-toggle', ThemeToggle)
    app.component('vx-theme-select', ThemeSelect)
    app.component('vx-tag-chips', TagChips)
    // the editors of a text of rvq mdkit (mdkit-markdown-editor, …: the
    // MarkdownBuilder's)
    installMdKit(app)
    // the notes of the references of footnotes in balloons: of a text drawn,
    // and of an editor drawn to be read (annotated only, read only)
    if (typeof window !== 'undefined') footnoteBalloons()
    // the link cards of the texts of the page, where its meta says
    // (mdkit-link-cards: the admin's presets_LinkCards)
    if (typeof document !== 'undefined') {
      const start = () => {
        watchLinkCards()
        // its Sheets and charts (mdkit-data: the admin's presets_DataItems,
        // presets_DataDraw): cards in an editor and its preview, drawn out of one
        watchDataRefs()
        // its formulas and diagrams (mdkit-vendor: KaTeX, Mermaid)
        watchBlocks()
      }
      if (document.readyState === 'loading') document.addEventListener('DOMContentLoaded', start)
      else start()
    }
  }
}
declare const window: any
window.__goplaidVueComponentRegisters = window.__goplaidVueComponentRegisters || []
window.__goplaidVueComponentRegisters.push((app: App, vueOptions: any): any => {
  app.use(vuetifyx)
})
// an application registers the plugins of its vx-tiptap-editor so (its name,
// its extensions, its output)
window.vxRegisterTiptapPlugin = registerTiptapPlugin
// the choice of records by the listing of their model (rvq helper
// RecordSelection): the selects of the admin open it so
window.vxOpenRecordSelection = openRecordSelection
