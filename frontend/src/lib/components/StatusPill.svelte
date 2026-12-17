<script lang="ts">
  import { cn } from "$lib/utils";
  import type { Tone } from "$lib/format";

  let { tone, label }: { tone: Tone; label: string } = $props();

  const color: Record<Tone, string> = {
    running: "bg-info",
    queued: "bg-warning",
    ok: "bg-success",
    error: "bg-destructive",
    none: "bg-muted-foreground/50",
  };
</script>

<span class={cn("inline-flex items-center gap-2 whitespace-nowrap", tone === "error" && "text-destructive")}>
  <span class={cn("size-1.5 rounded-full", color[tone], tone === "running" && "animate-pulse")}></span>
  {label}
</span>
