<script lang="ts">
  import * as AlertDialog from "$lib/components/ui/alert-dialog";
  import { Button } from "$lib/components/ui/button";
  import StatusPill from "$lib/components/StatusPill.svelte";
  import PlusIcon from "@lucide/svelte/icons/plus";
  import RefreshCwIcon from "@lucide/svelte/icons/refresh-cw";
  import PencilIcon from "@lucide/svelte/icons/pencil";
  import Trash2Icon from "@lucide/svelte/icons/trash-2";
  import { toast } from "svelte-sonner";
  import { Direction, FolderState, FoldersAPI, SyncAPI, errorMessage, type Folder } from "$lib/api";
  import { directionLabel, fmtInterval, fmtRemote, folderTone, toneLabel } from "$lib/format";
  import { app } from "$lib/state.svelte";

  let { onAdd, onEdit }: { onAdd: () => void; onEdit: (f: Folder) => void } = $props();

  let removing = $state<Folder | null>(null);

  const arrow: Record<string, string> = {
    [Direction.Bidirectional]: "⇄",
    [Direction.Upload]: "→",
    [Direction.Download]: "←",
  };

  async function remove() {
    if (!removing) return;
    try {
      await FoldersAPI.Delete(removing.id);
    } catch (err) {
      toast.error(errorMessage(err));
    }
    removing = null;
  }
</script>

<div class="flex h-full min-h-0 flex-col gap-3">
  <div class="flex items-center justify-between">
    <h2 class="text-sm font-medium">
      Pastas sincronizadas <span class="font-normal text-muted-foreground">{app.folders.length}</span>
    </h2>
    <Button size="sm" onclick={onAdd}><PlusIcon /> Adicionar pasta</Button>
  </div>

  <div class="min-h-0 flex-1 overflow-auto">
    {#if app.folders.length === 0}
      <p class="border-y py-10 text-center text-sm text-muted-foreground">
        Nenhuma pasta ainda. Use “Adicionar pasta” para ligar uma pasta do computador a uma pasta do Drive.
      </p>
    {:else}
      <ul class="divide-y border-y">
        {#each app.folders as s (s.folder.id)}
          {@const f = s.folder}
          {@const tone = folderTone(s)}
          <li class="flex items-center gap-6 py-3">
            <div class="min-w-0 flex-1">
              <p class="truncate text-sm font-medium" title={f.localPath}>{f.localPath}</p>
              <p class="truncate text-sm text-muted-foreground">
                {arrow[f.direction]} {fmtRemote(f.remotePath)}
                <span class="px-1">·</span>{directionLabel[f.direction]}
                <span class="px-1">·</span>{f.autoSync ? `a cada ${fmtInterval(f.intervalMinutes)}` : "manual"}
              </p>
            </div>
            <div class="w-40 shrink-0 text-sm" title={tone === "error" ? s.last?.error : undefined}>
              <StatusPill {tone} label={toneLabel[tone]} />
            </div>
            <div class="flex shrink-0 items-center gap-1">
              <Button
                variant="ghost"
                size="sm"
                class="text-primary hover:text-primary"
                disabled={!app.connected || s.state !== FolderState.FolderIdle}
                onclick={() => SyncAPI.SyncNow(f.id)}
              >
                <RefreshCwIcon /> Sincronizar
              </Button>
              <Button variant="ghost" size="icon-sm" aria-label="Editar" title="Editar" onclick={() => onEdit(f)}>
                <PencilIcon />
              </Button>
              <Button
                variant="ghost"
                size="icon-sm"
                aria-label="Remover"
                title="Remover"
                class="text-muted-foreground hover:text-destructive"
                onclick={() => (removing = f)}
              >
                <Trash2Icon />
              </Button>
            </div>
          </li>
        {/each}
      </ul>
    {/if}
  </div>
</div>

<AlertDialog.Root open={removing !== null} onOpenChange={(o) => !o && (removing = null)}>
  <AlertDialog.Content>
    <AlertDialog.Header>
      <AlertDialog.Title>Remover esta pasta?</AlertDialog.Title>
      <AlertDialog.Description>
        Para de sincronizar {removing?.localPath}. Se uma sincronização desta pasta estiver em andamento, ela será cancelada. Nenhum arquivo é apagado, nem no computador nem no Drive.
      </AlertDialog.Description>
    </AlertDialog.Header>
    <AlertDialog.Footer>
      <AlertDialog.Cancel>Cancelar</AlertDialog.Cancel>
      <AlertDialog.Action onclick={remove}>Remover</AlertDialog.Action>
    </AlertDialog.Footer>
  </AlertDialog.Content>
</AlertDialog.Root>
