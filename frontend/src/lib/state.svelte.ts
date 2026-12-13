import { Events } from "@wailsio/runtime";
import { toast } from "svelte-sonner";
import {
  AccountAPI,
  SyncAPI,
  SyncUpdate,
  errorMessage,
  type FolderStatus,
  type Quota,
} from "./api";

const unknownQuota: Quota = { total: -1, used: -1, free: -1, trash: -1 };

class AppState {
  folders = $state<FolderStatus[]>([]);
  connected = $state(false);
  connecting = $state(false);
  quota = $state<Quota>(unknownQuota);
  quotaError = $state("");
  quotaLoading = $state(false);
  busy = $state(false);
  now = $state(Date.now());
  // Bumped on every backend update so views can refetch their own data.
  version = $state(0);

  async refresh() {
    try {
      const wasBusy = this.busy;
      const [folders, busy, connected] = await Promise.all([
        SyncAPI.Overview(),
        SyncAPI.Busy(),
        AccountAPI.Connected(),
      ]);
      this.folders = folders ?? [];
      this.busy = busy;
      const connectionChanged = connected !== this.connected;
      this.connected = connected;
      this.version++;
      if (connectionChanged || (wasBusy && !busy)) this.loadQuota();
    } catch (err) {
      toast.error(errorMessage(err));
    }
  }

  async loadQuota() {
    if (!this.connected) {
      this.quota = unknownQuota;
      this.quotaError = "";
      return;
    }
    this.quotaLoading = true;
    try {
      this.quota = await AccountAPI.Quota();
      this.quotaError = "";
    } catch (err) {
      this.quotaError = errorMessage(err);
    } finally {
      this.quotaLoading = false;
    }
  }

  async connect() {
    this.connecting = true;
    try {
      await AccountAPI.Connect();
    } catch (err) {
      toast.error(errorMessage(err));
    } finally {
      this.connecting = false;
      await this.refresh();
    }
  }

  async disconnect() {
    try {
      await AccountAPI.Disconnect();
    } catch (err) {
      toast.error(errorMessage(err));
    }
    await this.refresh();
  }

  start() {
    this.refresh();
    const off = Events.On(SyncUpdate, () => this.refresh());
    let ticks = 0;
    const timer = setInterval(() => {
      this.now = Date.now();
      ticks++;
      if (this.busy || ticks % 30 === 0) this.refresh();
      if (ticks % 600 === 0) this.loadQuota();
    }, 1000);
    return () => {
      off();
      clearInterval(timer);
    };
  }
}

export const app = new AppState();
