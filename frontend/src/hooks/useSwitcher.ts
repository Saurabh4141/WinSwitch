import { useCallback, useEffect, useState } from "react";
import { models, scheduler } from "../../wailsjs/go/models";
import { api, onSchedulerUpdate } from "@/services/api";
import type { Settings, Snapshot, TimeUnit, Window } from "@/types";

const EMPTY_SETTINGS: Settings = models.Settings.createFrom({
  switchInterval: 15,
  unit: "seconds",
  repeat: true,
  playlist: [],
});

const STOPPED_SNAPSHOT: Snapshot = scheduler.Snapshot.createFrom({
  status: "stopped",
  currentIndex: 0,
  remainingSeconds: 0,
  intervalSeconds: 0,
  repeat: true,
  playlistLength: 0,
});

export function useSwitcher() {
  const [settings, setSettings] = useState<Settings>(EMPTY_SETTINGS);
  const [windows, setWindows] = useState<Window[]>([]);
  const [snapshot, setSnapshot] = useState<Snapshot>(STOPPED_SNAPSHOT);
  const [refreshing, setRefreshing] = useState(false);

  const reloadSettings = useCallback(async () => {
    setSettings(await api.getSettings());
  }, []);

  const refreshWindows = useCallback(async () => {
    setRefreshing(true);
    try {
      setWindows(await api.listWindows());
    } finally {
      setRefreshing(false);
    }
  }, []);

  // Initial load + live snapshot subscription.
  useEffect(() => {
    void reloadSettings();
    void refreshWindows();
    void api.getState().then(setSnapshot);
    const off = onSchedulerUpdate(setSnapshot);
    return off;
  }, [reloadSettings, refreshWindows]);

  // Auto-refresh the detected-windows list on a gentle interval.
  useEffect(() => {
    const id = window.setInterval(() => void refreshWindows(), 4000);
    return () => window.clearInterval(id);
  }, [refreshWindows]);

  // --- Settings actions ---------------------------------------------------
  const setInterval = useCallback(
    async (value: number, unit: TimeUnit) => {
      await api.setInterval(value, unit);
      await reloadSettings();
    },
    [reloadSettings],
  );

  const setRepeat = useCallback(
    async (repeat: boolean) => {
      await api.setRepeat(repeat);
      await reloadSettings();
    },
    [reloadSettings],
  );

  // --- Playlist actions ---------------------------------------------------
  const addToPlaylist = useCallback(
    async (w: Window) => {
      await api.addToPlaylist(w);
      await reloadSettings();
    },
    [reloadSettings],
  );

  const removeFromPlaylist = useCallback(
    async (index: number) => {
      await api.removeFromPlaylist(index);
      await reloadSettings();
    },
    [reloadSettings],
  );

  const movePlaylistItem = useCallback(
    async (from: number, to: number) => {
      await api.movePlaylistItem(from, to);
      await reloadSettings();
    },
    [reloadSettings],
  );

  const toggleEnabled = useCallback(
    async (index: number, enabled: boolean) => {
      await api.setPlaylistItemEnabled(index, enabled);
      await reloadSettings();
    },
    [reloadSettings],
  );

  const setTabs = useCallback(
    async (
      index: number,
      switchTabs: boolean,
      tabCount: number,
      tabShortcut: string,
    ) => {
      await api.setPlaylistItemTabs(index, switchTabs, tabCount, tabShortcut);
      await reloadSettings();
    },
    [reloadSettings],
  );

  const clearPlaylist = useCallback(async () => {
    await api.clearPlaylist();
    await reloadSettings();
  }, [reloadSettings]);

  // --- Transport ----------------------------------------------------------
  const start = useCallback(() => api.start(), []);
  const pause = useCallback(() => api.pause(), []);
  const resume = useCallback(() => api.resume(), []);
  const stop = useCallback(() => api.stop(), []);
  const next = useCallback(() => api.next(), []);
  const previous = useCallback(() => api.previous(), []);

  return {
    settings,
    windows,
    snapshot,
    refreshing,
    refreshWindows,
    setInterval,
    setRepeat,
    addToPlaylist,
    removeFromPlaylist,
    movePlaylistItem,
    toggleEnabled,
    setTabs,
    clearPlaylist,
    start,
    pause,
    resume,
    stop,
    next,
    previous,
  };
}
