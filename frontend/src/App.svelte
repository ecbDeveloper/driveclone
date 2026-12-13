<script lang="ts">
  import { onMount } from "svelte";
  import { ModeWatcher } from "mode-watcher";
  import * as Tabs from "$lib/components/ui/tabs";
  import { Toaster } from "$lib/components/ui/sonner";
  import ThemeToggle from "$lib/components/ThemeToggle.svelte";
  import FolderDialog from "$lib/components/FolderDialog.svelte";
  import InfoIcon from "@lucide/svelte/icons/info";
  import HistoryIcon from "@lucide/svelte/icons/history";
  import FolderIcon from "@lucide/svelte/icons/folder";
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
  <header class="flex items-center justify-between gap-4 border-b px-6 py-3">
    <Tabs.List>
      <Tabs.Trigger value="status"><InfoIcon /> Status</Tabs.Trigger>
      <Tabs.Trigger value="history"><HistoryIcon /> Histórico</Tabs.Trigger>
      <Tabs.Trigger value="folders"><FolderIcon /> Pastas</Tabs.Trigger>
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
