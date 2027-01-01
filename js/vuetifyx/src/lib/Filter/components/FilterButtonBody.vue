<script setup lang="ts">
import {FilterItem} from '@/lib/Filter/Model'
import {computed} from 'vue'
import {useVxMessages} from '@/lib/locale'
import {isMonth, monthName} from '@/lib/month'
import * as constants from '@/lib/Filter/Constants'

const props = defineProps<{
  op: FilterItem
  compTranslations: any
}>()
const emit = defineEmits(['clear'])
const vx = useVxMessages()
// fullValueComputed is what the filter applied holds, whole; showValueComputed
// it cut to the chip (the whole on hover).
const fullValueComputed = computed(() => {
  let showValue = ''
  if (props.op.selected) {
    switch (props.op.itemType) {
      case 'DatetimeRangeItem':
      case 'DateRangeItem':
      case 'MonthRangeItem': {
        const mod = props.op.modifier || constants.ModifierBetween

        if (mod === constants.ModifierBetween) {
          if (props.op.valueFrom) {
            if (props.op.valueTo) {
              showValue = `${props.op.valueFrom} - ${props.op.valueTo}`
            } else {
              showValue = ` >= ${props.op.valueFrom}`
            }
          } else {
            if (props.op.valueTo) {
              showValue = ` < ${props.op.valueTo}`
            }
          }
        }
        break
      }
      case 'DateItem':
      case 'MonthItem': {
        showValue = props.op.valueIs
        break
      }
      case 'NumberItem': {
        const mod = props.op.modifier || 'equals'

        if (mod === 'equals') {
          const floatValue = parseFloat(props.op.valueIs)
          if (!isNaN(floatValue)) {
            showValue += floatValue
          }
        }

        if (mod === 'between') {
          const floatFrom = parseFloat(props.op.valueFrom || '')
          const floatTo = parseFloat(props.op.valueTo || '')
          const fromValid = !isNaN(floatFrom)
          const toValid = !isNaN(floatTo)
          if (fromValid) {
            if (toValid) {
              showValue = `${props.op.valueFrom} - ${props.op.valueTo}`
            } else {
              showValue = ` >= ${props.op.valueFrom}`
            }
          } else {
            if (toValid) {
              showValue = ` <= ${props.op.valueTo}`
            }
          }
        }

        if (mod === 'greaterThan') {
          const floatValue = parseFloat(props.op.valueIs)
          if (!isNaN(floatValue)) {
            showValue += ' > ' + props.op.valueFrom
          }
        }

        if (mod === 'lessThan') {
          const floatValue = parseFloat(props.op.valueIs)
          if (!isNaN(floatValue)) {
            showValue += ' < ' + props.op.valueTo
          }
        }
        break
      }
      case 'StringItem': {
        const mod = props.op.modifier || 'equals'
        if (mod === 'equals' && props.op.valueIs) {
          showValue = props.op.valueIs
        }

        if (mod === 'contains' && props.op.valueIs) {
          showValue = ' ~ ' + props.op.valueIs
        }
        break
      }
      case 'SelectItem': {
        const mod = props.op.modifier || 'equals'
        if (mod === 'equals' && props.op.valueIs) {
          showValue = props.op.options!.find((o) => o.value === props.op.valueIs)!.text
        }
        break
      }
      case 'MultipleSelectItem': {
        const mod = props.op.modifier || 'in'
        const textsAre = props.op
          .options!.filter((o) => props.op.valuesAre.includes(o.value))
          .map((o) => o.text)
        if ((props.op as any).config?.months) {
          textsAre.push(...props.op.valuesAre.filter(isMonth).map((m) => monthName(m, vx.value.monthNames)))
        }
        if (
          (mod === 'in' || mod === 'notIn') &&
          props.op.valuesAre &&
          props.op.valuesAre.length > 0
        ) {
          // as chips (one of them): their names; else the modifier too
          showValue = (props.op as any).config?.chips && mod === 'in'
            ? textsAre.join(', ')
            : ` ${props.compTranslations[mod]} [ ${textsAre.join(', ')} ]`
        }
        break
      }
      case 'RecordPickerItem': {
        // the labels of the records chosen (the options), else their keys
        if (props.op.valuesAre && props.op.valuesAre.length > 0) {
          showValue = props.op.valuesAre
            .map((v) => props.op.options?.find((o) => o.value === v)?.text ?? v)
            .join(', ')
        }
        break
      }
      case 'TreeSelectItem': {
        // valuesAre are the selected paths themselves ("PageOptions.Layout", …):
        // each by its option's text — its labels from the top, a trail
        // ("Configurações › Página › Margens › Superior") — and its real path
        // beside it; an option of no text of its own, its path alone.
        const mod = props.op.modifier || 'in'
        if (props.op.valuesAre && props.op.valuesAre.length > 0) {
          const label = props.compTranslations?.[mod] || mod
          const shown = props.op.valuesAre.map((v: string) => {
            const text = props.op.options?.find((o: any) => o.value === v)?.text
            return text && text !== v ? `${text} (${v})` : v
          })
          showValue = ` ${label} [ ${shown.join(', ')} ]`
        }
        break
      }
      case 'LinkageSelectItem': {
        const textsAre = props.op.valuesAre.map((o, i) => {
          const item = props.op.linkageSelectData?.items[i].find((x: any) => {
            return o === x.ID
          })
          return item.Name ? item.Name : item.ID
        })
        showValue = textsAre.join(',')
        break

        // const mod =  props.op.modifier || 'equals'
        // const textsAre =  props.op
        //   .options!.filter((o) =>  props.op.valuesAre.includes(o.value))
        //   .map((o) => o.text)
        // if (mod === 'equals' &&  props.op.valuesAre &&  props.op.valuesAre.length > 0) {
        //   showValue = textsAre.join(', ')
        // }
        // break
      }
      default:
        throw new Error(`itemType '${props.op.itemType}' not supported`)
    }
  }

  return showValue
})

const showValueComputed = computed(() => {
  const showValueCopy = fullValueComputed.value
  let showValue = ''
  let showLen = 0
  for (let i = 0; i < showValueCopy.length; i++) {
    showValue += showValueCopy.charAt(i)
    if (showValueCopy.charCodeAt(i) > 127) {
      showLen += 2
    } else {
      showLen++
    }
    if (showLen > 66) {
      showValue += '...'
      break
    }
  }
  return showValue
})

const clear = (e: any) => {
  emit('clear', e)
}
</script>

<template>
  <!-- its icon centered on the line of its text -->
  <span class="d-inline-flex align-center" :class="op.locked ? 'cursor-default' : 'cursor-pointer'">
    <!-- fixed by the URL: a lock, no clearing -->
    <v-icon v-if="op.locked" start icon="mdi-lock-outline" data-filter-lock></v-icon>
    <v-icon
      v-else
      start
      @click="clear"
      :icon="op.selected ? 'mdi-close-circle' : 'mdi-plus-circle'"
      :color="op.selected ? 'error' : undefined"
    ></v-icon>
    <span>{{ op.label }}</span>
    <span v-if="op.selected" class="ml-1">
      | <span class="text-primary">{{ showValueComputed }}</span>
    </span>
    <!-- the chip is cut to its width: the whole of it on hover -->
    <v-tooltip
      v-if="op.selected && fullValueComputed !== showValueComputed"
      activator="parent"
      location="bottom"
      max-width="640"
    >
      {{ op.label }} | {{ fullValueComputed }}
    </v-tooltip>
  </span>
</template>

<style scoped></style>
