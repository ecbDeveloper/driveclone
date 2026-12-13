<script lang="ts">
  import * as Card from "$lib/components/ui/card";
  import * as Table from "$lib/components/ui/table";
  import * as Select from "$lib/components/ui/select";
  import { Button } from "$lib/components/ui/button";
  import { ScrollArea } from "$lib/components/ui/scroll-area";
  import StatusPill from "$lib/components/StatusPill.svelte";
  import RefreshCwIcon from "@lucide/svelte/icons/refresh-cw";
  import CircleStopIcon from "@lucide/svelte/icons/circle-stop";
  import { toast } from "svelte-sonner";
  import { Action, HistoryAPI, SyncAPI, errorMessage, type Change, type Entry } from "$lib/api";
  import { actionLabel, entryTone, fmtDur, fmtTime, toneLabel } from "$lib/format";
  import { app } from "$lib/state.svelte";

  let filter = $state("0");
  let entries = $state<Entry[]>([]);
  let selected = $state<Entry | null>(null);
  let changes = $state<Change[]>([]);

  let names = $derived(new Map(app.folders.map((s) => [s.folder.id, s.folder.localPath])));
  let filterLabel = $derived(filter === "0" ? "Todas as pastas" : (names.get(Number(filter)) ?? "Todas as pastas"));

  $effect(() => {
    if (filter !== "0" && !names.has(Number(filter))) filter = "0";
  });

  $effect(() => {
    void app.version;
    const folderID = Number(filter);
    HistoryAPI.List(folderID)
      .then((list) => {
        entries = list ?? [];
        if (selected) selected = entries.find((e) => e.id === selected!.id) ?? null;
      })
      .catch((err) => toast.error(errorMessage(err)));
  });

  $effect(() => {
    const id = selected?.id;
    const status = selected?.status;
    void status;
    if (!id) {
      changes = [];
      return;
    }
    HistoryAPI.Changes(id)
      .then((list) => {
        if (selected?.id === id) changes = list ?? [];
      })
      .catch((err) => toast.error(errorMessage(err)));
  });

  function syncNow() {
    const id = Number(filter);
    if (id) SyncAPI.SyncNow(id);
    else SyncAPI.SyncAll();
  }
</script>

<div class="flex h-full min-h-0 flex-col gap-4">
  <div class="flex flex-wrap items-center justify-between gap-3">
    <div class="flex items-center gap-2">
      <span class="text-sm text-muted-foreground">Pasta:</span>
      <Select.Root type="single" bind:value={filter}>
        <Select.Trigger class="w-64"><span class="truncate">{filterLabel}</span></Select.Trigger>
        <Select.Content>
          <Select.Item value="0" label="Todas as pastas" />
          {#each app.folders as s (s.folder.id)}
            <Select.Item value={String(s.folder.id)} label={s.folder.localPath} />
          {/each}
        </Select.Content>
      </Select.Root>
    </div>
    <div class="flex gap-2">
      {#if app.busy}
        <Button variant="outline" onclick={() => SyncAPI.Cancel()}><CircleStopIcon /> Cancelar sincronização</Button>
      {/if}
      <Button disabled={app.folders.length === 0 || !app.connected} onclick={syncNow}>
        <RefreshCwIcon /> Sincronizar agora
      </Button>
    </div>
  </div>

  <div class="grid min-h-0 flex-1 grid-rows-[3fr_2fr] gap-4">
    <Card.Root class="min-h-0 py-0">
      <div class="h-full overflow-auto">
        {#if entries.length === 0}
          <p class="p-6 text-center text-muted-foreground">Nenhuma sincronização registrada.</p>
        {:else}
          <Table.Root>
            <Table.Header class="sticky top-0 bg-card">
              <Table.Row>
                <Table.Head>Pasta</Table.Head>
                <Table.Head>Tipo</Table.Head>
                <Table.Head>Início</Table.Head>
                <Table.Head>Fim</Table.Head>
                <Table.Head>Duração</Table.Head>
                <Table.Head>Status</Table.Head>
                <Table.Head class="text-right">Alterações</Table.Head>
              </Table.Row>
            </Table.Header>
            <Table.Body>
              {#each entries as e (e.id)}
                {@const tone = entryTone(e.status)}
                <Table.Row
                  class="cursor-pointer"
                  data-state={selected?.id === e.id ? "selected" : undefined}
                  onclick={() => (selected = e)}
                >
                  <Table.Cell class="max-w-56 truncate">{names.get(e.folderId) ?? "(pasta removida)"}</Table.Cell>
                  <Table.Cell>{e.manual ? "Manual" : "Automática"}</Table.Cell>
                  <Table.Cell>{fmtTime(e.startedAt)}</Table.Cell>
                  <Table.Cell>{fmtTime(e.finishedAt)}</Table.Cell>
                  <Table.Cell class="tabular-nums">{fmtDur((e.finishedAt || app.now) - e.startedAt)}</Table.Cell>
                  <Table.Cell><StatusPill {tone} label={toneLabel[tone]} /></Table.Cell>
                  <Table.Cell class="text-right tabular-nums">{e.changes}</Table.Cell>
                </Table.Row>
              {/each}
            </Table.Body>
          </Table.Root>
        {/if}
      </div>
    </Card.Root>

    <Card.Root class="min-h-0 gap-3">
      <Card.Header>
        <Card.Title class="text-base">
          {selected ? `Alterações (${changes.length})` : "Selecione uma sincronização para ver o que foi alterado"}
        </Card.Title>
        {#if selected?.error}
          <Card.Description class="text-destructive">{selected.error}</Card.Description>
        {/if}
      </Card.Header>
      <Card.Content class="min-h-0 flex-1">
        <ScrollArea class="h-full">
          {#if selected && changes.length === 0}
            <p class="text-sm text-muted-foreground">Nenhum arquivo alterado.</p>
          {/if}
          <ul class="space-y-1 text-sm">
            {#each changes as c, i (i)}
              <li class="flex gap-3">
                <span
                  class={[
                    "w-44 shrink-0",
                    c.action === Action.Failed ? "text-destructive" : "text-muted-foreground",
                  ]}
                >
                  {actionLabel[c.action] ?? c.action}
                </span>
                <span class="min-w-0 break-all">
                  {c.path}{#if c.action === Action.Failed && c.detail}<span class="text-muted-foreground">
                      — {c.detail}</span
                    >{/if}
                </span>
              </li>
            {/each}
          </ul>
        </ScrollArea>
      </Card.Content>
    </Card.Root>
  </div>
</div>
