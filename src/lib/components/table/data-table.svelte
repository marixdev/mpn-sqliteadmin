<script lang="ts">
  import { API, MAX_LIMIT, MAX_DELETE, MAX_OFFSET, type TableData } from '$lib/api'
  import type { Cell, CellKind, Condition, Filter, Operator, TableRow } from '$lib/types'
  import type { Labels } from '$lib/labels'
  import { ChevronLeft, ChevronRight, Filter as FilterIcon, RefreshCw, Pencil, Trash2 } from 'lucide-svelte'

  let { api, data, selectedTable, t, busy, onRefetch }: {
    api: API; data: TableData; selectedTable: string; t: Labels; busy: boolean;
    onRefetch: (condition: Condition, limit: number, offset: number) => void
  } = $props()
  let selected = $state<string[]>([])
  let filters = $state<Filter[]>([])
  let applied = $state<Filter[]>([])
  let showFilters = $state(false)
  let showStructure = $state(false)
  let limit = $state(50)
  let offset = $state(0)
  let working = $state(false)
  let error = $state('')
  let editing = $state<{ key: string; column: string; kind: Exclude<CellKind,'blob'>; text: string }|null>(null)
  const operators: Operator[] = ['eq','neq','like','lt','lte','gt','gte','null','notnull']
  const enabled = $derived(api.session.canWrite && !busy && !working)
  let confirmation = $state(false)

  function fetchPage(newOffset: number) {
    selected = []; editing = null; confirmation = false
    offset = Math.max(0, Math.min(MAX_OFFSET,newOffset))
    const size = Math.max(1,Math.min(MAX_LIMIT,Number.isInteger(limit) ? limit : 50))
    limit = size
    onRefetch({cases: applied.map(x=>({...x})),logicalOperator:'and'}, size, offset)
  }
  function applyFilters() {
    applied = filters.filter(f=>f.column).map(f=>({...f}))
    fetchPage(0)
  }
  function selectRow(key: string, checked: boolean) {
    if (checked && selected.length < MAX_DELETE) selected = [...selected,key]
    if (!checked) selected = selected.filter(k=>k!==key)
  }
  function beginEdit(row: TableRow, column: string, cell: Cell) {
    if (!enabled || !row.key || !cell.editable || cell.kind==='blob' || cell.truncated) return
    editing = {key: row.key,column,kind:cell.kind,text:cell.text}
    error = ''
  }
  async function save() {
    if (!editing || !enabled) return
    const change = {...editing}
    working = true; error = ''
    const res = await api.updateRow(selectedTable,change.key,[{column:change.column,kind:change.kind,text:change.kind==='null'?'':change.text}])
    working = false
    if (res.ok) fetchPage(offset)
    else error = res.message
  }
  async function remove() {
    if (!enabled || !confirmation || !selected.length) return
    const keys = [...selected]
    working = true; error = ''
    const res = await api.deleteRows(selectedTable,keys)
    working = false; confirmation = false
    if (res.ok) fetchPage(Math.max(0,data.rows.length===keys.length ? offset-limit : offset))
    else error = res.message
  }
</script>

