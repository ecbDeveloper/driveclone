<script lang="ts">
  import * as Dialog from "$lib/components/ui/dialog";
  import * as RadioGroup from "$lib/components/ui/radio-group";
  import * as Select from "$lib/components/ui/select";
  import { Button } from "$lib/components/ui/button";
  import { Input } from "$lib/components/ui/input";
  import { Label } from "$lib/components/ui/label";
  import { Checkbox } from "$lib/components/ui/checkbox";
  import FolderOpenIcon from "@lucide/svelte/icons/folder-open";
  import CloudIcon from "@lucide/svelte/icons/cloud";
  import TriangleAlertIcon from "@lucide/svelte/icons/triangle-alert";
  import RemoteBrowser from "./RemoteBrowser.svelte";
  import { Direction, FoldersAPI, errorMessage, type Folder } from "$lib/api";
  import { directionHelp, directionLabel, directionWarning, fmtInterval, intervals } from "$lib/format";
  import { app } from "$lib/state.svelte";

  let { open = $bindable(false), folder }: { open?: boolean; folder: Folder | null } = $props();

  let localPath = $state("");
  let remotePath = $state("");
  let direction = $state<string>(Direction.Bidirectional);
  let autoSync = $state(true);
  let interval = $state("120");
  let error = $state("");
  let saving = $state(false);
  let browsing = $state(false);

  $effect(() => {
    if (!open) return;
    localPath = folder?.localPath ?? "";
    remotePath = folder?.remotePath ?? "";
    direction = folder?.direction ?? Direction.Bidirectional;
    autoSync = folder?.autoSync ?? true;
    interval = String(folder?.intervalMinutes ?? 120);
    error = "";
  });

  async function pickLocal() {
    try {
      const p = await FoldersAPI.PickLocalFolder(localPath);
      if (p) localPath = p;
    } catch (err) {
      error = errorMessage(err);
    }
  }

  async function save(e: SubmitEvent) {
    e.preventDefault();
    saving = true;
    error = "";
    try {
      await FoldersAPI.Save({
        id: folder?.id ?? 0,
        localPath,
        remotePath,
        direction: direction as Direction,
        autoSync,
        intervalMinutes: Number(interval),
      });
      open = false;
      app.refresh();
    } catch (err) {
      error = errorMessage(err);
    } finally {
      saving = false;
    }
  }
</script>

<Dialog.Root bind:open>
  <Dialog.Content class="sm:max-w-2xl">
    <Dialog.Header>
      <Dialog.Title>{folder ? "Editar pasta" : "Adicionar pasta"}</Dialog.Title>
      <Dialog.Description>Escolha uma pasta do computador e a pasta do Drive que ela espelha.</Dialog.Description>
    </Dialog.Header>

    <form id="folder-form" class="grid gap-5" onsubmit={save}>
      <div class="grid gap-2">
        <Label for="local-path">Pasta local</Label>
        <div class="flex gap-2">
          <Input id="local-path" bind:value={localPath} placeholder="/home/você/Documentos" />
          <Button type="button" variant="outline" onclick={pickLocal}><FolderOpenIcon /> Escolher…</Button>
        </div>
      </div>

      <div class="grid gap-2">
        <Label for="remote-path">Pasta no Drive</Label>
        <div class="flex gap-2">
          <div class="flex flex-1 items-center rounded-md border border-input focus-within:ring-3 focus-within:ring-ring/50">
            <span class="pl-3 text-sm whitespace-nowrap text-muted-foreground">Meu Drive /</span>
            <input
              id="remote-path"
              bind:value={remotePath}
              placeholder="Backup/Documentos"
              class="h-9 min-w-0 flex-1 bg-transparent px-2 text-sm outline-none"
            />
          </div>
          <Button type="button" variant="outline" disabled={!app.connected} onclick={() => (browsing = true)}>
            <CloudIcon /> Procurar…
          </Button>
        </div>
      </div>

      <div class="grid gap-2">
        <Label>Direção</Label>
        <RadioGroup.Root bind:value={direction} class="flex flex-wrap gap-x-6 gap-y-2">
          {#each Object.keys(directionLabel) as d (d)}
            <div class="flex items-center gap-2">
              <RadioGroup.Item value={d} id={`dir-${d}`} />
              <Label for={`dir-${d}`} class="font-normal">{directionLabel[d]}</Label>
            </div>
          {/each}
        </RadioGroup.Root>
        {#if directionWarning[direction]}
          <div class="mt-2 flex items-start gap-2.5 rounded-md border border-warning/30 bg-warning/10 px-3 py-2.5 text-sm">
            <TriangleAlertIcon class="mt-0.5 size-4 shrink-0 text-warning" />
            <div class="grid gap-0.5">
              <p class="font-medium text-warning">{directionWarning[direction]}</p>
              <p class="text-muted-foreground">{directionHelp[direction]}</p>
            </div>
          </div>
        {:else}
          <p class="mt-2 text-sm text-muted-foreground">{directionHelp[direction]}</p>
        {/if}
      </div>

      <div class="flex flex-wrap items-center gap-3">
        <div class="flex items-center gap-2">
          <Checkbox id="autosync" bind:checked={autoSync} />
          <Label for="autosync" class="font-normal">Sincronizar automaticamente a cada</Label>
        </div>
        <Select.Root type="single" bind:value={interval} disabled={!autoSync}>
          <Select.Trigger class="w-32">{fmtInterval(Number(interval))}</Select.Trigger>
          <Select.Content>
            {#each intervals as m (m)}
              <Select.Item value={String(m)} label={fmtInterval(m)} />
            {/each}
          </Select.Content>
        </Select.Root>
      </div>

      {#if error}
        <p class="rounded-md bg-destructive/10 px-3 py-2 text-sm text-destructive">{error}</p>
      {/if}
    </form>

    <Dialog.Footer>
      <Button variant="outline" onclick={() => (open = false)}>Cancelar</Button>
      <Button type="submit" form="folder-form" disabled={saving}>Salvar</Button>
    </Dialog.Footer>
  </Dialog.Content>
</Dialog.Root>

<RemoteBrowser bind:open={browsing} start={remotePath} onPick={(p) => (remotePath = p)} />
