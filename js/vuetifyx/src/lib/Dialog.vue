<script lang="ts">
import {computed, defineComponent, useModel} from 'vue'
import {useDisplay} from 'vuetify'
import TempVar from 'vue-temp-var'
import {type Density} from 'vuetify/lib/composables/density'

import NavigationDrawer from '@/lib/NavigationDrawer.vue'
import { lockScroll, unlockScroll } from '@/lib/scroll-lock'

let _: Density

export default defineComponent({
  name: 'Dialog',
  components: { TempVar, NavigationDrawer },
  props: {
    setup: {
      type: Function,
      default: () => {
        return () => {}
      }
    },
    direction: {
      type: String,
      default: 'left'
    },
    density: {},
    closeIcon: {
      type: String,
      default: 'mdi-close'
    },
    containerProps: {
      type: Object,
      default: () => ({})
    },
    toolbarProps: {
      type: Object,
      default: () => ({})
    },
    expandable: {
      type: Boolean,
      default: false
    },
    closable: {
      type: Boolean,
      default: false
    },
    title: {
      type: String,
      default: ''
    },
    mainMenuTitle: {
      type: String,
      default: ''
    },
    secondaryMenuTitle: {
      type: String,
      default: ''
    },
    mainMenuUp: {
      type: Boolean,
      default: false
    },
    secondaryMenuUp: {
      type: Boolean,
      default: false
    },
    modelValue: {},
    // its body a column of its height, filled by what is in it
    // (presets EditingBuilder.Fill, go-rvq/rvq#41)
    fill: {
      type: Boolean,
      default: false
    },
    // opened expanded (fullscreen); the expand button still turns it
    expanded: {
      type: Boolean,
      default: false
    },
    // on a phone (narrower than md, 960 px): always the whole screen,
    // with no expand button
    fullscreenOnMobile: {
      type: Boolean,
      default: true
    }
  },
  emits: ['update:modelValue', 'open', 'close'],

  setup(props) {
    if (props.setup) {
      props.setup()
    }
    const display = useDisplay()
    // a phone's: narrower than md (960 px) — Vuetify's mobile (below lg)
    // would take a laptop for one
    const mobile = computed(() => display.smAndDown.value)
    return {mobile}
  },

  data: (self) => ({
    isOpen: useModel(self, 'modelValue'),
    isExpanded: !!self.expanded,
    isMainMenuOpen: false,
    isSecondaryMenuOpen: false
  }),

  computed: {
    // the whole screen: expanded, or a phone's
    isFullscreen(): boolean {
      return this.isExpanded || (this.fullscreenOnMobile && this.mobile)
    },
    // the expand button: not on a phone (it is always the whole screen there)
    showExpand(): boolean {
      return this.expandable && !(this.fullscreenOnMobile && this.mobile)
    },
    cIsOpen: {
      get() {
        return this.isOpen as boolean
      },
      // asks the owner (v-model): its answer — isOpen, the model — opens or
      // closes it (watch isOpen). An owner may refuse a close (a form with
      // changes not saved: closer.requestClose), and the dialog stays open.
      set(v: boolean) {
        this.isOpen = v
      }
    }
  },

  methods: {
    computed,
    // the page's scroll, locked while it is open (its own lock: a dialog
    // opened from it, closed, does not give the page its scroll back)
    openCb() {
      lockScroll(this, 'overflow-hidden')
    },
    closeCb() {
      unlockScroll(this)
    },
    hasHeader() {
      return this.expandable || this.closable || this.$slots.header || false
    },
    mainMenuScope() {
      return {
        x: true,
        open: this.isMainMenuOpen,
        density: this.density,
        close: () => (this.isMainMenuOpen = false),
        class: [
          'vx-dialog-drawer__main-menu',
          this.mainMenuUp ? 'vx-dialog-drawer__main-menu__up' : ''
        ],
        drawerUpStyle: { top: 0, height: '100%' }
      }
    },
    secondaryMenuScope() {
      return {
        x: true,
        open: this.isSecondaryMenuOpen,
        density: this.density,
        close: () => (this.isSecondaryMenuOpen = false),
        class: [
          'vx-dialog-drawer__secondary-menu',
          this.secondaryMenuUp ? 'vx-dialog-drawer__secondary-menu__up' : ''
        ],
        drawerUpStyle: { top: 0, height: '100%' }
      }
    },
    activatorScope() {
      const self = this
      return {
        isActive: computed({
          set(v: boolean) {
            self.cIsOpen = v
          },
          get() {
            return self.cIsOpen
          }
        })
      }
    }
  },

  watch: {
    // opened or closed — as the model says, not as asked —: its callbacks
    isOpen(val) {
      // each opening as it was asked (expanded or not)
      if (val) {
        this.isExpanded = !!this.expanded
      }
      if (!val) {
        // closed: its menus too (a menu left open holds the page's scroll)
        this.isMainMenuOpen = false
        this.isSecondaryMenuOpen = false
      }
      this.$emit(val ? 'open' : 'close')
      if (val) {
        this.openCb()
      } else {
        this.closeCb()
      }
    }
  },

  mounted() {
    if (this.isOpen) {
      this.openCb()
    }
  },

  unmounted() {
    this.closeCb()
  }
})
</script>

