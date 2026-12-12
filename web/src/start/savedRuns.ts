// Saved runs: what GET /api/runs lists, and the hash that replays one.

/** One run the server saved, as GET /api/runs lists it. */
export type SavedRun = {
  name: string;
  seed: number;
  choices: string[];
  map: string;
  ai: boolean;
  saved: string;
};

/** The hash that replays a saved run. */
export const replayHash = (name: string) => `#/replay/${encodeURIComponent(name)}`;

/** The saved run's name in a replay hash, or null for any other hash. */
export function replayName(hash: string): string | null {
  const m = /^#\/replay\/(.+)$/.exec(hash);
  return m ? decodeURIComponent(m[1]) : null;
}
