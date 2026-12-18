<script setup lang="ts">
import {computed, onMounted, ref} from 'vue'
import {capitalized, useVxMessages} from '@/lib/locale'
import {encodeFilterData, filterData} from '@/lib/Filter/FilterData'
import {FilterItem} from '@/lib/Filter/Model'
import ItemFilter from '@/lib/Filter/components/ItemFilter.vue'
import DatetimeRangeItem from '@/lib/Filter/components/DatetimeRangeItem.vue'
import DateRangeItem from '@/lib/Filter/components/DateRangeItem.vue'
import DateItem from '@/lib/Filter/components/DateItem.vue'
import NumberItem from '@/lib/Filter/components/NumberItem.vue'
import StringItem from '@/lib/Filter/components/StringItem.vue'
import LinkageSelectItem from '@/lib/Filter/components/LinkageSelectItem.vue'
import MultipleSelectItem from '@/lib/Filter/components/MultipleSelectItem.vue'
import SelectItem from '@/lib/Filter/components/SelectItem.vue'
import TreeSelectItem from '@/lib/Filter/components/TreeSelectItem.vue'
import MonthRangeItem from '@/lib/Filter/components/MonthRangeItem.vue'
import MonthItem from '@/lib/Filter/components/MonthItem.vue'
import RecordPickerItem from '@/lib/Filter/components/RecordPickerItem.vue'

const props = defineProps({
  internalValue: { type: Array<any>, required: true },
  replaceWindowLocation: Boolean,
  // the words, over the page's vue-i18n's (vx): given only to change them
  translations: { type: Object, default: undefined } as any
})

const model = defineModel()
const emit = defineEmits(['data'])

// the words: the vue-i18n's vx, the translations given over them (a key, or
// a group: month, number, string, multipleSelect)
const vx = useVxMessages()
const tr = computed(() => {
  const w = vx.value
  const given = (props.translations ?? {}) as any
  return {
    clearAll: given.clearAll || w.filterClearAll,
    clear: given.clear || w.clear,
    add: given.add || w.filterAdd,
    apply: given.apply || w.apply,
    to: given.to || w.filterTo,
    filterBy: w.filterBy,
    search: given.search || w.filterSearch,
    // the month pickers count the months from 1
    month: { year: w.year, month: w.month, monthNames: ['', ...w.monthNames.map(capitalized)], ...given.month },
    number: {
      equals: w.filterNumberEquals, between: w.filterNumberBetween, greaterThan: w.filterNumberGreaterThan,
      lessThan: w.filterNumberLessThan, and: w.filterNumberAnd, ...given.number
    },
    string: { equals: w.filterStringEquals, contains: w.filterStringContains, ...given.string },
    multipleSelect: { in: w.filterIn, notIn: w.filterNotIn, ...given.multipleSelect }
  }
})
const t = tr

const itemTypes: any = {
  DatetimeRangeItem,
  DateRangeItem,
  MonthRangeItem,
  DateItem,
  MonthItem,
  NumberItem,
  StringItem,
  LinkageSelectItem,
  MultipleSelectItem,
  SelectItem,
  TreeSelectItem,
  RecordPickerItem
}

const trans = computed<any>(() => {
  const t = tr.value
  return {
    DatetimeRangeItem: { to: t.to },
    DateRangeItem: { to: t.to },
    MonthRangeItem: { to: t.to, clear: t.clear, apply: t.apply, ...t.month },
    MonthItem: { clear: t.clear, apply: t.apply, ...t.month },
    DateItem: { to: t.to },
    NumberItem: t.number,
    StringItem: t.string,
    SelectItem: {},
    MultipleSelectItem: t.multipleSelect,
    TreeSelectItem: { ...t.multipleSelect, search: t.search },
    LinkageSelectItem: {},
    RecordPickerItem: {}
  }
})

const getSelectedIndexes = (value: FilterItem[]): number[] => {
  return value
    .map((op: FilterItem, i: number) => {
      if (op.selected) {
        return i
      }
      return -1
    })
    .filter((i: number) => i !== -1)
}

const visible = ref(false)
const selectedIndexs = ref(getSelectedIndexes(props.internalValue))

const clickDone = () => {
  // collect all query keys in the filter, remove them from location search first. then add it by selecting status
  // but keep original search conditions
  const filterKeys = props.internalValue.map((op: FilterItem, i: number) => {
    return op.key
  })

  const event = {
    filterKeys: filterKeys,
    filterData: filterData(props.internalValue),
    encodedFilterData: encodeFilterData(props.internalValue)
  }
  model.value = event
  visible.value = false
  emit('data', event.filterData)
}

