import { Card } from "@/components/ui/card";
import { formatDuration } from "@/lib/utils";
import { cn } from "@/lib/utils";
import type { Snapshot } from "@/types";

const RADIUS = 78;
const CIRCUMFERENCE = 2 * Math.PI * RADIUS;

const STATUS_LABEL: Record<string, string> = {
  running: "Running",
  paused: "Paused",
  stopped: "Stopped",
};

const STATUS_TONE: Record<string, string> = {
  running: "text-success",
  paused: "text-warning",
  stopped: "text-muted-foreground",
};

export function NowPlaying({ snapshot }: { snapshot: Snapshot }) {
  const {
    status,
    current,
    next,
    remainingSeconds,
    intervalSeconds,
    currentTab,
  } = snapshot;
  const active = status !== "stopped";
  const progress =
    intervalSeconds > 0 ? Math.min(1, remainingSeconds / intervalSeconds) : 0;
  const dash = CIRCUMFERENCE * (1 - progress);

  return (
    <Card className="items-center p-5">
      <div className="relative mx-auto flex aspect-square w-full max-w-[190px] items-center justify-center">
        <svg className="absolute inset-0 h-full w-full -rotate-90" viewBox="0 0 200 200">
          <circle
            cx="100"
            cy="100"
            r={RADIUS}
            fill="none"
            stroke="var(--color-border)"
            strokeWidth="10"
          />
          <circle
            cx="100"
            cy="100"
            r={RADIUS}
            fill="none"
            stroke={status === "paused" ? "var(--color-warning)" : "var(--color-primary)"}
            strokeWidth="10"
            strokeLinecap="round"
            strokeDasharray={CIRCUMFERENCE}
            strokeDashoffset={active ? dash : CIRCUMFERENCE}
            style={{ transition: "stroke-dashoffset 0.9s linear, stroke 0.3s" }}
          />
        </svg>
        <div className="flex flex-col items-center">
          <span className="text-5xl font-bold tabular-nums tracking-tight">
            {active ? formatDuration(remainingSeconds) : "—"}
          </span>
          <span className={cn("mt-1 text-xs font-semibold uppercase tracking-widest", STATUS_TONE[status])}>
            {STATUS_LABEL[status] ?? status}
          </span>
        </div>
      </div>

      <div className="mt-6 w-full space-y-3">
        <Field
          label="Current"
          value={active ? current?.title : undefined}
          badge={active && currentTab > 0 ? `tab ${currentTab}` : undefined}
          highlight
        />
        <Field label="Next" value={active ? next?.title : undefined} />
      </div>
    </Card>
  );
}

function Field({
  label,
  value,
  badge,
  highlight,
}: {
  label: string;
  value?: string;
  badge?: string;
  highlight?: boolean;
}) {
  return (
    <div className="flex flex-col gap-0.5">
      <span className="flex items-center gap-2 text-[11px] font-semibold uppercase tracking-widest text-muted-foreground">
        {label}
        {badge && (
          <span className="rounded bg-accent/20 px-1.5 py-0.5 text-[10px] font-semibold normal-case tracking-normal text-accent">
            {badge}
          </span>
        )}
      </span>
      <span
        className={cn(
          "truncate text-sm",
          highlight ? "font-semibold text-foreground" : "text-muted",
          !value && "text-muted-foreground/60 italic font-normal",
        )}
      >
        {value || "—"}
      </span>
    </div>
  );
}
