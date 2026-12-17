<script lang="ts">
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
  import { FolderState } from "$lib/api";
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

  // "used" is only this account's Drive files; total - free is what the whole plan
  // uses (every family member, Gmail and Photos included).
  let planUsed = $derived(app.quota.total > 0 && app.quota.free >= 0 ? app.quota.total - app.quota.free : -1);
  let usedPct = $derived(planUsed >= 0 ? (planUsed / app.quota.total) * 100 : 0);
</script>

<div class="flex h-full min-h-0 flex-col gap-8">
  <section class="space-y-3">
    <div class="flex items-start justify-between gap-4">
      <div>
        <h2 class="text-sm font-medium">Google Drive</h2>
        <p class="text-sm text-muted-foreground">
          {#if app.connecting}
            Aguardando autorização no navegador…
          {:else if !app.connected}
            Nenhuma conta conectada
          {:else if app.quotaError}
            Conectado, mas não foi possível ler o espaço: {app.quotaError}
          {:else if app.quota.total < 0}
            Você usa {fmtBytes(app.quota.used)} no Drive<span class="px-2.5">·</span>cota ilimitada
          {:else}
            <span
              title={`Plano: ${fmtBytes(planUsed)} usados · ${fmtBytes(app.quota.trash)} na lixeira`}
            >
              Você usa {fmtBytes(app.quota.used)} no Drive<span class="px-2.5">·</span>{fmtBytes(
                app.quota.free,
              )} livres de {fmtBytes(app.quota.total)}
            </span>
          {/if}
        </p>
      </div>
      <div class="flex shrink-0 items-center gap-1">
        {#if app.connected}
          <Button
            variant="ghost"
            size="icon-sm"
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
                <Button {...props} size="sm" variant="outline"><LogOutIcon /> Desconectar</Button>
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
          <Button size="sm" disabled={app.connecting} onclick={() => app.connect()}>
            {#if app.connecting}<LoaderIcon class="animate-spin" />{:else}<LogInIcon />{/if}
            Conectar Google Drive
          </Button>
        {/if}
      </div>
    </div>
    {#if app.connected && !app.quotaError && app.quota.total > 0}
      <Progress value={usedPct} class="h-1" />
    {/if}
  </section>

  <section class="flex min-h-0 flex-1 flex-col gap-3">
    <h2 class="text-sm font-medium">Pastas sincronizadas</h2>
    <div class="min-h-0 flex-1 overflow-auto [scrollbar-gutter:stable]">
      {#if app.folders.length === 0}
        <div class="flex flex-col items-start gap-3 border-y py-6">
          <p class="text-sm text-muted-foreground">Nenhuma pasta configurada ainda.</p>
          <Button size="sm" variant="outline" onclick={onAddFolder}><FolderPlusIcon /> Adicionar pasta</Button>
        </div>
      {:else}
        <Table.Root>
          <Table.Header>
            <Table.Row>
              <Table.Head>Pasta local</Table.Head>
              <Table.Head>Pasta no Drive</Table.Head>
              <Table.Head>Direção</Table.Head>
              <Table.Head>Status</Table.Head>
              <Table.Head>Última sincronização</Table.Head>
              <Table.Head>Próxima</Table.Head>
            </Table.Row>
          </Table.Header>
          <Table.Body>
            {#each app.folders as s (s.folder.id)}
              {@const tone = folderTone(s)}
              {@const slowFirst = s.firstSync && s.state === FolderState.FolderRunning}
              <Table.Row class={slowFirst ? "border-b-0" : ""}>
                <Table.Cell class="max-w-56 truncate" title={s.folder.localPath}>{s.folder.localPath}</Table.Cell>
                <Table.Cell class="max-w-48 truncate">{fmtRemote(s.folder.remotePath)}</Table.Cell>
                <Table.Cell>{directionLabel[s.folder.direction]}</Table.Cell>
                <Table.Cell title={tone === "error" ? s.last?.error : undefined}>
                  <StatusPill {tone} label={toneLabel[tone]} />
                </Table.Cell>
                <Table.Cell class="tabular-nums">
                  {#if s.last}
                    {fmtTime(s.last.finishedAt || s.last.startedAt)}<span class="px-2.5">·</span>{fmtDur(
                      (s.last.finishedAt || app.now) - s.last.startedAt,
                    )}
                  {:else}
                    —
                  {/if}
                </Table.Cell>
                <Table.Cell>{nextRunText(s, app.now)}</Table.Cell>
              </Table.Row>
              {#if slowFirst}
                <Table.Row class="hover:bg-transparent">
                  <Table.Cell colspan={6} class="pt-0 text-xs text-muted-foreground">
                    Primeira sincronização: pode demorar, dependendo do tamanho da pasta.
                  </Table.Cell>
                </Table.Row>
              {/if}
            {/each}
          </Table.Body>
        </Table.Root>
      {/if}
    </div>
  </section>
</div>
