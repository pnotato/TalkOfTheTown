// One blob's thought log: everything it heard, read, told and posted, read straight out of the
// RunLog's events. Nothing here computes a score; dp and di are the sim's own recorded changes.
import type { Emotion, Round, RunEvent } from "../generated/types.ts";
import { EMOTION_MOOD, MOOD_MEANING } from "../scene/blobMood.ts";

/**
 * - `heard`: another blob told this one, face to face.
 * - `read`: this one was among the readers of another blob's post, as it went up.
 * - `scrolled`: this one scrolled social media and read an older post by another blob.
 * - `told`: this one told another blob.
 * - `posted`: this one posted for several readers.
 */
export type ThoughtKind = "heard" | "read" | "scrolled" | "told" | "posted";

/** A feeling a hearing can leave on top: every emotion, but never "no change". */
export type Feeling = Exclude<Emotion, "">;

/**
 * Why a hearing moved one listener's scores, as the sim records it (RunLog version 1 and later):
 * the multipliers of k (MODEL.md#influence), the company's credibility that round, whether the
 * move hit AlphaCap, and the listener's new strongest feeling if the hearing changed it. A
 * multiplier of 1 had no effect.
 */
export type ThoughtFactors = {
  trust: number;
  cred: number;
  pers: number;
  channel: number;
  repeat: number;
  /** The round's company credibility (Round.cy); missing if the round didn't record it. */
  credibility?: number;
  capped: boolean;
  feeling?: Feeling;
};

export type Thought = {
  /** Unique within one blob's log. */
  key: string;
  /** Round index, counted from 0. */
  round: number;
  /** The event's place within its round, so entries of one round keep the sim's order. */
  index: number;
  kind: ThoughtKind;
  /**
   * The other side: the teller or author for `heard`, `read` and `scrolled`; the listener or the
   * readers for `told` and `posted`.
   */
  others: number[];
  /** The claim strength told, 0–100. */
  claim: number;
  /** What was said or posted; for `scrolled`, the post that was read. Empty when not narrated. */
  words: string;
  /** What this blob thought: the teller's thought, or this listener's reply. */
  thought: string;
  /** This blob's perception change, when the event moved it (a listener or a scroller). */
  dp?: number;
  /** This blob's interest change, when the event moved it. */
  di?: number;
  /** Why the scores moved, when the log records it (version 1 on). Only for a blob that heard. */
  factors?: ThoughtFactors;
};

/**
 * Whether the run carries thought telemetry (it has a format version). Older logs still replay;
 * they just can't say why a score moved.
 */
export function hasThoughtData(run: object): boolean {
  return "version" in run && typeof run.version === "number";
}

/**
 * The factors listener `k` of `event` heard with (for a scroll, the reader, k = 0), or undefined
 * when the event doesn't carry them all.
 */
export function factorsAt(
  event: RunEvent,
  k: number,
  credibility: number | undefined,
): ThoughtFactors | undefined {
  const trust = event.tr?.[k];
  const cred = event.cr?.[k];
  const pers = event.pe?.[k];
  const channel = event.ch?.[k];
  const repeat = event.re?.[k];
  if (
    trust === undefined ||
    cred === undefined ||
    pers === undefined ||
    channel === undefined ||
    repeat === undefined
  ) {
    return undefined;
  }
  const dominant = event.de?.[k];
  return {
    trust,
    cred,
    pers,
    channel,
    repeat,
    credibility,
    capped: event.x?.[k] === true,
    feeling: dominant ? dominant : undefined,
  };
}

