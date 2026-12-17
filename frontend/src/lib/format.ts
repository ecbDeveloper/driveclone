import { Action, Direction, FolderState, Status, type FolderStatus } from "./api";

export const directionLabel: Record<string, string> = {
  [Direction.Bidirectional]: "Bidirecional",
  [Direction.Upload]: "Local → Drive",
  [Direction.Download]: "Drive → Local",
};

export const directionHelp: Record<string, string> = {
  [Direction.Bidirectional]:
    "Mudanças dos dois lados são aplicadas no outro, inclusive exclusões.",
  [Direction.Upload]:
    "O Drive vira uma cópia da pasta local: o que só existir lá será removido.",
  [Direction.Download]:
    "A pasta local vira uma cópia do Drive: o que só existir no computador será removido.",
};

/** Headline of the warning box; directions without an entry show no warning. */
export const directionWarning: Record<string, string> = {
  [Direction.Upload]: "Arquivos podem ser apagados no Drive",
  [Direction.Download]: "Arquivos podem ser apagados no computador",
};

export const actionLabel: Record<string, string> = {
  [Action.Uploaded]: "Enviado ao Drive",
  [Action.Downloaded]: "Baixado do Drive",
  [Action.DeletedRemote]: "Removido do Drive",
  [Action.DeletedLocal]: "Removido localmente",
  [Action.RenamedRemote]: "Renomeado no Drive",
  [Action.RenamedLocal]: "Renomeado localmente",
  [Action.Failed]: "Erro",
};

export const intervals = [15, 30, 60, 120, 360, 720, 1440];

export function fmtInterval(min: number): string {
  if (min < 60) return `${min} min`;
  if (min < 1440) return `${min / 60} h`;
  const d = min / 1440;
  return d === 1 ? "1 dia" : `${d} dias`;
}

export function fmtRemote(p: string): string {
  return p ? `Meu Drive / ${p.split("/").join(" / ")}` : "Meu Drive";
}

const timeFmt = new Intl.DateTimeFormat("pt-BR", { hour: "2-digit", minute: "2-digit" });
const dateTimeFmt = new Intl.DateTimeFormat("pt-BR", {
  day: "2-digit",
  month: "2-digit",
  hour: "2-digit",
  minute: "2-digit",
});

export function fmtTime(ms: number): string {
  if (!ms) return "—";
  const d = new Date(ms);
  const today = new Date();
  return d.toDateString() === today.toDateString()
    ? `hoje, ${timeFmt.format(d)}`
    : dateTimeFmt.format(d);
}

export function fmtDur(ms: number): string {
  const s = Math.max(0, Math.round(ms / 1000));
  if (s < 60) return `${s}s`;
  const m = Math.floor(s / 60);
  if (m < 60) return `${m}min ${s % 60}s`;
  return `${Math.floor(m / 60)}h ${m % 60}min`;
}

export function fmtIn(ms: number): string {
  const s = Math.round(ms / 1000);
  if (s <= 0) return "agora";
  if (s < 60) return `em ${s}s`;
  const m = Math.round(s / 60);
  if (m < 60) return `em ${m} min`;
  const h = Math.floor(m / 60);
  return m % 60 ? `em ${h}h ${m % 60}min` : `em ${h}h`;
}

export function fmtBytes(n: number): string {
  if (n < 0) return "—";
  const units = ["B", "KB", "MB", "GB", "TB"];
  let i = 0;
  let v = n;
  while (v >= 1024 && i < units.length - 1) {
    v /= 1024;
    i++;
  }
  return `${v.toLocaleString("pt-BR", { maximumFractionDigits: i ? 1 : 0 })} ${units[i]}`;
}

export type Tone = "running" | "queued" | "ok" | "error" | "none";

export function folderTone(s: FolderStatus): Tone {
  if (s.state === FolderState.FolderRunning) return "running";
  if (s.state === FolderState.FolderQueued) return "queued";
  if (!s.last) return "none";
  if (s.last.status === Status.StatusError) return "error";
  if (s.last.status === Status.StatusRunning) return "running";
  return "ok";
}

export const toneLabel: Record<Tone, string> = {
  running: "Sincronizando…",
  queued: "Na fila",
  ok: "Sincronizado",
  error: "Erro",
  none: "Nunca sincronizado",
};

export function entryTone(status: Status): Tone {
  if (status === Status.StatusRunning) return "running";
  if (status === Status.StatusError) return "error";
  return "ok";
}

export function nextRunText(s: FolderStatus, now: number): string {
  if (s.state === FolderState.FolderRunning) return "—";
  if (s.state === FolderState.FolderQueued) return "na fila";
  if (!s.folder.autoSync || !s.nextRunAt) return "automático desligado";
  return fmtIn(s.nextRunAt - now);
}
