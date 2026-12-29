// The windows of the buttons and of the tabs of a text — ButtonsForm,
// TabsForm, the content (open(value, done)); …Dialog, in a dialog; …Panel,
// in a panel (shell.js) —: done given the value made ({align, items}), or null
// to take it out (one there) — (widgets-model.js):
//   - mdkit-buttons-dialog: a list of buttons, each its link (an address, a
//     page of the site or a record of the admin: the link picker's; the
//     title it has, the one the page shows when it is given none), title,
//     description (its tooltip), color of the theme, icons left and right;
//     the line's alignment, whether they are one group of buttons; a
//     preview, not clicked — its addresses opened in a new tab by its icon;
//   - mdkit-tabs-dialog: tabs, each its title, color, icons and content —
//     written in the editor given (the text's own: `editor`, `editorProps`,
//     its v-model the content) —; the bar's alignment.
import { wordsOf } from './config.js'
import { COLORS, buttonsHTML } from './widgets-model.js'
import { cardTarget } from './link-cards.js'
import { drawButtons, widgetStyle } from './widgets.js'
import { vendorOf } from './blocks.js'
import LinkPicker from './link-picker.js'
import { iconInput } from './link-icon.js'
import { dialogOf, formMixin, panelOf } from './shell.js'

const WORDS = {
  buttons: 'Buttons', tabs: 'Tabs', align: 'Alignment', start: 'Left', center: 'Center', end: 'Right', stretch: 'Fill the line',
  add: 'Add', addTab: 'Add a tab', link: 'Link', choose: 'Choose…', title: 'Title', titleHint: 'Empty: the title of the page',
  description: 'Description (tooltip)', color: 'Color', iconLeft: 'Icon on the left', iconRight: 'Icon on the right',
  iconHint: 'A Material Design icon: mdi-…', icons: 'The icons', up: 'Up', down: 'Down', left: 'To the left', right: 'To the right',
  remove: 'Remove', removeAll: 'Remove', cancel: 'Cancel', insert: 'Insert', update: 'Update', preview: 'Preview',
  newTab: 'In a new tab', tab: 'Tab', content: 'Content', noLink: 'No link chosen', open: 'Open in a new tab', group: 'Button group',
  default: 'Default', primary: 'Primary', secondary: 'Secondary', success: 'Success', info: 'Information', warning: 'Warning', error: 'Error',
}

const ALIGN_ICONS = { start: 'mdi-format-align-left', center: 'mdi-format-align-center', end: 'mdi-format-align-right', stretch: 'mdi-format-align-justify' }

const wordsMixin = {
  props: { words: { type: Object, default: () => wordsOf('widgets') } },
  computed: {
    w() { return { ...WORDS, ...this.words } },
    colors() { return COLORS.map((c) => ({ value: c, title: this.w[c || 'default'] || c || 'Default' })) },
    aligns() { return Object.keys(ALIGN_ICONS).map((a) => ({ value: a, icon: ALIGN_ICONS[a], title: this.w[a] })) },
  },
}

// lookFields are the fields of an item's look: its color, its icons.
const lookFields = `
<div class="d-flex flex-wrap ga-3 mt-3">
  <v-select v-model="it.color" :items="colors" item-title="title" item-value="value" :label="w.color" density="compact"
    variant="outlined" hide-details style="flex:1 1 10rem" data-widget-color>
    <template #selection="{ item }"><span class="mdkit-swatch" :data-color="item.value || undefined"></span>{{ item.title }}</template>
    <template #item="{ props, item }"><v-list-item v-bind="props"><template #prepend><span class="mdkit-swatch" :data-color="item.value || undefined"></span></template></v-list-item></template>
  </v-select>
  <component :is="iconInput" v-model.trim="it.iconLeft" :label="w.iconLeft" :prepend-inner-icon="validIcon(it.iconLeft) || 'mdi-shape-outline'"
    :placeholder="iconInput === 'v-text-field' ? 'mdi-…' : undefined" density="compact" variant="outlined" hide-details clearable
    style="flex:1 1 10rem" data-widget-icon-left></component>
  <component :is="iconInput" v-model.trim="it.iconRight" :label="w.iconRight" :append-inner-icon="validIcon(it.iconRight) || 'mdi-shape-outline'"
    :placeholder="iconInput === 'v-text-field' ? 'mdi-…' : undefined" density="compact" variant="outlined" hide-details clearable
    style="flex:1 1 10rem" data-widget-icon-right></component>
</div>`

