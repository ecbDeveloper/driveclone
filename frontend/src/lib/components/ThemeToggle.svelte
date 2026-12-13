<script lang="ts">
  import { resetMode, setMode, userPrefersMode } from "mode-watcher";
  import MonitorIcon from "@lucide/svelte/icons/monitor";
  import SunIcon from "@lucide/svelte/icons/sun";
  import MoonIcon from "@lucide/svelte/icons/moon";
  import { cn } from "$lib/utils";

  const options = [
    { value: "system", label: "Tema do sistema", icon: MonitorIcon, pick: resetMode },
    { value: "light", label: "Tema claro", icon: SunIcon, pick: () => setMode("light") },
    { value: "dark", label: "Tema escuro", icon: MoonIcon, pick: () => setMode("dark") },
  ] as const;
</script>

<div class="inline-flex items-center rounded-md border bg-muted p-0.5" role="radiogroup" aria-label="Tema">
  {#each options as o (o.value)}
    <button
      type="button"
      role="radio"
      aria-checked={userPrefersMode.current === o.value}
      title={o.label}
      aria-label={o.label}
      onclick={o.pick}
      class={cn(
        "inline-flex size-7 items-center justify-center rounded-[5px] text-muted-foreground transition-colors hover:text-foreground",
        userPrefersMode.current === o.value && "bg-background text-foreground shadow-sm",
      )}
    >
      <o.icon class="size-4" />
    </button>
  {/each}
</div>