<section class="bg-card border rounded-xl min-w-0 overflow-hidden">
  <div class="p-4 border-b flex flex-wrap gap-3 items-center justify-between">
    <div class="min-w-0"><h2 class="font-semibold text-lg break-all">{selectedTable}</h2><p class="text-muted-foreground text-sm">{t.rows}: {data.tableInfo.count}</p></div>
    <div class="flex flex-wrap gap-2">
      <button class="mpn-btn" onclick={()=>showStructure=!showStructure}>{showStructure?t.data:t.structure}</button>
      <button class="mpn-btn" onclick={()=>showFilters=!showFilters}><FilterIcon size={15}/>{t.filter}{applied.length?' ('+applied.length+')':''}</button>
      <button class="mpn-btn" disabled={busy||working} aria-label={t.refresh} onclick={()=>fetchPage(offset)}><RefreshCw size={15}/></button>
      {#if api.session.canWrite && selected.length}
        <button class="mpn-btn text-destructive" disabled={!enabled} onclick={()=>{confirmation=true;editing=null}}><Trash2 size={15}/>{t.delete} ({selected.length})</button>
      {/if}
    </div>
  </div>
  {#if showFilters}
    <div class="p-3 border-b space-y-2">
      {#each filters as filter,i}
        <div class="grid grid-cols-2 sm:grid-cols-[minmax(0,1fr)_100px_minmax(0,1fr)_auto] gap-2">
          <select class="mpn-input" aria-label={t.column} bind:value={filter.column}>{#each data.tableInfo.columns as col}<option value={col.name}>{col.name}</option>{/each}</select>
          <select class="mpn-input" aria-label={t.operator} bind:value={filter.operator}>{#each operators as op}<option value={op}>{op}</option>{/each}</select>
          <input class="mpn-input" aria-label={t.value} maxlength="4096" bind:value={filter.value} disabled={filter.operator==='null'||filter.operator==='notnull'}/>
          <button class="mpn-btn text-destructive" aria-label={t.clear} onclick={()=>filters=filters.filter((_,j)=>i!==j)}><Trash2 size={16}/></button>
        </div>
      {/each}
      <div class="flex flex-wrap gap-2">
        <button class="mpn-btn" disabled={filters.length>=12||!data.tableInfo.columns.length} onclick={()=>filters=[...filters,{column:data.tableInfo.columns[0].name,operator:'eq',value:''}]}>{t.add}</button>
        <button class="mpn-btn primary" disabled={busy||working} onclick={applyFilters}>{t.apply}</button>
        <button class="mpn-btn" disabled={busy||working} onclick={()=>{filters=[];applyFilters()}}>{t.clear}</button>
      </div>
    </div>
  {/if}
  {#if error}<p role="alert" class="p-3 text-destructive border-b break-words">{error}</p>{/if}
  {#if confirmation}
    <div class="p-4 border-b bg-muted" role="alert">
      <p class="font-medium mb-3">{t.confirm} ({selected.length})</p>
      <div class="flex gap-2"><button class="mpn-btn danger" disabled={!enabled} onclick={remove}>{t.delete}</button><button class="mpn-btn" disabled={working} onclick={()=>confirmation=false}>{t.cancel}</button></div>
    </div>
  {/if}
  {#if editing}
    <div class="p-4 border-b bg-muted space-y-3">
      <h3 class="font-semibold break-all">{t.edit}: {editing.column}</h3>
      <label class="block text-sm">{t.type}<select class="mpn-input block mt-1" bind:value={editing.kind}><option value="text">TEXT</option><option value="integer">INTEGER</option><option value="real">REAL</option><option value="null">NULL</option></select></label>
      {#if editing.kind!=='null'}<label class="block text-sm">{t.value}<textarea class="mpn-input w-full block mt-1" rows="3" maxlength="4096" bind:value={editing.text}></textarea></label>{/if}
      <div class="flex gap-2"><button class="mpn-btn primary" disabled={!enabled} onclick={save}>{t.save}</button><button class="mpn-btn" disabled={working} onclick={()=>editing=null}>{t.cancel}</button></div>
    </div>
  {/if}
  {#if busy}<div role="status" class="px-4 py-2 text-sm text-muted-foreground">{t.loading}</div>{/if}
  <div class="overflow-x-auto" aria-busy={busy}>
    {#if showStructure}
      <table class="w-full text-sm"><thead class="bg-muted"><tr><th>{t.column}</th><th>{t.type}</th><th>{t.key}</th></tr></thead><tbody>{#each data.tableInfo.columns as col}<tr><td>{col.name}</td><td>{col.dataType}</td><td>{col.pk||'—'}</td></tr>{/each}</tbody></table>
    {:else}
      <table class="w-full text-sm">
        <thead class="bg-muted"><tr>
          {#if api.session.canWrite}<th class="w-12"><span class="sr-only">{t.selectRow}</span></th>{/if}
          {#each data.tableInfo.columns as col}<th>{col.name}<span class="text-xs text-muted-foreground ml-2 font-normal">{col.dataType}</span></th>{/each}
        </tr></thead>
        <tbody>
          {#each data.rows as row,i}
            <tr>
              {#if api.session.canWrite}<td><input type="checkbox" aria-label={t.selectRow+' '+(i+1)} disabled={!enabled||!row.key||(!selected.includes(row.key)&&selected.length>=MAX_DELETE)} checked={!!row.key&&selected.includes(row.key)} onchange={e=>row.key&&selectRow(row.key,e.currentTarget.checked)}/></td>{/if}
              {#each data.tableInfo.columns as col}
                {@const cell = row.values[col.name]}
                <td>
                  {#if cell}
                    <div class="flex items-center gap-2 max-w-[320px]">
                      <span class="truncate min-w-0 {cell.kind==='null'?'italic text-muted-foreground':''}" title={cell.kind==='null'?t.nullValue:cell.text}>{cell.kind==='null'?t.nullValue:cell.text}</span>
                      {#if cell.truncated||cell.kind==='blob'}<span class="text-xs text-muted-foreground shrink-0">{t.truncated}</span>{/if}
                      {#if enabled&&row.key&&cell.editable&&!cell.truncated&&cell.kind!=='blob'}<button class="shrink-0 p-1 rounded hover:bg-accent" aria-label={t.edit+' '+col.name} onclick={()=>beginEdit(row,col.name,cell)}><Pencil size={14}/></button>{/if}
                    </div>
                  {/if}
                </td>
              {/each}
            </tr>
          {:else}<tr><td colspan={data.tableInfo.columns.length+(api.session.canWrite?1:0)} class="text-muted-foreground">{t.noRows}</td></tr>{/each}
        </tbody>
      </table>
    {/if}
  </div>
  {#if !showStructure}
    <div class="flex flex-wrap items-center justify-between gap-3 p-3 border-t">
      <div class="text-sm text-muted-foreground">{offset+1}–{offset+data.rows.length} · {t.rows}</div>
      <div class="flex items-center gap-2 flex-wrap">
        <label class="text-sm">{t.limit}<select class="mpn-input ml-2" bind:value={limit} disabled={busy||working} onchange={()=>fetchPage(0)}>{#each [20,50,100] as n}<option value={n}>{n}</option>{/each}</select></label>
        <button class="mpn-btn" aria-label={t.previous} disabled={busy||working||offset===0} onclick={()=>fetchPage(offset-limit)}><ChevronLeft size={18}/></button>
        <button class="mpn-btn" aria-label={t.next} disabled={busy||working||!data.hasMore||offset+limit>MAX_OFFSET} onclick={()=>fetchPage(offset+limit)}><ChevronRight size={18}/></button>
      </div>
    </div>
  {/if}
</section>
<style>
  th,td{padding:10px 12px;text-align:left;white-space:nowrap;border-bottom:1px solid hsl(var(--border));border-right:1px solid hsl(var(--border));}
  th{font-weight:600}
  tr:last-child td{border-bottom:0}
  th:last-child,td:last-child{border-right:0}
</style>
