<script lang="ts">
  import { onMount } from "svelte";
  import { ModeWatcher } from "mode-watcher";
  import * as Tabs from "$lib/components/ui/tabs";
  import { Toaster } from "$lib/components/ui/sonner";
  import ThemeToggle from "$lib/components/ThemeToggle.svelte";
  import FolderDialog from "$lib/components/FolderDialog.svelte";
  import Status from "./tabs/Status.svelte";
  import History from "./tabs/History.svelte";
  import Folders from "./tabs/Folders.svelte";
  import { app } from "$lib/state.svelte";
  import type { Folder } from "$lib/api";

  let tab = $state("status");
  let dialogOpen = $state(false);
  let editing = $state<Folder | null>(null);

  function openFolder(f: Folder | null) {
    editing = f;
    dialogOpen = true;
  }

  onMount(() => app.start());
</script>

<ModeWatcher />
<Toaster richColors position="bottom-right" />

<Tabs.Root bind:value={tab} class="flex h-screen flex-col gap-0">
  <header class="flex h-12 items-center justify-between gap-4 border-b px-6">
    <Tabs.List variant="line" class="h-full gap-4">
      <Tabs.Trigger value="status" class="flex-none px-0 data-active:border-transparent dark:data-active:border-transparent dark:data-active:bg-transparent data-active:text-primary dark:data-active:text-primary after:bg-primary">Status</Tabs.Trigger>
      <Tabs.Trigger value="history" class="flex-none px-0 data-active:border-transparent dark:data-active:border-transparent dark:data-active:bg-transparent data-active:text-primary dark:data-active:text-primary after:bg-primary">Histórico</Tabs.Trigger>
      <Tabs.Trigger value="folders" class="flex-none px-0 data-active:border-transparent dark:data-active:border-transparent dark:data-active:bg-transparent data-active:text-primary dark:data-active:text-primary after:bg-primary">Pastas</Tabs.Trigger>
    </Tabs.List>
    <ThemeToggle />
  </header>

  <main class="min-h-0 flex-1 p-6">
    <Tabs.Content value="status" class="h-full">
      <Status onAddFolder={() => openFolder(null)} />
    </Tabs.Content>
    <Tabs.Content value="history" class="h-full">
      <History />
    </Tabs.Content>
    <Tabs.Content value="folders" class="h-full">
      <Folders onAdd={() => openFolder(null)} onEdit={(f) => openFolder(f)} />
    </Tabs.Content>
  </main>
</Tabs.Root>

<FolderDialog bind:open={dialogOpen} folder={editing} />
