import {
  ChevronDown,
  ChevronUp,
  Layers,
  ListMusic,
  Minus,
  Plus,
  Trash2,
  X,
} from "lucide-react";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Button } from "@/components/ui/button";
import { Switch } from "@/components/ui/switch";
import { AppAvatar } from "@/components/AppAvatar";
import { identityOf } from "@/components/DetectedWindows";
import { cn } from "@/lib/utils";
import type { PlaylistItem } from "@/types";

interface PlaylistProps {
  items: PlaylistItem[];
  currentIdentity: string | null;
  currentTab: number;
  onMove: (from: number, to: number) => void;
  onRemove: (index: number) => void;
  onToggle: (index: number, enabled: boolean) => void;
  onSetTabs: (
    index: number,
    switchTabs: boolean,
    tabCount: number,
    tabShortcut: string,
  ) => void;
  onClear: () => void;
}

export function Playlist({
  items,
  currentIdentity,
  currentTab,
  onMove,
  onRemove,
  onToggle,
  onSetTabs,
  onClear,
}: PlaylistProps) {
  return (
    <Card className="min-h-0 flex-1">
      <CardHeader>
        <CardTitle className="flex items-center gap-2">
          <ListMusic className="h-4 w-4 text-primary" />
          Playlist
          <span className="rounded-full bg-elevated px-2 py-0.5 text-xs font-normal text-muted">
            {items.length}
          </span>
        </CardTitle>
        {items.length > 0 && (
          <Button
            variant="ghost"
            size="sm"
            onClick={onClear}
            title="Remove all windows from the playlist"
            className="text-muted"
          >
            <Trash2 className="h-3.5 w-3.5" /> Clear
          </Button>
        )}
      </CardHeader>

      <CardContent className="min-h-0 flex-1 overflow-y-auto">
        {items.length === 0 ? (
          <div className="flex h-full min-h-[160px] flex-col items-center justify-center gap-1 text-center">
            <p className="text-sm text-muted-foreground">Your playlist is empty.</p>
            <p className="text-xs text-muted-foreground/70">
              Add windows from the list to start switching.
            </p>
          </div>
        ) : (
          <ul className="space-y-2">
            {items.map((item, index) => {
              const isCurrent = currentIdentity === identityOf(item);
              const count = item.tabCount || 3;
              return (
                <li
                  key={`${item.title}-${item.processName}-${index}`}
                  className={cn(
                    "rounded-lg border transition-colors animate-fade-in",
                    isCurrent
                      ? "border-primary/60 bg-primary/10 shadow-[0_0_0_1px_rgba(99,102,241,0.25)]"
                      : "border-border bg-surface-2/60",
                    !item.enabled && "opacity-50",
                  )}
                >
                  <div className="flex items-center gap-2 px-2 py-2">
                    <span className="w-5 shrink-0 text-center text-xs font-semibold tabular-nums text-muted-foreground">
                      {index + 1}
                    </span>
                    <AppAvatar seed={item.processName} label={item.title} size="sm" />
                    <div className="min-w-0 flex-1">
                      <p className="flex items-center gap-1.5 truncate text-sm font-medium text-foreground">
                        <span className="truncate">{item.title}</span>
                        {isCurrent && currentTab > 0 && (
                          <span className="shrink-0 rounded bg-primary/20 px-1.5 py-0.5 text-[10px] font-semibold text-primary">
                            tab {currentTab}
                          </span>
                        )}
                      </p>
                      <p className="truncate text-xs text-muted-foreground">
                        {item.processName || "unknown"}
                      </p>
                    </div>

                    {/* Tab-switch toggle */}
                    <button
                      onClick={() =>
                        onSetTabs(index, !item.switchTabs, count, item.tabShortcut)
                      }
                      aria-label="Toggle tab switching"
                      title={
                        item.switchTabs
                          ? "Tab cycling ON — also switches this app's tabs"
                          : "Turn on tab cycling for this app"
                      }
                      className={cn(
                        "flex h-7 items-center gap-1 rounded-md border px-2 text-[11px] font-medium transition-colors",
                        item.switchTabs
                          ? "border-accent/50 bg-accent/15 text-accent"
                          : "border-border text-muted-foreground hover:text-foreground",
                      )}
                    >
                      <Layers className="h-3.5 w-3.5" />
                      Tabs
                    </button>

                    <div className="flex flex-col">
                      <button
                        onClick={() => onMove(index, index - 1)}
                        disabled={index === 0}
                        aria-label="Move up"
                        title="Move up (earlier in rotation)"
                        className="text-muted-foreground hover:text-foreground disabled:opacity-30"
                      >
                        <ChevronUp className="h-4 w-4" />
                      </button>
                      <button
                        onClick={() => onMove(index, index + 1)}
                        disabled={index === items.length - 1}
                        aria-label="Move down"
                        title="Move down (later in rotation)"
                        className="text-muted-foreground hover:text-foreground disabled:opacity-30"
                      >
                        <ChevronDown className="h-4 w-4" />
                      </button>
                    </div>

                    <Switch
                      checked={item.enabled}
                      onCheckedChange={(v) => onToggle(index, v)}
                      aria-label="Enable in rotation"
                      title={
                        item.enabled
                          ? "Included in rotation — click to skip"
                          : "Skipped — click to include in rotation"
                      }
                    />

                    <button
                      onClick={() => onRemove(index)}
                      aria-label="Remove"
                      title="Remove from playlist"
                      className="text-muted-foreground hover:text-danger"
                    >
                      <X className="h-4 w-4" />
                    </button>
                  </div>

                  {/* Tab-switching detail row */}
                  {item.switchTabs && (
                    <div className="flex items-center gap-3 border-t border-border/60 px-3 py-2 pl-9 text-xs animate-fade-in">
                      <span className="text-muted-foreground">Cycle</span>
                      <div className="flex items-center rounded-md border border-border bg-surface">
                        <button
                          onClick={() =>
                            onSetTabs(index, true, Math.max(1, count - 1), item.tabShortcut)
                          }
                          className="px-1.5 py-1 text-muted-foreground hover:text-foreground"
                          aria-label="Fewer tabs"
                          title="One fewer tab"
                        >
                          <Minus className="h-3 w-3" />
                        </button>
                        <span className="w-6 text-center font-semibold tabular-nums">
                          {count}
                        </span>
                        <button
                          onClick={() =>
                            onSetTabs(index, true, count + 1, item.tabShortcut)
                          }
                          className="px-1.5 py-1 text-muted-foreground hover:text-foreground"
                          aria-label="More tabs"
                          title="One more tab"
                        >
                          <Plus className="h-3 w-3" />
                        </button>
                      </div>
                      <span className="text-muted-foreground">tabs max (stops early if fewer)</span>
                    </div>
                  )}
                </li>
              );
            })}
          </ul>
        )}
      </CardContent>
    </Card>
  );
}
