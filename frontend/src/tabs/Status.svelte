<script lang="ts">
  import * as Card from "$lib/components/ui/card";
  import * as Table from "$lib/components/ui/table";
  import * as AlertDialog from "$lib/components/ui/alert-dialog";
  import { Button } from "$lib/components/ui/button";
  import { Progress } from "$lib/components/ui/progress";
  import StatusPill from "$lib/components/StatusPill.svelte";
  import LogInIcon from "@lucide/svelte/icons/log-in";
  import LogOutIcon from "@lucide/svelte/icons/log-out";
  import RefreshCwIcon from "@lucide/svelte/icons/refresh-cw";
  import LoaderIcon from "@lucide/svelte/icons/loader-circle";
  import FolderPlusIcon from "@lucide/svelte/icons/folder-plus";
  import { app } from "$lib/state.svelte";
  import {
    directionLabel,
    fmtBytes,
    fmtDur,
    fmtRemote,
    fmtTime,
    folderTone,
    nextRunText,
    toneLabel,
  } from "$lib/format";

  let { onAddFolder }: { onAddFolder: () => void } = $props();

  let usedPct = $derived(
    app.quota.total > 0 && app.quota.used >= 0 ? (app.quota.used / app.quota.total) * 100 : 0,
  );
</script>

<div class="flex h-full min-h-0 flex-col gap-4">
  <Card.Root>
    <Card.Header>
      <Card.Title>Conta do Google Drive</Card.Title>
      <Card.Description>
        {#if app.connecting}
          Aguardando autorização no navegador…
        {:else if !app.connected}
          Nenhuma conta conectada
        {:else if app.quotaError}
          Conectado, mas não foi possível ler o espaço: {app.quotaError}
        {:else}
          Conectado
        {/if}
      </Card.Description>
      <Card.Action class="flex gap-2">
        {#if app.connected}
          <Button
            variant="ghost"
            size="icon"
            title="Atualizar espaço"
            aria-label="Atualizar espaço"
            disabled={app.quotaLoading}
            onclick={() => app.loadQuota()}
          >
            <RefreshCwIcon class={app.quotaLoading ? "animate-spin" : ""} />
          </Button>
          <AlertDialog.Root>
            <AlertDialog.Trigger>
              {#snippet child({ props })}
                <Button {...props} variant="outline"><LogOutIcon /> Desconectar</Button>
              {/snippet}
            </AlertDialog.Trigger>
            <AlertDialog.Content>
              <AlertDialog.Header>
                <AlertDialog.Title>Desconectar a conta?</AlertDialog.Title>
                <AlertDialog.Description>
                  As sincronizações automáticas param até você conectar de novo.
                </AlertDialog.Description>
              </AlertDialog.Header>
              <AlertDialog.Footer>
                <AlertDialog.Cancel>Cancelar</AlertDialog.Cancel>
                <AlertDialog.Action onclick={() => app.disconnect()}>Desconectar</AlertDialog.Action>
              </AlertDialog.Footer>
            </AlertDialog.Content>
          </AlertDialog.Root>
        {:else}
          <Button disabled={app.connecting} onclick={() => app.connect()}>
            {#if app.connecting}<LoaderIcon class="animate-spin" />{:else}<LogInIcon />{/if}
            Conectar Google Drive
          </Button>
        {/if}
      </Card.Action>
    </Card.Header>
    {#if app.connected && !app.quotaError}
      <Card.Content class="space-y-2">
        <Progress value={usedPct} />
        <div class="grid grid-cols-2 gap-x-6 gap-y-1 text-sm text-muted-foreground sm:grid-cols-4">
          <span>Usado: <b class="text-foreground">{fmtBytes(app.quota.used)}</b></span>
          <span>Disponível: <b class="text-foreground">{fmtBytes(app.quota.free)}</b></span>
          <span>
            Cota:
            <b class="text-foreground">{app.quota.total < 0 ? "ilimitada" : fmtBytes(app.quota.total)}</b>
          </span>
          <span>Lixeira: <b class="text-foreground">{fmtBytes(app.quota.trash)}</b></span>
        </div>
      </Card.Content>
    {/if}
  </Card.Root>

  <Card.Root class="min-h-0 flex-1">
    <Card.Header>
      <Card.Title>Pastas sincronizadas</Card.Title>
    </Card.Header>
    <Card.Content class="min-h-0 flex-1 overflow-auto">
      {#if app.folders.length === 0}
        <div class="flex h-full flex-col items-center justify-center gap-3 py-10 text-center">
          <p class="text-muted-foreground">Nenhuma pasta configurada ainda.</p>
          <Button variant="outline" onclick={onAddFolder}><FolderPlusIcon /> Adicionar pasta</Button>
        </div>
      {:else}
        <Table.Root>
          <Table.Header>
            <Table.Row>
              <Table.Head>Pasta local</Table.Head>
              <Table.Head>Pasta no Drive</Table.Head>
              <Table.Head>Direção</Table.Head>
              <Table.Head>Status</Table.Head>
              <Table.Head>Última</Table.Head>
              <Table.Head>Duração</Table.Head>
              <Table.Head>Próxima</Table.Head>
            </Table.Row>
          </Table.Header>
          <Table.Body>
            {#each app.folders as s (s.folder.id)}
              {@const tone = folderTone(s)}
              <Table.Row>
                <Table.Cell class="max-w-56 truncate" title={s.folder.localPath}>{s.folder.localPath}</Table.Cell>
                <Table.Cell class="max-w-48 truncate">{fmtRemote(s.folder.remotePath)}</Table.Cell>
                <Table.Cell>{directionLabel[s.folder.direction]}</Table.Cell>
                <Table.Cell title={tone === "error" ? s.last?.error : undefined}>
                  <StatusPill {tone} label={toneLabel[tone]} />
                </Table.Cell>
                <Table.Cell>{s.last ? fmtTime(s.last.finishedAt || s.last.startedAt) : "—"}</Table.Cell>
                <Table.Cell class="tabular-nums">
                  {s.last ? fmtDur((s.last.finishedAt || app.now) - s.last.startedAt) : "—"}
                </Table.Cell>
                <Table.Cell>{nextRunText(s, app.now)}</Table.Cell>
              </Table.Row>
            {/each}
          </Table.Body>
        </Table.Root>
      {/if}
    </Card.Content>
  </Card.Root>
</div>