const alignField = `
<div class="d-flex align-center ga-3 flex-wrap">
  <span class="text-body-2">{{ w.align }}</span>
  <v-btn-toggle v-model="align" mandatory density="compact" variant="outlined" divided data-widget-align>
    <v-btn v-for="a in aligns" :key="a.value" :value="a.value" size="small" :title="a.title" :data-align="a.value"><v-icon :icon="a.icon"></v-icon></v-btn>
  </v-btn-toggle>
  __OPTIONS__
  <v-spacer></v-spacer>
  <a href="https://pictogrammers.com/library/mdi/" target="_blank" rel="noopener" class="text-caption">{{ w.icons }} <v-icon icon="mdi-open-in-new" size="x-small"></v-icon></a>
</div>`

// groupField is whether the buttons are one group (joined), not apart.
const groupField = `
  <v-switch v-model="group" :label="w.group" color="primary" density="compact" hide-details class="flex-grow-0" data-widget-group></v-switch>`

const methods = {
  validIcon: (i) => (/^mdi-[a-z0-9-]+$/.test(i || '') ? i : ''),
  move(list, i, d) {
    const j = i + d
    if (j < 0 || j >= list.length) return
    const [x] = list.splice(i, 1)
    list.splice(j, 0, x)
  },
  // clean is an item's look, only what is valid
  clean(it) {
    return { ...it, color: COLORS.includes(it.color) ? it.color : '', iconLeft: this.validIcon(it.iconLeft), iconRight: this.validIcon(it.iconRight) }
  },
}

// swatchStyle is the look of the color swatches of the selects.
function swatchStyle() {
  widgetStyle()
  if (typeof document === 'undefined' || document.getElementById('mdkit-swatch-style')) return
  const st = document.createElement('style')
  st.id = 'mdkit-swatch-style'
  st.textContent = '.mdkit-swatch{display:inline-block;width:.9rem;height:.9rem;border-radius:50%;margin-right:.5rem;vertical-align:middle;' +
    'background:rgb(var(--mdkit-c,200,200,200));border:1px solid rgba(127,127,127,.5)}'
  document.head.append(st)
}

const newButton = () => ({ href: '', target: '', title: '', description: '', color: '', iconLeft: '', iconRight: '', newTab: false, hint: '' })