const clearAll = (e: any) => {
  // the ones fixed by the URL (locked) stay
  props.internalValue.map((op: any) => {
    if (!op.locked) op.selected = false
  })
  selectedIndexs.value = getSelectedIndexes(props.internalValue)
  clickDone()
}

const clear = (e: any) => {
  selectedIndexs.value = getSelectedIndexes(props.internalValue)
  clickDone()
  e.stopPropagation()
}

const filtersGetFunc = (f: (item: FilterItem) => boolean, isFoldedItem: boolean) => {
  return (itemTypes: any, trans: any) => {
    return props.internalValue
      .filter((op: FilterItem) => {
        if (!f(op)) {
          return false
        }
        // throw new Error(`itemType '${op.itemType}' not supported`)
        return itemTypes[op.itemType]
      })
      .map((op: FilterItem, i: number) => {
        return {
          itemComp: itemTypes[op.itemType],
          op: op,
          internalValue: props.internalValue,
          isFoldedItem: isFoldedItem,
          translations: tr.value,
          compTranslations: trans[op.itemType],
          config: op.config,
          index: i
        }
      })
  }
}

// the filters of the bar: the ones applied first (folded or not), then the
// others not folded — each part in the order they are declared
const appliedFilters = computed(() => {
  return filtersGetFunc((item) => !!item.selected, false)(itemTypes, trans.value)
})
const otherFilters = computed(() => {
  return filtersGetFunc((item) => !item.folded && !item.selected, false)(itemTypes, trans.value)
})
const foldedFilters = computed(() => {
  return filtersGetFunc((item) => item.folded && !item.selected, true)(itemTypes, trans.value)
})

onMounted(() => {
  const data = filterData(props.internalValue)
  if (data.length) {
    emit('data', data)
  }
})
</script>

<template>
  <!-- the bar: the filters' chips (the ones applied first; a line that
       scrolls on a phone) and its actions, icons (their names in tooltips) -->
  <div class="vx-filter-bar">
    <div class="vx-filter-chips">
      <item-filter
        v-for="item in appliedFilters"
        :key="item.op.key"
        v-model="item.op"
        v-bind="item"
        @change="clickDone"
        @clear="clear"
      ></item-filter>
      <item-filter
        v-for="item in otherFilters"
        :key="item.op.key"
        v-model="item.op"
        v-bind="item"
        @change="clickDone"
        @clear="clear"
      ></item-filter>
    </div>
    <div class="vx-filter-actions">
      <!-- clear the filters: only when one shown is applied (not a locked one) -->
      <v-btn
        v-if="internalValue.some((item) => item.selected && !item.locked)"
        @click="clearAll"
        variant="text"
        size="small"
        icon
        :aria-label="t.clearAll"
        data-filter-clear-all
      >
        <v-icon icon="mdi-filter-remove-outline"></v-icon>
        <v-tooltip activator="parent" location="top" :text="t.clearAll" />
      </v-btn>
      <v-menu v-if="foldedFilters.length > 0" :close-on-content-click="false" class="rounded-lg">
        <template v-slot:activator="{ props }">
          <v-btn v-bind="props" variant="text" size="small" icon color="primary" :aria-label="t.add">
            <v-icon icon="mdi-filter-plus-outline"></v-icon>
            <v-tooltip activator="parent" location="top" :text="t.add" />
          </v-btn>
        </template>
        <v-list variant="flat" class="white pa-0">
          <item-filter
            v-for="item in foldedFilters"
        :key="item.op.key"
            v-model="item.op"
            v-bind="item"
            @change="clickDone"
            @clear="clear"
          ></item-filter>
        </v-list>
      </v-menu>
    </div>
  </div>
</template>

<style scoped>
/* its actions on the top, by the first line of the chips (not in the middle
   of the lines they wrap in) */
.vx-filter-bar {
  display: flex;
  align-items: flex-start;
  gap: 4px;
  width: 100%;
  min-width: 0;
}
.vx-filter-chips {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  flex: 1 1 auto;
  min-width: 0;
}
.vx-filter-actions {
  display: flex;
  align-items: center;
  flex: 0 0 auto;
  margin-top: 4px;
}
/* a phone: the chips in a line that scrolls (by the finger) */
@media (max-width: 599.98px) {
  .vx-filter-chips {
    flex-wrap: nowrap;
    overflow-x: auto;
    scrollbar-width: none;
    -webkit-overflow-scrolling: touch;
  }
  .vx-filter-chips::-webkit-scrollbar {
    display: none;
  }
  .vx-filter-chips :deep(.v-chip) {
    flex-shrink: 0;
  }
}
</style>
