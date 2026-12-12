// Each announcement as the town lived it: what the company claimed, what people heard, and what
// shipped. Reads the sim's own stats and never anything past the rounds played.
import type { MomentLog, MomentStats, Spread } from "../generated/types.ts";

/** The parts of a RunLog the stories read, so tests can build small runs. */
export type StoryRun = {
  moments: Pick<
    MomentLog,
    "id" | "round" | "headline" | "claimed" | "delivered" | "shippedRound"
  >[];
  stats?: { moments: Pick<MomentStats, "heard" | "shipShock">[] };
};

export type Story = {
  id: string;
  headline: string;
  claimed: number;
  /** What blobs had heard; once shipped, what they had heard going into the ship. Null: nobody yet. */
  heard: Spread | null;
  /** Null until the replay has played the round the feature shipped in. */
  shipped: {
    delivered: number;
    /** Delivered minus the median heard: negative when people expected more. Null: nobody heard. */
    gap: number | null;
    /** The town's mean perception change from the ship alone. */
    shock: number;
  } | null;
};

/** The stories announced once `done` rounds are done, oldest first; null for logs without stats. */
export function storiesAt(run: StoryRun, done: number): Story[] | null {
  const stats = run.stats;
  if (!stats) return null;
  return run.moments.flatMap((m, k) => {
    const s = stats.moments[k];
    if (!s || m.round >= Math.max(done, 1)) return [];
    const shipped = m.shippedRound >= 0 && m.shippedRound < done;
    // A ship lands before its round's talk, so it meets what was heard by the round before.
    const last = (shipped ? m.shippedRound : done) - 1 - m.round;
    const spread = s.heard[Math.min(last, s.heard.length - 1)];
    const heard = spread && spread.n > 0 ? spread : null;
    return [
      {
        id: m.id,
        headline: m.headline,
        claimed: m.claimed,
        heard,
        shipped: shipped
          ? {
              delivered: m.delivered,
              gap: heard ? m.delivered - heard.p50 : null,
              shock: s.shipShock,
            }
          : null,
      },
    ];
  });
}
