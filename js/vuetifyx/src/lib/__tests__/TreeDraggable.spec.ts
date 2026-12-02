import { expect, it } from 'vitest'

import TreeDraggable from '../TreeDraggable.vue'
import { mountTemplate } from '@/lib/__tests__/testutils'
import { nextTick } from 'vue'

// a leaf (leafKey) has no list of children — nothing is dropped into it —, a
// folder one even when empty; a node's icon its iconKey's, else a folder's or
// a file's
it('vx-tree-draggable: leaves take no children, icons by iconKey', async () => {
  const items = [
    { id: 'g', title: 'G', leaf: false, icon: 'mdi-folder-account', children: [{ id: 'i1', title: 'one', leaf: true }] },
    { id: 'e', title: 'E', leaf: false, children: [] },
    { id: 'i2', title: 'two', leaf: true, icon: 'mdi-checkbox-blank-outline' }
  ]
  const wrapper = mountTemplate(TreeDraggable, { items, leafKey: 'leaf', iconKey: 'icon' })
  await nextTick()
  const node = (id: string) => wrapper.find(`.vx-tree-draggable__node[data-id="${id}"]`)
  // a folder: a list of children (even empty); a leaf: none
  expect(node('g').findAll('.vx-tree-draggable__list').length).toBe(1)
  expect(node('e').findAll('.vx-tree-draggable__list').length).toBe(1)
  expect(node('i1').findAll('.vx-tree-draggable__list').length).toBe(0)
  expect(node('i2').findAll('.vx-tree-draggable__list').length).toBe(0)
  // icons: the node's, else a folder's (empty: a file's, as before) or a file's
  expect(node('g').find('.vx-tree-draggable__row').html()).toContain('mdi-folder-account')
  expect(node('i2').find('.vx-tree-draggable__row').html()).toContain('mdi-checkbox-blank-outline')
  expect(node('i1').find('.vx-tree-draggable__row').html()).toContain('mdi-file-outline')

  // with no leafKey: every node a folder (as before)
  const plain = mountTemplate(TreeDraggable, { items })
  await nextTick()
  expect(plain.find('.vx-tree-draggable__node[data-id="i2"]').findAll('.vx-tree-draggable__list').length).toBe(1)
})
