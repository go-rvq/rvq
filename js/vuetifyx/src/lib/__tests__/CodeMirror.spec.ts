import {expect, it, vi} from 'vitest'
import {flushPromises} from '@vue/test-utils'
import {diagnosticCount, forEachDiagnostic} from '@codemirror/lint'

import CodeMirror from '../CodeMirror'
import {mountTemplate} from '@/lib/__tests__/testutils'

// jsdom draws nothing: CodeMirror measures its text
Range.prototype.getClientRects ??= () => [] as unknown as DOMRectList

// The Gad languages load their grammar (@gad-lang/codemirror-gad); a name the
// registry has not is plain text.
it.each([
  ['gad', {}],
  ['gadx', {}],
  ['gadt', {}],
  ['gadt', {templateStart: '{', templateEnd: '}'}],
])('CodeMirror %s %o loads its grammar', async (language, delims) => {
  const wrapper = mountTemplate(CodeMirror, {language, modelValue: '', ...delims})
  // the grammar is imported asynchronously
  await vi.waitFor(() => expect((wrapper.vm as any).resolvedLang.length).toBeGreaterThan(0), {timeout: 5000})
})

it('CodeMirror without a grammar is plain text', async () => {
  const wrapper = mountTemplate(CodeMirror, {language: 'nope', modelValue: ''})
  await flushPromises()
  expect((wrapper.vm as any).resolvedLang.length).toBe(0)
})

// The errors of the code: underlined at their line and column, their lines
// marked, the cursor at the first; others given, the ones before gone.
it('CodeMirror marks its diagnostics', async () => {
  const wrapper = mountTemplate(CodeMirror, {
    modelValue: 'a := 1\nb := "é" + nada\nc := ',
    diagnostics: [
      {line: 3, column: 6, message: 'expected operand'},
      {line: 2, column: 12, message: 'unresolved reference'},
    ],
  })
  const vm = wrapper.vm as any
  await vi.waitFor(() => expect(diagnosticCount(vm.view.state)).toBe(2), {timeout: 5000})
  const found: [string, string][] = []
  forEachDiagnostic(vm.view.state, (d, from, to) => found.push([d.message, vm.view.state.sliceDoc(from, to)]))
  expect(found).toEqual([['unresolved reference', 'nada'], ['expected operand', '']])
  expect(vm.view.state.selection.main.head).toBe('a := 1\nb := "é" + '.length)
  expect(wrapper.find('.cm-lintRange-error').text()).toBe('nada')
  expect(wrapper.findAll('.cm-lint-marker-error').length).toBeGreaterThan(0)

  await wrapper.setProps({diagnostics: []})
  await flushPromises()
  expect(diagnosticCount(vm.view.state)).toBe(0)
})

it('CodeMirror given no diagnostics has no column for them', async () => {
  const wrapper = mountTemplate(CodeMirror, {modelValue: 'a'})
  await flushPromises()
  expect(wrapper.find('.cm-gutter-lint').exists()).toBe(false)
})
