// How groups of blobs feel, and where they first heard the news. Pure derivations of the RunLog,
// never reading past the rounds played.
import type { Blob, MomentLog, Round, RunEvent } from "../generated/types.ts";
import type { Emotion } from "../scene/blobMood.ts";

/** One part of a whole, in percent. */
export type Mix<K extends string> = Record<K, number>;

/** Three moods, and the emotions each adds together. */
export const MOOD_GROUPS = {
  upset: ["anger", "fear", "sadness"],
  neutral: ["calm", "surprise"],
  happy: ["joy", "trust"],
} as const satisfies Record<string, readonly Emotion[]>;

export type Mood = keyof typeof MOOD_GROUPS;

/** Where a blob first heard a story: another blob in person, a post, or the company itself. */
export type Source = "mouth" | "social" | "company";

/** The parts of a RunLog read here, so tests can build small runs. */
export type DemographicRun = {
  town: { blobs: Pick<Blob, "emotions">[] };
  rounds: (Pick<Round, "emotions" | "co"> & { events: Pick<RunEvent, "f" | "to" | "p" | "s">[] })[];
  moments: Pick<MomentLog, "round">[];
};

/** Scales `sums` to percent; null when there is nothing to share out. */
function percent<K extends string>(sums: Mix<K>): Mix<K> | null {
  const keys = Object.keys(sums) as K[];
  const total = keys.reduce((sum, k) => sum + sums[k], 0);
  if (total <= 0) return null;
  const out = { ...sums };
  for (const k of keys) out[k] = (sums[k] * 100) / total;
  return out;
}

/** The moods of `members` (town indices) once `done` rounds are done. */
export function moodMix(
  run: DemographicRun,
  members: readonly number[],
  done: number,
): Mix<Mood> | null {
  const round = run.rounds[Math.min(done, run.rounds.length) - 1];
  const share = (i: number, e: Emotion) =>
    (round ? round.emotions[e][i] : run.town.blobs[i].emotions[e]) ?? 0;
  const sum = (mood: Mood) =>
    MOOD_GROUPS[mood].reduce((a, e) => a + members.reduce((b, i) => b + share(i, e), 0), 0);
  return percent({ upset: sum("upset"), neutral: sum("neutral"), happy: sum("happy") });
}

/**
 * Where each blob first heard each story told in the first `done` rounds: one map per story, by
 * blob id. A blob that hasn't heard a story is missing from its map. Needs Round.co, so it is
 * meaningful only for logs of version 1 on.
 */
export function firstHeard(run: DemographicRun, done: number): Map<number, Source>[] {
  return run.moments.flatMap((m, k) => {
    if (m.round >= done) return [];
    const end = Math.min(done, run.moments[k + 1]?.round ?? Infinity);
    const first = new Map<number, Source>();
    const hear = (id: number, source: Source) => {
      if (!first.has(id)) first.set(id, source);
    };
    for (const round of run.rounds.slice(m.round, end)) {
      for (const id of round.co ?? []) hear(id, "company");
      for (const e of round.events) {
        // A scroll's reader is the one who acted; otherwise the listeners heard it.
        for (const id of e.s ? [e.f] : e.to) hear(id, e.s || e.p ? "social" : "mouth");
      }
    }
    return [first];
  });
}

/** Where `members` first heard the news, over every story in `heard`. */
export function sourceMix(
  heard: readonly ReadonlyMap<number, Source>[],
  members: readonly number[],
): Mix<Source> | null {
  const sums: Mix<Source> = { mouth: 0, social: 0, company: 0 };
  for (const first of heard) {
    for (const id of members) {
      const source = first.get(id);
      if (source) sums[source]++;
    }
  }
  return percent(sums);
}
