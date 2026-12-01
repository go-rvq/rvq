import { genericComponent, propsFactory, useRender } from 'vuetify/lib/util/index'
import { computed, h, nextTick, type PropType, ref, watch } from 'vue'
import { VBtn, VIcon, VPagination, VSpacer, VTextField } from 'vuetify/components'
import Dialog from './Dialog.vue'
import { fmt, useI18n } from './locale/index'

// An icon chosen (vx-icon-input): the field shows the icon and its name; a
// click opens a dialog where the name is typed — the icons whose names have
// the words typed shown, a click choosing one — or used as it is. The
// value is the icon's name with its prefix ("mdi-web"), what VIcon takes.
//
// The icons are the font's own, read from the page's stylesheets (the rules
// `.mdi-<name>::before` that draw one): no list in the bundle, always the
// font loaded. A stylesheet of another origin cannot be read; then (or to
// offer only some) the icons are given (icons).

/** PREFIX is the prefix of the names of the icons of the font. */
const PREFIX = 'mdi-'

let fontIcons: string[] | undefined

/** iconsOfFont are the names of the icons of the font (without the
 * prefix), sorted: of the page's stylesheets, once. */
export function iconsOfFont(): string[] {
  if (fontIcons && fontIcons.length) return fontIcons
  const names = new Set<string>()
  if (typeof document !== 'undefined') {
    for (const ss of Array.from(document.styleSheets)) {
      let rules: CSSRuleList
      try {
        rules = ss.cssRules
      } catch {
        continue // another origin's
      }
      for (const r of Array.from(rules)) {
        const sel = (r as CSSStyleRule).selectorText
        if (!sel || !sel.includes('.' + PREFIX)) continue
        // a rule that draws a glyph (not mdi-spin, mdi-rotate-45: no content)
        const content = (r as CSSStyleRule).style?.content
        if (!content || content === 'none' || content === 'normal' || content === '""') continue
        for (const m of sel.matchAll(/\.mdi-([a-z0-9-]+)::?before/g)) names.add(m[1])
      }
    }
  }
  fontIcons = Array.from(names).sort()
  return fontIcons
}

/** bare is a name without the prefix, in lower case. */
const bare = (s: string) => s.trim().toLowerCase().replace(/^mdi-/, '')

/** search are the names of icons with every word of query (spaces or
 * hyphens between them), the closest first: the name itself, one starting
 * with it, the shorter. */
export function searchIcons(icons: string[], query: string): string[] {
  const q = bare(query)
  const words = q.split(/[\s-]+/).filter(Boolean)
  if (!words.length) return icons
  const rank = (n: string) => (n === q ? 0 : n.startsWith(q) ? 1 : n.startsWith(words[0]) ? 2 : 3)
  return icons
    .filter((n) => words.every((w) => n.includes(w)))
    .sort((a, b) => rank(a) - rank(b) || a.length - b.length || (a < b ? -1 : 1))
}

export const makeVXIconInputProps = propsFactory(
  {
    modelValue: { type: String, default: '' },
    label: String,
    hint: String,
    placeholder: String,
    name: String,
    readonly: Boolean,
    disabled: Boolean,
    clearable: { type: Boolean, default: true },
    errorMessages: { type: [String, Array] as PropType<string | string[]>, default: () => [] },
    variant: String as PropType<VTextField['$props']['variant']>,
    density: String as PropType<VTextField['$props']['density']>,
    // the icons offered (names, with or without the prefix): none, the font's
    icons: Array as PropType<string[]>,
    // the title of the dialog: none, the words' (iconChoose)
    dialogTitle: String,
    // the icons of a page of the dialog: only they are drawn (thousands of
    // buttons at once would weigh on the page)
    pageSize: { type: Number, default: 300 }
  },
  'VXIconInput'
)

