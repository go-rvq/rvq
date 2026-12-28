// The shells of a form of mdkit (go-rvq/rvq#37): a form is the content of
// a window — its fields, its preview — and says, in its `panel`, its title,
// its icon and its actions (Apply, Remove, Cancel…); a shell draws it:
//   - dialogOf(Form): in a dialog of its own (v-dialog), its actions at its
//     foot — the dialogs of mdkit, as they were;
//   - panelOf(Form): in a panel, not modal — its actions in its header (or
//     in the host's, chrome false: the host is given the form's `panel`, by
//     the event panel) —, Esc cancels, Ctrl+Enter the main action.
// Both open as the form does — open(…, done) — and close when it is done.
//
// A form (formMixin): open(…, done) fills it and keeps done (this.done);
// finish(value) calls done and closes, cancel() closes; `panel` is
// { title, subtitle, icon, width, fullscreen (the dialog's; a panel's own header: over the page), expand(on) (the form told its host expanded it:
// the host's ⤢ in place of the action expand), flush (no padding around the form), close (a ✕ in the dialog's header too), closeTitle,
// lead (an action before the icon: Back), actions: [{ id, title, icon, onClick, primary,
// disabled, color, variant, iconOnly, href, attrs, at: 'start'|'end'|'header' }] }.

export const formMixin = {
  emits: ['close', 'panel'],
  data: () => ({ done: null, formOpen: false }),
  watch: {
    panel: { handler(v) { this.$emit('panel', v) }, immediate: true },
  },
  methods: {
    // finish closes the form and gives done its value (a done called once)
    finish(value) {
      const done = this.done
      this.done = null
      this.formOpen = false
      this.$emit('close')
      if (done) done(value)
    },
    // cancel closes the form, done not called
    cancel() {
      this.done = null
      this.formOpen = false
      this.$emit('close')
    },
  },
}

// actionsAt are the actions of p at: 'start' and 'end' (the foot's), 'header',
// 'lead' (before the title)
export function actionsAt(p, at) {
  return ((p && p.actions) || []).filter((a) => (a.at || 'end') === at)
}

// primaryOf is the main action of p (Ctrl+Enter's), if any and enabled
export function primaryOf(p) {
  return ((p && p.actions) || []).find((a) => a.primary && !a.disabled) || null
}

// formOf waits for the form of the shell vm (its ref form: drawn when it is
// shown) — a few ticks at most
async function formOf(vm) {
  for (let i = 0; i < 5 && !vm.$refs.form; i++) await vm.$nextTick()
  return vm.$refs.form
}

// an action's button: its title beside its icon, or its icon alone (iconOnly:
// its title the tooltip)
const btn = (at, variant) => `
<template v-for="a in actionsAt(panel, '${at}')" :key="a.id">
  <v-btn v-if="a.iconOnly" :icon="a.icon" :title="a.title" :color="a.color" :disabled="a.disabled" :href="a.href"
    :target="a.href ? '_blank' : undefined" :rel="a.href ? 'noopener' : undefined" size="small" variant="text"
    @click="a.onClick && a.onClick()" :data-panel-action="a.id" v-bind="a.attrs || {}"></v-btn>
  <v-btn v-else :variant="a.variant || (a.primary ? 'flat' : '${variant}')" :color="a.color || (a.primary ? 'primary' : undefined)"
    :prepend-icon="a.icon" :disabled="a.disabled" :loading="a.loading" :href="a.href" :target="a.href ? '_blank' : undefined"
    :rel="a.href ? 'noopener' : undefined" size="small" class="text-none" @click="a.onClick && a.onClick()"
    :data-panel-action="a.id" v-bind="a.attrs || {}">{{ a.title }}</v-btn>
</template>`

