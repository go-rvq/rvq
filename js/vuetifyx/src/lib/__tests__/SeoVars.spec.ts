import {expect, it} from 'vitest'
import {mount} from '@vue/test-utils'
import {createI18n} from 'vue-i18n'
import {createVuetify} from 'vuetify'
import * as components from 'vuetify/components'
import SeoVars from '@/lib/SeoVars.vue'

// The words of the variables of a SEO setting are of the page's language.
it.each([
  ['en', ['Name', 'Description', 'Value', 'No variables.']],
  ['pt-BR', ['Nome', 'Descrição', 'Valor', 'Nenhuma variável.']],
])('vx-seo-vars in %s', (locale, words) => {
  const i18n = createI18n({legacy: false, locale: locale as string, fallbackLocale: 'en'})
  const w = mount(SeoVars, {global: {plugins: [createVuetify({components}), i18n]}})
  expect(w.findAll('th, td').map((x) => x.text()).filter((x) => x)).toEqual(words)
})
