<script lang="ts">
  import { onMount } from 'svelte'
  import { connect, scopeFromURL } from '$lib/api'
  import type { PanelSession } from '$lib/types'
  import { labels } from '$lib/labels'
  import TableViewer from './table-viewer.svelte'
  import ModeSwitcher from './mode-switcher.svelte'
  import { Database, ArrowLeft, CircleAlert } from 'lucide-svelte'
  let session: PanelSession | null = $state(null)
  let error = $state('')
  let loading = $state(true)
  let lang = $state('en')
  let t = $derived(labels(lang))
  const scope = scopeFromURL(window.location.search)
  const back = scope ? '/sites/' + encodeURIComponent(scope.site) + '/databases' : '/'
  onMount(async () => {
    lang = navigator.language.startsWith('vi') ? 'vi' : 'en'
    if (!scope) { error = t.invalid; loading = false; return }
    const result = await connect(scope)
    if (result.ok) {
      session = result.data; lang = session.language
      document.documentElement.lang = lang
    } else error = result.message
    loading = false
  })
</script>

<div class="min-h-screen bg-background text-foreground flex flex-col">
  <header class="border-b bg-card px-4 py-3 flex items-center justify-between gap-3 flex-wrap">
    <div class="flex items-center gap-3 min-w-0">
      <div class="rounded-lg bg-primary text-primary-foreground p-2 shrink-0"><Database size={22}/></div>
      <div class="min-w-0"><div class="text-xs font-semibold text-muted-foreground">Mini Panel</div><h1 class="font-semibold text-lg">{t.title}</h1></div>
    </div>
    <div class="flex items-center gap-2">
      <a href={back} class="inline-flex items-center rounded-md border px-3 py-2 text-sm gap-2 hover:bg-accent"><ArrowLeft size={16}/>{t.back}</a>
      <ModeSwitcher label={t.theme}/>
    </div>
  </header>
  {#if loading}
    <div class="p-6" role="status">{t.loading}</div>
  {:else if session}
    <div class="border-b px-4 py-3 flex items-center gap-2 text-sm flex-wrap break-all">
      <Database size={16}/><strong>{session.name}</strong><span class="text-muted-foreground">· {session.site}</span>
      {#if !session.canWrite}<span class="border rounded px-2 py-1 text-xs">{t.viewOnly}</span>{/if}
    </div>
    <TableViewer {session} {t}/>
  {:else}
    <main class="flex-1 flex items-center justify-center p-4">
      <section class="bg-card border rounded-xl p-6 max-w-md w-full">
        <CircleAlert class="text-destructive mb-3" size={30}/>
        <h2 class="text-xl font-semibold mb-2">{t.error}</h2>
        <p role="alert" class="text-muted-foreground break-words">{error}</p>
        <a href={back} class="inline-block mt-5 rounded-md bg-primary text-primary-foreground px-4 py-2">{t.back}</a>
      </section>
    </main>
  {/if}
</div>
