<script lang="ts">
  import { resetMode, setMode, userPrefersMode } from "mode-watcher";
  import MonitorIcon from "@lucide/svelte/icons/monitor";
  import SunIcon from "@lucide/svelte/icons/sun";
  import MoonIcon from "@lucide/svelte/icons/moon";
  import * as Select from "$lib/components/ui/select";

  const options = [
    { value: "system", label: "Sistema", icon: MonitorIcon },
    { value: "light", label: "Claro", icon: SunIcon },
    { value: "dark", label: "Escuro", icon: MoonIcon },
  ] as const;

  let cur = $derived(options.find((o) => o.value === userPrefersMode.current) ?? options[0]);

  function pick(v: string) {
    if (v === "system") resetMode();
    else setMode(v as "light" | "dark");
  }
</script>

<Select.Root type="single" bind:value={() => cur.value, pick}>
  <Select.Trigger size="sm" class="border-none bg-transparent text-muted-foreground shadow-none hover:bg-muted hover:text-foreground dark:bg-transparent dark:hover:bg-muted" aria-label="Tema">
    <cur.icon class="size-4" />
    {cur.label}
  </Select.Trigger>
  <Select.Content align="end">
    {#each options as o (o.value)}
      <Select.Item value={o.value} label={o.label}>
        <o.icon class="size-4" />
        {o.label}
      </Select.Item>
    {/each}
  </Select.Content>
</Select.Root>