export const ButtonsForm = {
  name: 'MdkitButtonsForm',
  mixins: [wordsMixin, formMixin],
  components: { MdkitLinkPicker: LinkPicker },
  props: { linkWords: { type: Object, default: () => wordsOf('link') } },
  data: () => ({ align: 'start', group: false, items: [], there: false }),
  computed: {
    value() { return { align: this.align, group: this.group, items: this.items.map((it) => this.clean(it)) } },
    previewHTML() { return buttonsHTML(this.value) },
    iconInput() { return iconInput(this) },
    // the window's: Remove (one there), Cancel, Insert or Update
    panel() {
      const w = this.w
      return { title: w.buttons, icon: 'mdi-gesture-tap-button', width: 860, closeTitle: w.cancel,
        actions: [
          ...(this.there ? [{ id: 'remove', at: 'start', title: w.removeAll, icon: 'mdi-delete-outline', color: 'error', attrs: { 'data-widget-delete': '' }, onClick: () => this.apply(null) }] : []),
          { id: 'cancel', title: w.cancel, onClick: () => this.cancel() },
          { id: 'apply', primary: true, title: this.there ? w.update : w.insert, disabled: !this.value.items.some((it) => it.href),
            attrs: { 'data-widget-apply': '' }, onClick: () => this.apply(this.value) },
        ] }
    },
  },
  watch: {
    previewHTML() { this.$nextTick(() => this.drawPreview()) },
  },
  template: `
<div data-buttons-form>
  ${alignField.replace('__OPTIONS__', groupField)}
  <v-card v-for="(it, i) in items" :key="i" variant="outlined" class="mt-4 pa-3" data-widget-item>
    <div class="d-flex align-center ga-2">
      <v-icon icon="mdi-link-variant" size="small"></v-icon>
      <span class="text-body-2 text-truncate" style="flex:1 1 auto;min-width:0" data-widget-href>{{ it.href || w.noLink }}</span>
      <v-btn icon="mdi-open-in-new" size="small" variant="text" :disabled="!it.href" :title="w.open"
        @click="openLink(it.href)" data-widget-open></v-btn>
      <v-btn size="small" variant="tonal" color="primary" prepend-icon="mdi-magnify" @click="pick(i)" data-widget-pick>{{ w.choose }}</v-btn>
      <v-btn icon="mdi-arrow-up" size="small" variant="text" :disabled="i === 0" :title="w.up" @click="move(items, i, -1)"></v-btn>
      <v-btn icon="mdi-arrow-down" size="small" variant="text" :disabled="i === items.length - 1" :title="w.down" @click="move(items, i, 1)"></v-btn>
      <v-btn icon="mdi-delete-outline" size="small" variant="text" color="error" :title="w.remove" @click="items.splice(i, 1)" data-widget-remove></v-btn>
    </div>
    <div class="d-flex flex-wrap ga-3 mt-3">
      <v-text-field v-model="it.title" :label="w.title" :placeholder="it.hint || w.titleHint" persistent-placeholder density="compact"
        variant="outlined" hide-details style="flex:1 1 14rem" data-widget-title></v-text-field>
      <v-text-field v-model="it.description" :label="w.description" density="compact" variant="outlined" hide-details
        style="flex:2 1 18rem" data-widget-description></v-text-field>
    </div>
    ${lookFields}
    <v-switch v-model="it.newTab" :label="w.newTab" color="primary" density="compact" hide-details class="mt-1" data-widget-newtab></v-switch>
  </v-card>
  <v-btn class="mt-4" variant="tonal" prepend-icon="mdi-plus" @click="add" data-widget-add>{{ w.add }}</v-btn>
  <div class="text-caption text-medium-emphasis mt-4">{{ w.preview }}</div>
  <!-- a preview: its buttons not clicked (the dialog stays); each
       address opened from its item -->
  <div ref="preview" class="pa-3 border rounded" @click.capture.prevent.stop data-widget-preview></div>
  <mdkit-link-picker ref="links" :words="linkWords"></mdkit-link-picker>
</div>`,
  methods: {
    ...methods,
    // open shows the buttons of value (none: an empty list, "Add" chooses
    // the first), done given the value made or null
    open(value, done) {
      swatchStyle()
      this.align = (value && value.align) || 'start'
      this.group = !!(value && value.group)
      this.items = value && value.items && value.items.length ? value.items.map((it) => ({ ...newButton(), ...it })) : []
      this.there = !!(value && value.items && value.items.length)
      this.done = done
      this.formOpen = true
      this.$nextTick(() => this.drawPreview())
    },
    // add chooses a link (the link picker) and, chosen, adds its button; the
    // picker closed without one, nothing
    add() {
      this.choose(newButton(), (it) => this.items.push(it))
    },
    // pick chooses again the link of item i
    pick(i) {
      this.choose(this.items[i])
    },
    // choose opens the link picker on the button it, and writes the link
    // chosen in it — its address, its target (a card's: its title shown when
    // it has none), its new tab —, then chosen(it); none chosen, nothing
    choose(it, chosen) {
      this.$refs.links.open({ href: it.href, target: it.newTab ? '_blank' : '' }, (link) => {
        if (!link) return
        it.href = link.href
        it.target = cardTarget(link.href, typeof location !== 'undefined' ? location.origin : '') || ''
        it.newTab = link.target === '_blank'
        it.hint = link.title || ''
        // the icon of what was chosen (a file's: of its extension) on the
        // left, in place of none or of the one a choice before put — not of
        // one written
        if (link.pickedIcon && (!it.iconLeft || it.iconLeft === it.pickedIcon)) it.iconLeft = link.pickedIcon
        it.pickedIcon = link.pickedIcon || ''
        if (chosen) chosen(it)
      })
    },
    // openLink opens the address of a button in a new tab
    openLink(href) {
      if (href && typeof window !== 'undefined') window.open(href, '_blank', 'noopener')
    },
    drawPreview() {
      const el = this.$refs.preview
      if (!el) return
      el.innerHTML = this.previewHTML
      drawButtons(el, vendorOf(), undefined, true)
    },
    // apply gives done the buttons made (those with a link), or null
    apply(value) {
      this.finish(value && { align: value.align, group: value.group, items: value.items.filter((it) => it.href).map(({ hint, ...it }) => it) })
    },
  },
}

const newTab = (n) => ({ title: n ? 'Tab ' + n : '', color: '', iconLeft: '', iconRight: '', body: '' })

