// Thin typed wrapper over the generated Wails bindings so components never
// import from the wailsjs folder directly.
import * as App from "../../wailsjs/go/main/App";
import { EventsOn } from "../../wailsjs/runtime/runtime";
import type { Snapshot, TimeUnit, Window } from "../types";

export const SCHEDULER_EVENT = "scheduler:update";

export const api = {
  listWindows: () => App.ListWindows(),
  getSettings: () => App.GetSettings(),
  getState: () => App.GetState(),

  setInterval: (value: number, unit: TimeUnit) => App.SetInterval(value, unit),
  setRepeat: (repeat: boolean) => App.SetRepeat(repeat),

  addToPlaylist: (w: Window) => App.AddToPlaylist(w),
  removeFromPlaylist: (index: number) => App.RemoveFromPlaylist(index),
  movePlaylistItem: (from: number, to: number) => App.MovePlaylistItem(from, to),
  setPlaylistItemEnabled: (index: number, enabled: boolean) =>
    App.SetPlaylistItemEnabled(index, enabled),
  setPlaylistItemTabs: (
    index: number,
    switchTabs: boolean,
    tabCount: number,
    tabShortcut: string,
  ) => App.SetPlaylistItemTabs(index, switchTabs, tabCount, tabShortcut),
  clearPlaylist: () => App.ClearPlaylist(),

  start: () => App.Start(),
  pause: () => App.Pause(),
  resume: () => App.Resume(),
  stop: () => App.Stop(),
  next: () => App.Next(),
  previous: () => App.Previous(),
};

/** Subscribe to scheduler snapshot pushes. Returns an unsubscribe fn. */
export function onSchedulerUpdate(cb: (snap: Snapshot) => void): () => void {
  return EventsOn(SCHEDULER_EVENT, cb);
}