function entry(
  event: RunEvent,
  blobId: number,
  round: number,
  index: number,
  credibility: number | undefined,
  telemetry: boolean,
): Thought | null {
  const why = (k: number) => (telemetry ? factorsAt(event, k, credibility) : undefined);
  const base = { key: `${round}-${index}`, round, index, claim: event.c, words: event.w ?? "" };
  if (event.f === blobId) {
    if (event.s) {
      // A scroll's f is the reader, so the score change is f's own.
      return {
        ...base,
        kind: "scrolled",
        others: event.to.slice(0, 1),
        thought: event.t ?? "",
        dp: event.dp?.[0],
        di: event.di?.[0],
        factors: why(0),
      };
    }
    return {
      ...base,
      kind: event.p ? "posted" : "told",
      others: [...event.to],
      thought: event.t ?? "",
    };
  }
  // The author of a post someone scrolled to did nothing that round, so it isn't in their log.
  if (event.s) return null;
  const k = event.to.indexOf(blobId);
  if (k < 0) return null;
  return {
    ...base,
    kind: event.p ? "read" : "heard",
    others: [event.f],
    thought: event.r?.[k] ?? "",
    dp: event.dp?.[k],
    di: event.di?.[k],
    factors: why(k),
  };
}

/**
 * Blob `blobId`'s log up to and including round index `round`, oldest first: rounds in order, and
 * events within a round in the sim's order. Never anything from a later round. Factors are read
 * only from logs with a format version; older logs never had them.
 */
export function thoughtsFor(
  run: { version?: number; rounds: readonly Pick<Round, "events" | "cy">[] },
  blobId: number,
  round: number,
): Thought[] {
  const thoughts: Thought[] = [];
  const telemetry = hasThoughtData(run);
  const last = Math.min(round, run.rounds.length - 1);
  for (let r = 0; r <= last; r++) {
    const events = run.rounds[r].events ?? [];
    for (let j = 0; j < events.length; j++) {
      const thought = entry(events[j], blobId, r, j, run.rounds[r].cy, telemetry);
      if (thought) thoughts.push(thought);
    }
  }
  return thoughts;
}

type Multiplier = "trust" | "cred" | "pers" | "channel" | "repeat" | "credibility";

const FACTOR_LABELS: readonly [Multiplier, string][] = [
  ["trust", "trust"],
  ["cred", "credulity"],
  ["pers", "persuasion"],
  ["channel", "social media"],
  ["repeat", "repeat"],
  ["credibility", "credibility"],
];

/** How many multipliers a hearing shows: the ones that moved k most, up or down. */
export const MAX_FACTOR_CHIPS = 3;

function multiplier(x: number): string {
  return `×${Number(x.toFixed(2))}`;
}

/** How a feeling reads on a chip: "now angry", "now trusting". */
export function feelingChip(feeling: Feeling): string {
  return `now ${MOOD_MEANING[EMOTION_MOOD[feeling]]}`;
}

/**
 * Short labels for why a hearing moved the scores: the multipliers that changed k most, biggest
 * effect first, whether it was strong enough to hit the cap, and the feeling it left on top
 * ("×2 trust", "×0.5 social media", "capped", "now angry"). None when the log has no factors.
 * Multipliers of 1 had no effect and are left out; the effect of ×0.5 counts as much as ×2.
 */
export function factorChips(factors: ThoughtFactors | undefined): string[] {
  if (!factors) return [];
  const ranked = FACTOR_LABELS.flatMap(([field, label]) => {
    const value = factors[field];
    if (typeof value !== "number" || !Number.isFinite(value) || value <= 0) return [];
    const effect = Math.abs(Math.log(value));
    return effect < 1e-9 ? [] : [{ value, label, effect }];
  })
    // A stable sort, so equal effects keep FACTOR_LABELS order.
    .sort((a, b) => b.effect - a.effect)
    .slice(0, MAX_FACTOR_CHIPS);
  const chips = ranked.map(({ value, label }) => `${multiplier(value)} ${label}`);
  if (factors.capped) chips.push("capped");
  if (factors.feeling) chips.push(feelingChip(factors.feeling));
  return chips;
}

/** A recorded score change with its sign: "+2.3", "−0.4" (a true minus). */
export function signed(x: number): string {
  const text = Math.abs(x).toFixed(1);
  return x < 0 ? `−${text}` : `+${text}`;
}
