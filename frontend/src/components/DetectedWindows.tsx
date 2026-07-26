import { useMemo, useState } from "react";
import { Check, Plus, RotateCw, Search } from "lucide-react";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Button } from "@/components/ui/button";
import { AppAvatar } from "@/components/AppAvatar";
import { cn, softwareName } from "@/lib/utils";
import type { Window } from "@/types";

export function identityOf(w: { title: string; processName: string }): string {
  return `${w.title.toLowerCase()}::${w.processName.toLowerCase()}`;
}

interface DetectedWindowsProps {
  windows: Window[];
  playlistIdentities: Set<string>;
  refreshing: boolean;
  onRefresh: () => void;
  onAdd: (w: Window) => void;
}

export function DetectedWindows({
  windows,
  playlistIdentities,
  refreshing,
  onRefresh,
  onAdd,
}: DetectedWindowsProps) {
  const [query, setQuery] = useState("");

  const filtered = useMemo(() => {
    const q = query.trim().toLowerCase();
    if (!q) return windows;
    return windows.filter(
      (w) =>
        w.title.toLowerCase().includes(q) ||
        w.processName.toLowerCase().includes(q),
    );
  }, [windows, query]);

  return (
    <Card className="min-h-0 flex-1">
      <CardHeader>
        <CardTitle className="flex items-center gap-2">
          Detected Windows
          <span className="rounded-full bg-elevated px-2 py-0.5 text-xs font-normal text-muted">
            {windows.length}
          </span>
        </CardTitle>
        <Button
          variant="ghost"
          size="icon"
          onClick={onRefresh}
          aria-label="Refresh windows"
          title="Refresh the detected windows list"
        >
          <RotateCw className={cn("h-4 w-4", refreshing && "animate-spin")} />
        </Button>
      </CardHeader>

      <div className="px-5 pt-4">
        <div className="flex items-center gap-2 rounded-md border border-border bg-surface-2 px-3">
          <Search className="h-4 w-4 text-muted-foreground" />
          <input
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            placeholder="Search windows…"
            className="h-9 flex-1 bg-transparent text-sm outline-none placeholder:text-muted-foreground"
          />
        </div>
      </div>

      <CardContent className="min-h-0 flex-1 overflow-y-auto pt-3">
        {filtered.length === 0 ? (
          <p className="py-10 text-center text-sm text-muted-foreground">
            {windows.length === 0 ? "No windows detected." : "No matches."}
          </p>
        ) : (
          <ul className="space-y-1.5">
            {filtered.map((w) => {
              const added = playlistIdentities.has(identityOf(w));
              return (
                <li
                  key={`${w.handle}-${w.title}`}
                  className="group flex items-center gap-3 rounded-lg border border-transparent px-2 py-2 transition-colors hover:border-border hover:bg-elevated animate-fade-in"
                >
                  <AppAvatar seed={w.processName} label={softwareName(w.processName)} />
                  <div className="min-w-0 flex-1">
                    <p className="truncate text-sm font-medium capitalize text-foreground">
                      {softwareName(w.processName)}
                    </p>
                    <p className="truncate text-xs text-muted-foreground" title={w.title}>
                      {w.title}
                    </p>
                  </div>
                  <Button
                    variant={added ? "ghost" : "secondary"}
                    size="sm"
                    disabled={added}
                    onClick={() => onAdd(w)}
                    title={added ? "Already in playlist" : "Add to playlist"}
                    className="shrink-0"
                  >
                    {added ? (
                      <>
                        <Check className="h-3.5 w-3.5" /> Added
                      </>
                    ) : (
                      <>
                        <Plus className="h-3.5 w-3.5" /> Add
                      </>
                    )}
                  </Button>
                </li>
              );
            })}
          </ul>
        )}
      </CardContent>
    </Card>
  );
}
