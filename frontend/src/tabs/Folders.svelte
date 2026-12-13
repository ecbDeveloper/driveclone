<script lang="ts">
  import * as Card from "$lib/components/ui/card";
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

<div class="flex h-full min-h-0 flex-col gap-4">
  <div class="flex items-center justify-between">
    <p class="text-sm text-muted-foreground">
      {app.folders.length === 1 ? "1 pasta" : `${app.folders.length} pastas`}
    </p>
    <Button onclick={onAdd}><PlusIcon /> Adicionar pasta</Button>
  </div>

  <div class="min-h-0 flex-1 overflow-auto">
    {#if app.folders.length === 0}
      <Card.Root>
        <Card.Content class="py-10 text-center text-muted-foreground">
          Nenhuma pasta ainda. Clique em “Adicionar pasta” para escolher uma pasta local e uma pasta do Google Drive.
        </Card.Content>
      </Card.Root>
    {:else}
      <div class="grid gap-3">
        {#each app.folders as s (s.folder.id)}
          {@const f = s.folder}
          {@const tone = folderTone(s)}
          <Card.Root class="py-4">
            <Card.Content class="flex items-center gap-4">
              <div class="min-w-0 flex-1 space-y-1">
                <p class="truncate font-medium">
                  {f.localPath}
                  <span class="px-1 text-muted-foreground">{arrow[f.direction]}</span>
                  {fmtRemote(f.remotePath)}
                </p>
                <p class="flex flex-wrap items-center gap-x-3 text-sm text-muted-foreground">
                  <span>{directionLabel[f.direction]}</span>
                  <span>{f.autoSync ? `automático a cada ${fmtInterval(f.intervalMinutes)}` : "automático desligado"}</span>
                  <StatusPill {tone} label={toneLabel[tone]} />
                </p>
              </div>
              <div class="flex shrink-0 gap-1">
                <Button
                  variant="outline"
                  disabled={!app.connected || s.state !== FolderState.FolderIdle}
                  onclick={() => SyncAPI.SyncNow(f.id)}
                >
                  <RefreshCwIcon /> Sincronizar
                </Button>
                <Button variant="ghost" size="icon" aria-label="Editar" title="Editar" onclick={() => onEdit(f)}>
                  <PencilIcon />
                </Button>
                <Button
                  variant="ghost"
                  size="icon"
                  aria-label="Remover"
                  title="Remover"
                  class="hover:text-destructive"
                  onclick={() => (removing = f)}
                >
                  <Trash2Icon />
                </Button>
              </div>
            </Card.Content>
          </Card.Root>
        {/each}
      </div>
    {/if}
  </div>
</div>

<AlertDialog.Root open={removing !== null} onOpenChange={(o) => !o && (removing = null)}>
  <AlertDialog.Content>
    <AlertDialog.Header>
      <AlertDialog.Title>Remover esta pasta?</AlertDialog.Title>
      <AlertDialog.Description>
        Para de sincronizar {removing?.localPath}. Nenhum arquivo é apagado, nem no computador nem no Drive.
      </AlertDialog.Description>
    </AlertDialog.Header>
    <AlertDialog.Footer>
      <AlertDialog.Cancel>Cancelar</AlertDialog.Cancel>
      <AlertDialog.Action onclick={remove}>Remover</AlertDialog.Action>
    </AlertDialog.Footer>
  </AlertDialog.Content>
</AlertDialog.Root>
