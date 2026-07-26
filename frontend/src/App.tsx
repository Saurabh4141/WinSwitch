import { useEffect, useMemo, useState } from "react";
import { MonitorPlay, TriangleAlert } from "lucide-react";
import { useSwitcher } from "@/hooks/useSwitcher";
import { identityOf } from "@/components/DetectedWindows";
import { DetectedWindows } from "@/components/DetectedWindows";
import { TimerSettings } from "@/components/TimerSettings";
import { Playlist } from "@/components/Playlist";
import { NowPlaying } from "@/components/NowPlaying";
import { Transport } from "@/components/Transport";
import type { SchedulerStatus } from "@/types";

function App() {
  const s = useSwitcher();
  const [warning, setWarning] = useState<string | null>(null);

  const status = s.snapshot.status as SchedulerStatus;
  const active = status !== "stopped";

  const playlistIdentities = useMemo(
    () => new Set(s.settings.playlist.map(identityOf)),
    [s.settings.playlist],
  );

  const currentIdentity = s.snapshot.current
    ? identityOf(s.snapshot.current)
    : null;

  const canStart = s.settings.playlist.some((it) => it.enabled);

  useEffect(() => {
    if (!warning) return;
    const id = window.setTimeout(() => setWarning(null), 4000);
    return () => window.clearTimeout(id);
  }, [warning]);

  const handleStart = async () => {
    const ok = await s.start();
    if (!ok) {
      setWarning(
        "Nothing to switch — enable at least one playlist item whose window is currently open.",
      );
    }
  };

  return (
    <div className="flex h-screen flex-col overflow-hidden">
      {/* Header */}
      <header className="flex items-center gap-3 border-b border-border/70 px-6 py-3.5">
        <div className="flex h-9 w-9 items-center justify-center rounded-lg bg-primary/15 text-primary">
          <MonitorPlay className="h-5 w-5" />
        </div>
        <div>
          <h1 className="text-sm font-semibold leading-tight">WinSwitch</h1>
          <p className="text-xs text-muted-foreground">Automated Alt+Tab for your workflow</p>
        </div>
        <div className="ml-auto flex items-center gap-2">
          <span
            className={
              "h-2 w-2 rounded-full " +
              (status === "running"
                ? "bg-success animate-pulse"
                : status === "paused"
                  ? "bg-warning"
                  : "bg-muted-foreground/50")
            }
          />
          <span className="text-xs font-medium capitalize text-muted">{status}</span>
        </div>
      </header>

      {warning && (
        <div className="flex items-center gap-2 border-b border-warning/30 bg-warning/10 px-6 py-2 text-xs text-warning animate-fade-in">
          <TriangleAlert className="h-4 w-4 shrink-0" />
          {warning}
        </div>
      )}

      {/* Body: three fluid columns — playlist (col 2) absorbs extra width,
          the controls column (col 3) stays capped, everything truncates. */}
      <main className="grid min-h-0 flex-1 grid-cols-[minmax(210px,1fr)_minmax(320px,2.2fr)_minmax(230px,290px)] gap-4 p-4">
        {/* Left: timer + detected windows */}
        <div className="flex min-h-0 min-w-0 flex-col gap-4">
          <TimerSettings
            settings={s.settings}
            disabled={active}
            onIntervalChange={s.setInterval}
            onRepeatChange={s.setRepeat}
          />
          <DetectedWindows
            windows={s.windows}
            playlistIdentities={playlistIdentities}
            refreshing={s.refreshing}
            onRefresh={s.refreshWindows}
            onAdd={s.addToPlaylist}
          />
        </div>

        {/* Center: playlist */}
        <div className="flex min-h-0 min-w-0 flex-col">
          <Playlist
            items={s.settings.playlist}
            currentIdentity={currentIdentity}
            currentTab={s.snapshot.currentTab}
            onMove={s.movePlaylistItem}
            onRemove={s.removeFromPlaylist}
            onToggle={s.toggleEnabled}
            onSetTabs={s.setTabs}
            onClear={s.clearPlaylist}
          />
        </div>

        {/* Right: now playing + transport */}
        <div className="flex min-h-0 min-w-0 flex-col gap-4">
          <NowPlaying snapshot={s.snapshot} />
          <div className="mt-auto rounded-xl border border-border bg-surface/80 p-4 shadow-xl shadow-black/20">
            <Transport
              status={status}
              canStart={canStart}
              onStart={handleStart}
              onPause={s.pause}
              onResume={s.resume}
              onStop={s.stop}
              onNext={s.next}
              onPrevious={s.previous}
            />
          </div>
        </div>
      </main>
    </div>
  );
}

export default App;
