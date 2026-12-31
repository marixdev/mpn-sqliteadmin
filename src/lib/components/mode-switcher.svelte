<script lang="ts">
  import Sun from 'lucide-svelte/icons/sun'
  import Moon from 'lucide-svelte/icons/moon'
  import { ModeWatcher, toggleMode } from 'mode-watcher'
  import { Button } from '$lib/components/ui/button'
  let { label = 'Toggle theme' }: { label?: string } = $props()
</script>
<Button onclick={toggleMode} variant="outline" size="icon" aria-label={label}>
  <Sun class="h-5 w-5 dark:hidden"/>
  <Moon class="h-5 w-5 hidden dark:block"/>
</Button>
<ModeWatcher />
