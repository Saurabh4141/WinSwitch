import { cn } from "@/lib/utils";

const PALETTE = [
  "bg-indigo-500/20 text-indigo-300",
  "bg-violet-500/20 text-violet-300",
  "bg-sky-500/20 text-sky-300",
  "bg-emerald-500/20 text-emerald-300",
  "bg-amber-500/20 text-amber-300",
  "bg-rose-500/20 text-rose-300",
  "bg-cyan-500/20 text-cyan-300",
  "bg-fuchsia-500/20 text-fuchsia-300",
];

function hueOf(seed: string): number {
  let h = 0;
  for (let i = 0; i < seed.length; i++) h = (h * 31 + seed.charCodeAt(i)) >>> 0;
  return h % PALETTE.length;
}

interface AppAvatarProps {
  seed: string;
  label: string;
  size?: "sm" | "md";
  className?: string;
}

/** A deterministic colored initial derived from the process/window name. */
export function AppAvatar({ seed, label, size = "md", className }: AppAvatarProps) {
  const letter = (label.trim()[0] || "?").toUpperCase();
  return (
    <div
      className={cn(
        "flex shrink-0 items-center justify-center rounded-lg font-semibold",
        size === "sm" ? "h-8 w-8 text-xs" : "h-10 w-10 text-sm",
        PALETTE[hueOf(seed || label)],
        className,
      )}
    >
      {letter}
    </div>
  );
}
