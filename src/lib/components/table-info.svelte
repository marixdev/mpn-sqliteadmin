<script lang="ts">
  import type { API, TableData } from '$lib/api'
  import type { Condition } from '$lib/types'
  import type { Labels } from '$lib/labels'
  import { onMount } from 'svelte'
  import DataTable from './table/data-table.svelte'
  const {api, selectedTable, t}: {api: API; selectedTable: string; t: Labels} = $props()
  let data: TableData | null = $state(null)
  let busy = $state(true)
  let error = $state('')
  let sequence = 0
  async function load(condition: Condition, limit: number, offset: number) {
    const id = ++sequence
    busy = true; error = ''
    const result = await api.fetchTableData(selectedTable, condition, limit, offset)
    if (id !== sequence) return
    if (result.ok) data = result.data
    else error = result.message
    busy = false
  }
  onMount(() => { void load({cases: [],logicalOperator:'and'}, 50, 0); return ()=>{sequence++} })
</script>

{#if error}<p class="text-destructive rounded-md border border-destructive p-3 mb-3 break-words" role="alert">{error}</p>{/if}
{#if data}
  <DataTable {api} {data} {selectedTable} {t} {busy} onRefetch={load}/>
{:else if busy}
  <p role="status">{t.loading}</p>
{:else}
  <button class="border rounded px-3 py-2" onclick={()=>load({cases:[],logicalOperator:'and'},50,0)}>{t.refresh}</button>
{/if}