export const VXIconInput = genericComponent()({
  name: 'VXIconInput',
  // the attributes go to the field; the root, one element (the dialog
  // beside the field, teleported), takes the component's directives —
  // web.VField's v-assign, the value given to the form: of two roots, Vue
  // would drop them
  inheritAttrs: false,

  props: makeVXIconInputProps(),

  emits: {
    'update:modelValue': (_v: string) => true
  },

  setup(props, { emit, attrs }) {
    const { t } = useI18n()
    const open = ref(false)
    const query = ref('')
    const icons = ref<string[]>([])

    const found = computed(() => searchIcons(icons.value, query.value))
    const page = ref(1)
    const size = computed(() => Math.max(1, props.pageSize))
    const pages = computed(() => Math.max(1, Math.ceil(found.value.length / size.value)))
    const shown = computed(() =>
      found.value.slice((page.value - 1) * size.value, page.value * size.value)
    )
    // a search: from its first page
    watch(query, () => (page.value = 1))
    // a name typed that is no icon offered: used as it is (a font of another
    // origin, a name known)
    const typed = computed(() => {
      const q = bare(query.value)
      return /^[a-z0-9]+(-[a-z0-9]+)*$/.test(q) && !icons.value.includes(q) ? q : ''
    })
    const current = computed(() => bare(props.modelValue || ''))

    function show() {
      if (props.readonly || props.disabled) return
      icons.value = props.icons?.length
        ? Array.from(new Set(props.icons.map(bare))).sort()
        : iconsOfFont()
      query.value = ''
      // the page of the icon chosen
      const at = icons.value.indexOf(bare(props.modelValue || ''))
      page.value = at < 0 ? 1 : Math.floor(at / size.value) + 1
      open.value = true
    }

    function choose(name: string) {
      emit('update:modelValue', name ? PREFIX + bare(name) : '')
      open.value = false
    }

    // Enter: the icon of the name typed, the only one found, or the name as
    // it is
    function enter() {
      const q = bare(query.value)
      if (icons.value.includes(q)) choose(q)
      else if (found.value.length === 1) choose(found.value[0])
      else if (typed.value) choose(typed.value)
    }

    // the chosen one in sight as the dialog opens
    const search = ref<{ focus: () => void } | null>(null)
    // opened: the chosen one in sight, the search focused (after the
    // dialog's transition)
    watch(open, async (v) => {
      if (!v) return
      await nextTick()
      document
        .querySelector('.vx-icon-input__grid .vx-icon-input__current')
        ?.scrollIntoView({ block: 'nearest' })
      await new Promise((r) => setTimeout(r, 250))
      if (open.value) search.value?.focus()
    })

    useRender(() => (
      <div class="vx-icon-input-root">
        <VTextField
          {...attrs}
          class="vx-icon-input"
          modelValue={props.modelValue}
          label={props.label}
          hint={props.hint}
          placeholder={props.placeholder || t('iconChoose')}
          name={props.name}
          disabled={props.disabled}
          errorMessages={props.errorMessages}
          variant={props.variant}
          density={props.density}
          readonly
          clearable={props.clearable && !props.readonly && !props.disabled}
          onClick:clear={() => choose('')}
          onClick:control={show}
          {...{
            onKeydown: (e: KeyboardEvent) => {
              if (e.key === 'Enter' || e.key === ' ' || e.key === 'ArrowDown') {
                e.preventDefault()
                show()
              }
            }
          }}
          appendInnerIcon={props.readonly || props.disabled ? undefined : 'mdi-magnify'}
        >
          {{
            'prepend-inner': () => (
              <VIcon
                icon={current.value ? PREFIX + current.value : 'mdi-image-outline'}
                class={{ 'text-medium-emphasis': !current.value }}
              />
            )
          }}
        </VTextField>
        {h(
          Dialog,
          {
            modelValue: open.value,
            'onUpdate:modelValue': (v: boolean) => (open.value = v),
            title: props.dialogTitle || t('iconChoose'),
            expandable: true,
            closable: true,
            density: 'compact',
            containerProps: {
              maxWidth: 760,
              // the focus in it is its own: a dialog this one opened from (a
              // form's, of the page's Vuetify — another stack of overlays
              // than vx-dialog's) would take it back to itself
              contentProps: { onFocusin: (e: FocusEvent) => e.stopPropagation() }
            }
          },
          {
            top: () => (
              <div class="px-4 pt-3 pb-2">
                <VTextField
                  ref={search}
                  v-model={query.value}
                  clearable
                  hideDetails
                  density="compact"
                  variant="outlined"
                  prependInnerIcon="mdi-magnify"
                  placeholder={t('iconSearch')}
                  {...{
                    onKeydown: (e: KeyboardEvent) => {
                      if (e.key === 'Enter') {
                        e.preventDefault()
                        enter()
                      }
                    }
                  }}
                />
                {typed.value && (
                  <VBtn
                    class="mt-2"
                    variant="tonal"
                    size="small"
                    prependIcon={PREFIX + typed.value}
                    {...{ onClick: () => choose(typed.value) }}
                  >
                    {fmt(t('iconUse'), { name: PREFIX + typed.value })}
                  </VBtn>
                )}
              </div>
            ),
            body: () =>
              shown.value.length ? (
                <div
                  class="vx-icon-input__grid d-flex flex-wrap ga-1"
                  style="min-height: 360px; align-content: flex-start"
                >
                  {shown.value.map((n) => (
                    <VBtn
                      key={n}
                      icon={PREFIX + n}
                      {...{ title: PREFIX + n, 'aria-label': PREFIX + n }}
                      variant={n === current.value ? 'tonal' : 'text'}
                      color={n === current.value ? 'primary' : undefined}
                      class={{ 'vx-icon-input__current': n === current.value }}
                      {...{ onClick: () => choose(n) }}
                    />
                  ))}
                </div>
              ) : (
                <div class="text-medium-emphasis text-center pa-6" style="min-height: 360px">
                  {t('iconNone')}
                </div>
              ),
            bottom: () => (
              <>
                <span class="text-caption text-medium-emphasis px-2">
                  {fmt(t('iconCount'), { total: found.value.length })}
                </span>
                <VSpacer />
                {pages.value > 1 && (
                  <VPagination
                    v-model={page.value}
                    length={pages.value}
                    totalVisible={5}
                    density="compact"
                    size="small"
                  />
                )}
                <VSpacer />
                <VBtn variant="text" {...{ onClick: () => (open.value = false) }}>
                  {t('cancel')}
                </VBtn>
              </>
            )
          }
        )}
      </div>
    ))
    return {}
  }
})

export type VXIconInput = InstanceType<typeof VXIconInput>
export default VXIconInput
