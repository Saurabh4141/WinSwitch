import { models, scheduler } from "../../wailsjs/go/models";

export type Window = models.Window;
export type Settings = models.Settings;
export type PlaylistItem = models.PlaylistItem;
export type Snapshot = scheduler.Snapshot;

export type SchedulerStatus = "stopped" | "running" | "paused";
export type TimeUnit = "seconds" | "minutes" | "hours";