<template>
  <v-dialog
    v-model="cIsOpen"
    :class="['vx-dialog', isFullscreen ? 'vx-dialog-expanded' : '']"
    v-bind="containerProps"
    :fullscreen="isFullscreen"
    scrollable
  >
    <template v-if="$slots.activator" v-slot:activator="slotProps">
      <slot name="activator" v-bind="slotProps ?? {}" />
    </template>
    <v-card>
      <template v-if="isMainMenuOpen" :key="`main-menu`">
        <TempVar v-slot="{ mm }" :define="{ mm: mainMenuScope() }">
          <NavigationDrawer
            v-if="$slots.mainMenu"
            variant="menu"
            close-icon="mdi-arrow-left"
            location="left"
            :style="mm.drawerUpStyle"
            :model-value="mm.open"
            @update:model-value="(v: boolean) => v || mm.close()"
            temporary
            closable
            :density="density"
            :title="mainMenuTitle"
          >
            <slot name="mainMenu" v-bind="mm"></slot>
          </NavigationDrawer>
          <slot v-else name="mainMenuContainer" v-bind="mm"></slot>
        </TempVar>
      </template>
      <template v-else-if="isSecondaryMenuOpen">
        <TempVar v-slot="{ s }" :define="{ s: secondaryMenuScope() }">
          <NavigationDrawer
            v-if="$slots.secondaryMenu"
            variant="menu"
            close-icon="mdi-arrow-left"
            location="right"
            :style="s.drawerUpStyle"
            :model-value="s.open"
            @update:model-value="(v: boolean) => v || s.close()"
            temporary
            closable
            :density="density"
            :title="secondaryMenuTitle"
          >
            <slot name="secondaryMenu" v-bind="s"></slot>
          </NavigationDrawer>
          <slot v-else name="secondaryMenuContainer" v-bind="s"></slot>
        </TempVar>
      </template>

      <template
        v-if="
          hasHeader && !(isMainMenuOpen && mainMenuUp) && !(isSecondaryMenuOpen && secondaryMenuUp)
        "
      >
        <slot name="prependHeader" />
        <v-toolbar :density="density as Density" v-bind="toolbarProps">
          <slot name="prependToolbar" />
          <template v-slot:prepend v-if="$slots.mainMenu || $slots.mainMenuContainer || $slots.prependLeftToolbarActions || $slots.appendLeftToolbarActions">
            <slot name="prependLeftToolbarActions" />
            <v-btn
              v-if="!isMainMenuOpen"
              icon="mdi-menu"
              @click="isMainMenuOpen = !isMainMenuOpen"
            ></v-btn>
            <slot name="appendLeftToolbarActions" />
          </template>
          <slot v-if="$slots.header" name="header"></slot>
          <v-toolbar-title v-else-if="title">{{ title }}</v-toolbar-title>
          <template v-slot:append>
            <slot name="prependRightToolbarActions" />
            <v-btn
              v-if="($slots.secondaryMenuContainer || $slots.secondaryMenu) && !isMainMenuOpen"
              icon="mdi-dots-vertical"
              @click="isSecondaryMenuOpen = !isSecondaryMenuOpen"
            ></v-btn>
            <v-btn
              v-if="showExpand"
              :icon="isExpanded ? 'mdi-arrow-collapse' : 'mdi-arrow-expand'"
              data-vx-dialog-expand
              @click="isExpanded = !isExpanded"
            ></v-btn>
            <v-btn
              v-if="closable && !isMainMenuOpen && !isSecondaryMenuOpen"
              :icon="closeIcon"
              @click="cIsOpen = false"
            />
            <slot name="appendRightToolbarActions" />
          </template>
          <slot name="appendToolbar" />
        </v-toolbar>
        <slot name="appendHeader" />
        <v-divider></v-divider>
      </template>
      <div v-if="$slots.top">
        <slot name="top" />
      </div>
      <v-card-text v-if="$slots.body" :class="{ 'vx-fill-body': fill }" style="background-color: rgba(var(--v-theme-background))">
        <slot name="body" v-bind="activatorScope()"></slot>
      </v-card-text>
      <slot v-else></slot>
      <template v-if="$slots.bottom">
        <v-divider />
        <v-card-actions
          ><slot
            name="bottom"
            :isActive="
              computed({
                set(v: boolean) {
                  cIsOpen = v
                },
                get() {
                  return cIsOpen
                }
              })
            "
        /></v-card-actions>
      </template>
      <slot name="portals" />
    </v-card>
  </v-dialog>
</template>
