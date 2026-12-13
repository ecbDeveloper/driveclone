<script lang="ts">
  import { cn } from "$lib/utils";
  import type { Tone } from "$lib/format";

  let { tone, label }: { tone: Tone; label: string } = $props();

  const color: Record<Tone, string> = {
    running: "text-info",
    queued: "text-warning",
    ok: "text-success",
    error: "text-destructive",
    none: "text-muted-foreground",
  };
</script>

<span class={cn("inline-flex items-center gap-1.5 font-medium whitespace-nowrap", color[tone])}>
  <span class={cn("size-2 rounded-full bg-current", tone === "running" && "animate-pulse")}></span>
  {label}
</span>
