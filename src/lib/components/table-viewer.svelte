<script lang="ts">
  import { onMount } from 'svelte'
  import { API } from '$lib/api'
  import type { PanelSession } from '$lib/types'
  import type { Labels } from '$lib/labels'
  import Sidebar from './sidebar.svelte'
  import TableInfo from './table-info.svelte'
  let {session, t}: {session: PanelSession; t: Labels} = $props()
  const api = $derived(new API(session))
  let tables: string[] = $state([])
  let selectedTable: string | undefined = $state()
  let error = $state('')
  let loading = $state(true)
  onMount(async () => {
    const res = await api.fetchTables()
    if (res.ok) { tables = res.data.tables ?? []; selectedTable = tables[0] }
    else error = res.message
    loading = false
  })
</script>

<div class="grid lg:grid-cols-[220px_minmax(0,1fr)] flex-1 min-w-0">
  <Sidebar {tables} {selectedTable} onSelect={(table) => selectedTable = table} {t}/>
  <main class="min-w-0 p-3 sm:p-5">
    {#if loading}<p role="status">{t.loading}</p>
    {:else if error}<p class="text-destructive" role="alert">{error}</p>
    {:else if !selectedTable}<p>{t.empty}</p>
    {:else}
      {#key selectedTable}
        <TableInfo {api} {selectedTable} {t}/>
      {/key}
    {/if}
  </main>
</div>