// dialogOf is the dialog of Form: open(…args) shows it and opens the form
// with them; attrs, the dialog's (data-…); its other attributes, the form's.
export function dialogOf(Form, { name, attrs = {}, width = 640 } = {}) {
  return {
    name: name || (Form.name || 'MdkitForm').replace(/Form$/, '') + 'Dialog',
    components: { MdkitShellForm: Form },
    inheritAttrs: false,
    data: () => ({ show: false, panel: null, dialogAttrs: attrs }),
    template: `
<v-dialog v-model="show" :max-width="(panel && panel.width) || ${width}" :fullscreen="!!(panel && panel.fullscreen)" scrollable v-bind="dialogAttrs">
  <v-card>
    <v-card-title v-if="panel" class="d-flex align-center ga-2">${btn('lead', 'text')}
      <v-icon v-if="panel.icon" :icon="panel.icon" :color="panel.iconColor"></v-icon><span class="text-truncate" data-panel-title v-bind="panel.titleAttrs || {}">{{ panel.title }}</span>
      <span v-if="panel.subtitle" class="text-caption text-medium-emphasis" data-panel-subtitle>{{ panel.subtitle }}</span>
      <v-spacer></v-spacer>${btn('header', 'text')}
      <v-btn v-if="panel.close" icon="mdi-close" size="small" variant="text" :title="panel.closeTitle || 'Close'" @click="show = false"></v-btn>
    </v-card-title>
    <v-card-text :class="{ 'pa-0': panel && panel.flush }">
      <mdkit-shell-form ref="form" v-bind="$attrs" @panel="panel = $event" @close="show = false"></mdkit-shell-form>
    </v-card-text>
    <v-card-actions v-if="actionsAt(panel, 'start').length || actionsAt(panel, 'end').length">${btn('start', 'text')}
      <v-spacer></v-spacer>${btn('end', 'text')}
    </v-card-actions>
  </v-card>
</v-dialog>`,
    watch: {
      // closed by its scrim or Esc: the form cancelled
      show(v) {
        const f = this.$refs.form
        if (!v && f && f.formOpen) f.cancel()
      },
    },
    methods: {
      actionsAt,
      // form is the form drawn (its state: a table built, …)
      form() { return this.$refs.form },
      async open(...args) {
        this.show = true
        const f = await formOf(this)
        if (f) f.open(...args)
      },
    },
  }
}

// panelOf is the panel of Form, not modal: open(…args) opens the form;
// chrome: its header drawn (its icon, title, actions, close) — false, the
// host's (the event panel gives it the form's). Events: open, close.
export function panelOf(Form, { name, attrs = {} } = {}) {
  return {
    name: name || (Form.name || 'MdkitForm').replace(/Form$/, '') + 'Panel',
    components: { MdkitShellForm: Form },
    inheritAttrs: false,
    props: { chrome: { type: Boolean, default: true } },
    emits: ['open', 'close', 'panel'],
    // overPage: the panel expanded, over the page
    data: () => ({ show: false, panel: null, panelAttrs: attrs,
      overPage: 'position: fixed; inset: 0; z-index: 2000; background: rgb(var(--v-theme-surface, 255, 255, 255))' }),
    template: `
<div v-show="show" class="mdkit-panel d-flex flex-column" :style="chrome && panel && panel.fullscreen ? overPage : 'min-height: 0; height: 100%'" v-bind="panelAttrs"
  @keydown.esc.stop.prevent="cancel" @keydown.ctrl.enter.stop.prevent="primary">
  <div v-if="chrome && panel" class="mdkit-panel__header d-flex align-center ga-1 px-2 py-1 border-b">${btn('lead', 'text')}
    <v-icon v-if="panel.icon" :icon="panel.icon" size="small"></v-icon>
    <span class="text-subtitle-2 text-truncate" data-panel-title v-bind="panel.titleAttrs || {}">{{ panel.title }}</span>
    <span v-if="panel.subtitle" class="text-caption text-medium-emphasis text-no-wrap" data-panel-subtitle>{{ panel.subtitle }}</span>
    <v-spacer></v-spacer>${btn('header', 'text')}${btn('start', 'text')}${btn('end', 'text')}
    <v-btn icon="mdi-close" size="x-small" variant="text" :title="(panel && panel.closeTitle) || 'Close'" @click="cancel" data-panel-close></v-btn>
  </div>
  <div class="mdkit-panel__body" :class="{ 'pa-3': !(panel && panel.flush) }" style="flex: 1 1 auto; overflow: auto; min-height: 0">
    <mdkit-shell-form ref="form" v-bind="$attrs" @panel="onPanel" @close="closed"></mdkit-shell-form>
  </div>
</div>`,
    methods: {
      actionsAt,
      // form is the form drawn (its state: a table built, …)
      form() { return this.$refs.form },
      async open(...args) {
        this.show = true
        this.$emit('open')
        const f = await formOf(this)
        if (f) f.open(...args)
      },
      // cancel: the form's (Esc, the ✕), done not called
      cancel() {
        const f = this.$refs.form
        if (f && f.formOpen) f.cancel()
        else this.closed()
      },
      // primary: the main action (Ctrl+Enter)
      primary() {
        const a = primaryOf(this.panel)
        if (a && a.onClick) a.onClick()
      },
      onPanel(p) {
        this.panel = p
        this.$emit('panel', p)
      },
      closed() {
        this.show = false
        this.$emit('close')
      },
    },
  }
}
