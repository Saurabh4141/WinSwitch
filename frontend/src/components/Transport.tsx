import { Pause, Play, SkipBack, SkipForward, Square } from "lucide-react";
import { Button } from "@/components/ui/button";
import type { SchedulerStatus } from "@/types";

interface TransportProps {
  status: SchedulerStatus;
  canStart: boolean;
  onStart: () => void;
  onPause: () => void;
  onResume: () => void;
  onStop: () => void;
  onNext: () => void;
  onPrevious: () => void;
}

export function Transport({
  status,
  canStart,
  onStart,
  onPause,
  onResume,
  onStop,
  onNext,
  onPrevious,
}: TransportProps) {
  const stopped = status === "stopped";
  const running = status === "running";

  return (
    <div className="flex flex-col gap-2">
      {/* Primary action — always full width */}
      {stopped ? (
        <Button
          variant="success"
          size="lg"
          className="w-full"
          onClick={onStart}
          disabled={!canStart}
          title={canStart ? "Start switching windows" : "Enable at least one playlist item first"}
        >
          <Play className="h-5 w-5" /> Start
        </Button>
      ) : running ? (
        <Button
          variant="secondary"
          size="lg"
          className="w-full"
          onClick={onPause}
          title="Pause the countdown (keeps your place)"
        >
          <Pause className="h-5 w-5" /> Pause
        </Button>
      ) : (
        <Button
          variant="success"
          size="lg"
          className="w-full"
          onClick={onResume}
          title="Resume from where it paused"
        >
          <Play className="h-5 w-5" /> Resume
        </Button>
      )}

      {/* Secondary controls — evenly split, wrap-proof */}
      <div className="grid grid-cols-3 gap-2">
        <Button
          variant="secondary"
          onClick={onPrevious}
          disabled={stopped}
          aria-label="Previous"
          title="Jump to previous window / tab"
        >
          <SkipBack className="h-4 w-4" />
        </Button>
        <Button
          variant="danger"
          onClick={onStop}
          disabled={stopped}
          aria-label="Stop"
          title="Stop switching and reset to the start"
        >
          <Square className="h-4 w-4" />
        </Button>
        <Button
          variant="secondary"
          onClick={onNext}
          disabled={stopped}
          aria-label="Next"
          title="Jump to next window / tab"
        >
          <SkipForward className="h-4 w-4" />
        </Button>
      </div>
    </div>
  );
}
