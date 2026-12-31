import { createStorage } from './storage'
import { closerUrlOwnsPopstate } from './closer-url'
import {
    type App,
    createApp,
    type DefineComponent,
    defineComponent,
    onMounted,
    provide,
    reactive,
    ref,
    shallowRef
} from 'vue'
import {GlobalEvents} from 'vue-global-events'
import GoPlaidFormGuard from '@/form-guard'
import { maskDirective } from '@/mask'
import GoPlaidScope from '@/go-plaid-scope.vue'
import GoPlaidEventBase from '@/go-plaid-event-base.vue'
import GoPlaidPortal from '@/go-plaid-portal.vue'
import GoPlaidRunScript from '@/go-plaid-run-script.vue'
import UserComponent from '@/user-component.vue'
import {componentByTemplate} from '@/component-by-template'
import {Builder, plaid} from '@/builder'
import {keepScroll} from '@/keepScroll'
import {assignOnMounted} from '@/assign'
import {createCloser} from '@/closer'

// The portal "flash", where the messages of the events are drawn, is the root's
// and not the page's: a page replaced (a reload, a push state) keeps the
// message said with it until its time is over.
export const Root = defineComponent({
  props: {
    initialTemplate: {
      type: String,
      required: true
    }
  },

  setup(props, { emit, attrs, expose }) {
    const current = shallowRef<DefineComponent | null>(null)
    const form = reactive({})
    provide('form', form)

    const locals = reactive({})
    provide('locals', locals)

    // the root closer: nothing above it, but it has the same shape as every
    // other one (callbacks included), so `closer.show = …` is always meaningful
    const closer = createCloser()
    provide('closer', closer)

    // Refresh hooks a saved form calls (see presets FormHost): every scope that
    // owns something the change affects appends its own, and passes the longer
    // list on. The root starts it empty.
    provide('onSaveCallbacks', [])

    const fullscreen = reactive({})
    provide('fullscreen', locals)

    const vars = reactive({
      __notification: {}
    })
    provide('vars', vars)

    const _plaid = (): Builder => {
      return plaid().updateRootTemplate(updateRootTemplate).vars(vars)
    }
    provide('plaid', _plaid)

    const isFetching = ref(false)
    provide('isFetching', isFetching)

    const updateRootTemplate = (template: string) => {
      current.value = componentByTemplate(template, {
        form,
        locals
      })
    }
    provide('updateRootTemplate', updateRootTemplate)

    onMounted(() => {
      updateRootTemplate(props.initialTemplate)

      window.addEventListener('fetchStart', (e: Event) => {
        isFetching.value = true
      })
      window.addEventListener('fetchEnd', (e: Event) => {
        isFetching.value = false
      })
      window.addEventListener('popstate', (evt) => {
        // a page plaid pushed — unless the Back (or Forward) only closes
        // overlays: they close, the page stays (closer-url)
        if (evt && evt.state != null && !closerUrlOwnsPopstate()) {
          _plaid().onpopstate(evt)
        }
      })
    })

    return {
      current
    }
  },
  template: `
      <div id="app" v-cloak>
        <component :is="current"></component>
        <go-plaid-portal :visible="true" portal-name="flash"></go-plaid-portal>
      </div>
    `
})

export const plaidPlugin = {
  install(app: App) {
    // Globals every template expression may reach — they belong to the PLUGIN,
    // not to createWebApp: a page rendered in a test mounts Root with the plugin
    // alone, and `$closer(…)` (how a form host declares its state) has to
    // resolve there too.
    //
    // `onSaveCallbacks` must resolve to an empty list wherever nobody provided
    // one (see FormHost).
    // o botão de copiar existe em páginas renderizadas por qualquer app que use
    // o plugin, então o par vive aqui e não só no createWebApp
    const copiedToClipboard = ref(false)
    app.config.globalProperties.copiedToClipboard = copiedToClipboard
    app.config.globalProperties.copyToClipboard = (text: string) => {
      window.navigator.clipboard.writeText(text)
      copiedToClipboard.value = true
      window.setTimeout(() => {
        copiedToClipboard.value = false
      }, 1000)
    }

    app.config.globalProperties.$closer = createCloser
    // the browser's localStorage in the templates (storage.ts)
    app.config.globalProperties.$storage = createStorage()
    app.config.globalProperties.onSaveCallbacks = []
    app.config.globalProperties.presetsListing = null
    app.config.globalProperties.presetsDetailing = null
    app.config.globalProperties.presetsCreating = null
    app.config.globalProperties.presetsEditing = null

    app.component('GoPlaidScope', GoPlaidScope)
    app.component('GoPlaidEventBase', GoPlaidEventBase)
    app.component('GoPlaidPortal', GoPlaidPortal)
    app.component('GoPlaidRunScript', GoPlaidRunScript)
    app.component('UserComponent', UserComponent)
    app.component('GoPlaidFormGuard', GoPlaidFormGuard)
    app.directive('keep-scroll', keepScroll)
    app.directive('assign', assignOnMounted)
    app.directive('mask', maskDirective)
    app.component('GlobalEvents', GlobalEvents)
  }
}

export interface FlashMessages {
  parent: FlashMessages
  items: any[]
}

export function createWebApp(template: string): App<Element> {
  const app = createApp(Root, {
    initialTemplate: template
  })

  app.use(plaidPlugin)
  return app
}
