// Saved runs: what GET /api/runs lists, and the hash that replays one.

/** One announcement in a saved run, as its log recorded it. */
export type SavedClaim = {
  optionId: string;
  /** The option id's last part: modest, honest, upbeat or bold. */
  tone: string;
  headline: string;
  claimed: number;
  delivered: number;
};

/** One run the server saved, as GET /api/runs lists it. */
export type SavedRun = {
  name: string;
  seed: number;
  choices: string[];
  map: string;
  ai: boolean;
  saved: string;
  claims: SavedClaim[];
};

/** How each kind of claim reads to the player; the setup screen's own tone names where they match. */
const CLAIM_LABELS: Record<string, string> = {
  modest: "Modest",
  honest: "Honest",
  upbeat: "Upbeat",
  bold: "Hyped",
};

export const claimLabel = (tone: string) => CLAIM_LABELS[tone] ?? tone;

/** The hash that replays a saved run. */
export const replayHash = (name: string) => `#/replay/${encodeURIComponent(name)}`;

/** The saved run's name in a replay hash, or null for any other hash. */
export function replayName(hash: string): string | null {
  const m = /^#\/replay\/(.+)$/.exec(hash);
  return m ? decodeURIComponent(m[1]) : null;
}
