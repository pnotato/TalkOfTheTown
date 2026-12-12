// Saved runs: what GET /api/runs lists, and the hash that replays one.
import { TONES } from "./setup.ts";

/** One run the server saved, as GET /api/runs lists it. */
export type SavedRun = {
  name: string;
  seed: number;
  choices: string[];
  map: string;
  /** The preset that picked the announcements ("honest", "upbeat", "hyped"); "" if not kept. */
  tone: string;
  ai: boolean;
  saved: string;
};

/**
 * How loud the run's news was: the preset's label. A run saved before presets were kept shows
 * each announcement's option instead ("m2-bold" reads as "bold").
 */
export function runPreset(run: Pick<SavedRun, "tone" | "choices">): string {
  const preset = TONES.find((t) => t.id === run.tone);
  if (preset) return preset.label;
  return run.choices.map((id) => id.replace(/^m\d+-/, "")).join(" → ") || "No announcements";
}

/** The hash that replays a saved run. */
export const replayHash = (name: string) => `#/replay/${encodeURIComponent(name)}`;

/** The saved run's name in a replay hash, or null for any other hash. */
export function replayName(hash: string): string | null {
  const m = /^#\/replay\/(.+)$/.exec(hash);
  return m ? decodeURIComponent(m[1]) : null;
}
