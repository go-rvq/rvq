<template>
  <slot :plaid="plaid"></slot>
</template>

<script setup lang="ts">
// The address and the query of the events of what is in it with no address
// of their own (Builder.base): a page drawn in a dialog of another
// (go-rvq/rvq#46) — its events go to it, its portal_id with them —, not to
// the window's. It gives no form nor locals of its own (go-plaid-scope does).
import {inject, provide} from 'vue'
import type {Builder} from '@/builder'
import type {QueryValue} from '@/types'

const props = defineProps<{
  url?: string
  query?: Record<string, QueryValue>
  // a reload in it (__reload__): this event, its query with it — the
  // content drawn again (presets_PageDialog), not the window
  reloadEvent?: string
  reloadQuery?: Record<string, QueryValue>
}>()

const parent = inject<() => Builder>('plaid')
const plaid = (): Builder =>
  parent!().base(props.url, props.query, props.reloadEvent ? { event: props.reloadEvent, query: props.reloadQuery } : undefined)
provide('plaid', plaid)
</script>
