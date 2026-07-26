import { useEffect, useState } from "react";
import { Repeat, Timer } from "lucide-react";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Switch } from "@/components/ui/switch";
import { cn } from "@/lib/utils";
import type { Settings, TimeUnit } from "@/types";

const UNITS: TimeUnit[] = ["seconds", "minutes", "hours"];

interface TimerSettingsProps {
  settings: Settings;
  disabled: boolean;
  onIntervalChange: (value: number, unit: TimeUnit) => void;
  onRepeatChange: (repeat: boolean) => void;
}

export function TimerSettings({
  settings,
  disabled,
  onIntervalChange,
  onRepeatChange,
}: TimerSettingsProps) {
  const [value, setValue] = useState(String(settings.switchInterval));

  // Keep the local input in sync when settings load/change externally.
  useEffect(() => {
    setValue(String(settings.switchInterval));
  }, [settings.switchInterval]);

  const commit = (raw: string) => {
    const n = Math.max(1, Math.floor(Number(raw) || 0));
    setValue(String(n));
    onIntervalChange(n, settings.unit as TimeUnit);
  };

  return (
    <Card>
      <CardHeader>
        <CardTitle className="flex items-center gap-2">
          <Timer className="h-4 w-4 text-primary" />
          Switch Every
        </CardTitle>
      </CardHeader>
      <CardContent className="space-y-3">
        <input
          type="number"
          min={1}
          value={value}
          disabled={disabled}
          onChange={(e) => setValue(e.target.value)}
          onBlur={(e) => commit(e.target.value)}
          onKeyDown={(e) => e.key === "Enter" && commit((e.target as HTMLInputElement).value)}
          aria-label="Interval value"
          className="h-11 w-full rounded-md border border-border bg-surface-2 px-3 text-lg font-semibold tabular-nums outline-none focus:border-primary/70 focus:ring-2 focus:ring-primary/30 disabled:opacity-40"
        />
        <div className="grid grid-cols-3 gap-1 rounded-md border border-border bg-surface-2 p-1">
          {UNITS.map((unit) => (
            <button
              key={unit}
              disabled={disabled}
              onClick={() => onIntervalChange(Number(value) || 1, unit)}
              title={`Switch every N ${unit}`}
              className={cn(
                "min-w-0 truncate rounded py-1.5 text-xs font-medium capitalize transition-colors disabled:opacity-40",
                settings.unit === unit
                  ? "bg-primary text-primary-foreground"
                  : "text-muted hover:text-foreground",
              )}
            >
              {unit}
            </button>
          ))}
        </div>

        <div className="flex flex-wrap items-center justify-between gap-2 rounded-md border border-border bg-surface-2 px-3 py-2.5">
          <span className="flex items-center gap-2 text-sm text-muted">
            <Repeat className="h-4 w-4" />
            Repeat playlist
          </span>
          <Switch
            checked={settings.repeat}
            onCheckedChange={onRepeatChange}
            aria-label="Toggle repeat"
            title={
              settings.repeat
                ? "Repeat on — loops back to the first window"
                : "Repeat off — stops after the last window"
            }
          />
        </div>
      </CardContent>
    </Card>
  );
}
