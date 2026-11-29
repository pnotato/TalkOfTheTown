// The town's feelings over the run: what share of all its emotion each feeling holds, and what
// share of the town is angriest. Pure derivations of the RunLog's emotion log; emotions never
// change a score, and nothing here does either.
import type { Blob, Emotions, Round } from "../generated/types.ts";
import { EMOTIONS, type Emotion, moodForEmotions } from "../scene/blobMood.ts";

/** The parts of a RunLog the emotion maths reads, so tests can build small runs. */
export type EmotionRun = {
  town: { blobs: Pick<Blob, "emotions">[] };
  rounds: Pick<Round, "emotions">[];
};

/**
 * The order the stacked chart piles feelings in, from the floor up. Calm sits on the floor, as the
 * town starts all calm; anger sits right on it so its band is easy to read. The rest is the order
 * that keeps every neighbouring pair of mood colours apart, for colour-blind readers too (checked
 * with the dataviz palette validator).
 */
export const EMOTION_STACK: readonly Emotion[] = [
  "calm",
  "anger",
  "joy",
  "sadness",
  "surprise",
  "fear",
  "trust",
];

export type EmotionShares = Record<Emotion, number[]>;

function emptyShares(): EmotionShares {
  return { calm: [], joy: [], trust: [], surprise: [], fear: [], sadness: [], anger: [] };
}

/** Every blob's emotion mix at each point of the run: index 0 at the start, k after k rounds. */
function mixesByRound(run: EmotionRun): Emotions[][] {
  const start = run.town.blobs.map((b) => b.emotions);
  const played = run.rounds.map((r) =>
    run.town.blobs.map((_, i): Emotions => {
      const at = (e: Emotion) => r.emotions[e][i] ?? 0;
      return {
        calm: at("calm"),
        joy: at("joy"),
        trust: at("trust"),
        surprise: at("surprise"),
        fear: at("fear"),
        sadness: at("sadness"),
        anger: at("anger"),
      };
    }),
  );
  return [start, ...played];
}

/**
 * Each feeling's share of the town's emotion per round, in percent. The log rounds every blob's
 * mix to whole percent, so a blob's shares add up to 99–101; dividing by the town's total instead
 * of by 100 × blobs makes each round add up to exactly 100. An empty town has no rounds.
 */
export function emotionShares(run: EmotionRun): EmotionShares {
  const shares = emptyShares();
  if (run.town.blobs.length === 0) return shares;
  for (const mixes of mixesByRound(run)) {
    const sums = EMOTIONS.map((e) => mixes.reduce((sum, m) => sum + Math.max(0, m[e]), 0));
    const total = sums.reduce((sum, v) => sum + v, 0);
    EMOTIONS.forEach((e, k) => shares[e].push(total > 0 ? (sums[k] * 100) / total : 0));
  }
  return shares;
}

/**
 * The share of the town, in percent, whose strongest feeling is anger, per round (index 0 = start).
 * "Strongest" is the blob's mood, the same rule its face uses (calm wins ties).
 */
export function angerShare(run: EmotionRun): number[] {
  const n = run.town.blobs.length;
  if (n === 0) return [];
  return mixesByRound(run).map(
    (mixes) => (mixes.filter((m) => moodForEmotions(m) === "angry").length * 100) / n,
  );
}
