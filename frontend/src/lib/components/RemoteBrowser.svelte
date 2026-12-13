<script lang="ts">
  import * as Dialog from "$lib/components/ui/dialog";
  import { Button } from "$lib/components/ui/button";
  import { ScrollArea } from "$lib/components/ui/scroll-area";
  import ArrowLeftIcon from "@lucide/svelte/icons/arrow-left";
  import FolderIcon from "@lucide/svelte/icons/folder";
  import LoaderIcon from "@lucide/svelte/icons/loader-circle";
  import { AccountAPI, errorMessage } from "$lib/api";
  import { fmtRemote } from "$lib/format";

  let {
    open = $bindable(false),
    start = "",
    onPick,
  }: { open?: boolean; start?: string; onPick: (path: string) => void } = $props();

  let cur = $state("");
  let dirs = $state<string[]>([]);
  let loading = $state(false);
  let message = $state("");

  async function load(p: string) {
    cur = p;
    dirs = [];
    loading = true;
    message = "";
    try {
      const got = await AccountAPI.ListDirs(p);
      if (cur !== p) return;
      dirs = got ?? [];
      if (dirs.length === 0) message = "Sem subpastas";
    } catch (err) {
      if (cur !== p) return;
      // A path that does not exist yet is fine: it is created on the first sync.
      message = `Não foi possível listar: ${errorMessage(err)}`;
    } finally {
      if (cur === p) loading = false;
    }
  }

  function up() {
    const i = cur.lastIndexOf("/");
    load(i < 0 ? "" : cur.slice(0, i));
  }

  $effect(() => {
    if (open) load(start.replace(/^\/+|\/+$/g, ""));
  });
</script>

<Dialog.Root bind:open>
  <Dialog.Content class="sm:max-w-lg">
    <Dialog.Header>
      <Dialog.Title>Escolher pasta do Drive</Dialog.Title>
    </Dialog.Header>

    <div class="flex items-center gap-2">
      <Button variant="outline" size="icon-sm" aria-label="Voltar" disabled={cur === ""} onclick={up}>
        <ArrowLeftIcon />
      </Button>
      <span class="truncate font-medium">{fmtRemote(cur)}</span>
    </div>

    <ScrollArea class="h-72 rounded-md border">
      <div class="p-1">
        {#each dirs as d (d)}
          <button
            type="button"
            class="flex w-full items-center gap-2 rounded-md px-2 py-1.5 text-left text-sm hover:bg-accent"
            onclick={() => load(cur ? `${cur}/${d}` : d)}
          >
            <FolderIcon class="size-4 shrink-0 text-muted-foreground" />
            <span class="truncate">{d}</span>
          </button>
        {/each}
        {#if loading}
          <div class="flex items-center gap-2 p-3 text-sm text-muted-foreground">
            <LoaderIcon class="size-4 animate-spin" /> Carregando…
          </div>
        {:else if message}
          <p class="p-3 text-sm text-muted-foreground">{message}</p>
        {/if}
      </div>
    </ScrollArea>

    <Dialog.Footer>
      <Button variant="outline" onclick={() => (open = false)}>Cancelar</Button>
      <Button
        disabled={cur === ""}
        onclick={() => {
          onPick(cur);
          open = false;
        }}
      >
        Usar esta pasta
      </Button>
    </Dialog.Footer>
  </Dialog.Content>
</Dialog.Root>
