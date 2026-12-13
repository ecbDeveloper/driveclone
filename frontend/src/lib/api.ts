export {
  AccountAPI,
  FoldersAPI,
  HistoryAPI,
  SyncAPI,
  FolderState,
} from "../../bindings/github.com/ecbDeveloper/driveclone/internal/infra/ui/index.js";
export type {
  Change,
  Entry,
  Folder,
  FolderStatus,
  Quota,
} from "../../bindings/github.com/ecbDeveloper/driveclone/internal/infra/ui/index.js";
export { Direction } from "../../bindings/github.com/ecbDeveloper/driveclone/internal/folder/models.js";
export { Action, Status } from "../../bindings/github.com/ecbDeveloper/driveclone/internal/synchistory/models.js";
export { SyncUpdate } from "../../bindings/events/index.js";

export function errorMessage(err: unknown): string {
  if (err instanceof Error) return err.message;
  return String(err);
}