export const TabsForm = {
  name: 'MdkitTabsForm',
  mixins: [wordsMixin, formMixin],
  props: {
    // editor is the editor of a tab's content (the text's own), its
    // v-model the content; editorProps, its props
    editor: { type: [Object, String], default: null },
    editorProps: { type: Object, default: () => ({}) },
  },
  data: () => ({ align: 'start', items: [], active: 0, there: false, seq: 0 }),
  computed: {
    it() { return this.items[this.active] || null },
    iconInput() { return iconInput(this) },
    // the window's: Remove (one there), Cancel, Insert or Update
    panel() {
      const w = this.w
      return { title: w.tabs, icon: 'mdi-tab', width: 1100, closeTitle: w.cancel,
        actions: [
          ...(this.there ? [{ id: 'remove', at: 'start', title: w.removeAll, icon: 'mdi-delete-outline', color: 'error', attrs: { 'data-widget-delete': '' }, onClick: () => this.finish(null) }] : []),
          { id: 'cancel', title: w.cancel, onClick: () => this.cancel() },
          { id: 'apply', primary: true, title: this.there ? w.update : w.insert, disabled: !this.items.length,
            attrs: { 'data-widget-apply': '' }, onClick: () => this.finish(this.value()) },
        ] }
    },
  },
  template: `
<div data-tabs-form>
  ${alignField.replace('__OPTIONS__', '')}
  <div class="d-flex align-center mt-3">
    <v-tabs v-model="active" show-arrows density="compact" style="flex:1 1 auto;min-width:0" data-tabs-bar>
      <v-tab v-for="(t, i) in items" :key="i" :value="i" class="text-none" :data-tab="i">
        <v-icon v-if="validIcon(t.iconLeft)" :icon="t.iconLeft" class="me-1" size="small"></v-icon>
        <span class="mdkit-swatch" v-if="t.color" :data-color="t.color"></span>{{ t.title || (w.tab + ' ' + (i + 1)) }}
        <v-icon v-if="validIcon(t.iconRight)" :icon="t.iconRight" class="ms-1" size="small"></v-icon>
      </v-tab>
    </v-tabs>
    <v-btn variant="tonal" size="small" prepend-icon="mdi-plus" @click="add" data-tabs-add>{{ w.addTab }}</v-btn>
  </div>
  <div v-if="it" :key="seq + ':' + active" class="mt-3" data-tabs-item>
    <div class="d-flex align-center ga-2">
      <v-text-field v-model="it.title" :label="w.title" density="compact" variant="outlined" hide-details style="flex:1 1 auto" data-tabs-title></v-text-field>
      <v-btn icon="mdi-arrow-left" size="small" variant="text" :disabled="active === 0" :title="w.left" @click="shift(-1)"></v-btn>
      <v-btn icon="mdi-arrow-right" size="small" variant="text" :disabled="active === items.length - 1" :title="w.right" @click="shift(1)"></v-btn>
      <v-btn icon="mdi-delete-outline" size="small" variant="text" color="error" :disabled="items.length < 2" :title="w.remove" @click="removeTab" data-tabs-remove></v-btn>
    </div>
    ${lookFields}
    <div class="text-caption text-medium-emphasis mt-4 mb-1">{{ w.content }}</div>
    <component v-if="editor" :is="editor" v-bind="editorProps" v-model="it.body" data-tabs-editor></component>
    <v-textarea v-else v-model="it.body" auto-grow rows="6" variant="outlined" hide-details></v-textarea>
  </div>
</div>`,
  methods: {
    ...methods,
    // open shows the tabs of value (none: two to make), done given the value
    // made or null
    open(value, done) {
      swatchStyle()
      this.align = (value && value.align) || 'start'
      const items = value && value.items && value.items.length ? value.items : null
      this.items = items ? items.map((it) => ({ ...newTab(0), ...it })) : [newTab(1), newTab(2)]
      if (!items) this.items.forEach((t, i) => { t.title = (this.w.tab || 'Tab') + ' ' + (i + 1) })
      this.there = !!items
      this.active = 0
      this.seq++
      this.done = done
      this.formOpen = true
    },
    value() { return { align: this.align, items: this.items.map((it) => this.clean(it)) } },
    add() {
      const t = newTab(0)
      t.title = (this.w.tab || 'Tab') + ' ' + (this.items.length + 1)
      this.items.push(t)
      this.active = this.items.length - 1
    },
    shift(d) {
      this.move(this.items, this.active, d)
      this.active += d
      this.seq++
    },
    removeTab() {
      if (this.items.length < 2) return
      this.items.splice(this.active, 1)
      this.active = Math.max(0, this.active - 1)
      this.seq++
    },
  },
}

export const ButtonsPanel = panelOf(ButtonsForm, { name: 'MdkitButtonsPanel', attrs: { 'data-buttons-panel': '' } })
export const ButtonsDialog = dialogOf(ButtonsForm, { name: 'MdkitButtonsDialog', attrs: { 'data-buttons-dialog': '' } })
export const TabsPanel = panelOf(TabsForm, { name: 'MdkitTabsPanel', attrs: { 'data-tabs-panel': '' } })
export const TabsDialog = dialogOf(TabsForm, { name: 'MdkitTabsDialog', attrs: { 'data-tabs-dialog': '' } })
