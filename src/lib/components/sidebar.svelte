<script lang="ts">
  import { Table2 } from 'lucide-svelte'
  import type { Labels } from '$lib/labels'
  let {tables, selectedTable, onSelect, t}: { tables: string[]; selectedTable: string | undefined; onSelect: (table:string)=>void; t: Labels } = $props()
</script>

<aside class="bg-card border-b lg:border-b-0 lg:border-r p-3 min-w-0">
  <h2 class="text-sm font-semibold mb-2 flex gap-2 items-center"><Table2 size={16}/>{t.tables}</h2>
  <select class="lg:hidden w-full bg-background rounded-md border px-3 py-2 text-sm" aria-label={t.tables} value={selectedTable ?? ''} onchange={e=>onSelect(e.currentTarget.value)}>
    {#each tables as table}<option value={table}>{table}</option>{/each}
  </select>
  <nav class="hidden lg:flex flex-col gap-1 max-h-[calc(100dvh-180px)] overflow-y-auto" aria-label={t.tables}>
    {#each tables as table}
      <button class="text-left text-sm px-3 py-2 rounded-md break-all hover:bg-accent {selectedTable===table?'bg-primary text-primary-foreground':''}" onclick={()=>onSelect(table)}>{table}</button>
    {/each}
  </nav>
</aside>
