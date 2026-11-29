// One blob's thought log: everything it heard, read, told and posted, read straight out of the
// RunLog's events. Nothing here computes a score; dp and di are the sim's own recorded changes.
import type { Round, RunEvent } from "../generated/types.ts";

/**
 * - `heard`: another blob told this one, face to face.
 * - `read`: this one was among the readers of another blob's post, as it went up.
 * - `scrolled`: this one scrolled social media and read an older post by another blob.
 * - `told`: this one told another blob.
 * - `posted`: this one posted for several readers.
 */
export type ThoughtKind = "heard" | "read" | "scrolled" | "told" | "posted";

/**
 * Why a hearing moved this blob's scores, as the sim records it per listener (see the plan's
 * sim-telemetry step). Every field is optional: logs written before the sim records factors have
 * none, and the UI then shows no factor chips. Multipliers are 1 when they had no effect.
 */
export type ThoughtFactors = {
  trust?: number;
  cred?: number;
  pers?: number;
  channel?: number;
  repeat?: number;
  credibility?: number;
  alpha?: number;
  capped?: boolean;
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
  /** Why the scores moved, once the sim records it. */
  factors?: ThoughtFactors;
};

/**
 * Whether the run carries thought telemetry (it has a format version). Older logs still replay;
 * they just can't say why a score moved.
 */
export function hasThoughtData(run: object): boolean {
  return "version" in run && typeof run.version === "number";
}

function entry(event: RunEvent, blobId: number, round: number, index: number): Thought | null {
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
  };
}

/**
 * Blob `blobId`'s log up to and including round index `round`, oldest first: rounds in order, and
 * events within a round in the sim's order. Never anything from a later round.
 */
export function thoughtsFor(
  run: { rounds: readonly Pick<Round, "events">[] },
  blobId: number,
  round: number,
): Thought[] {
  const thoughts: Thought[] = [];
  const last = Math.min(round, run.rounds.length - 1);
  for (let r = 0; r <= last; r++) {
    const events = run.rounds[r].events ?? [];
    for (let j = 0; j < events.length; j++) {
      const thought = entry(events[j], blobId, r, j);
      if (thought) thoughts.push(thought);
    }
  }
  return thoughts;
}

const FACTOR_LABELS: readonly [keyof ThoughtFactors, string][] = [
  ["trust", "trust"],
  ["cred", "credulity"],
  ["pers", "persuasive"],
  ["channel", "channel"],
  ["repeat", "repeat"],
  ["credibility", "credibility"],
];

function multiplier(x: number): string {
  return `×${Number(x.toFixed(2))}`;
}

/**
 * Short labels for the factors that mattered ("×2 trust", "capped"), or none when the log has no
 * factors. Multipliers of 1 had no effect and are left out.
 */
export function factorChips(factors: ThoughtFactors | undefined): string[] {
  if (!factors) return [];
  const chips: string[] = [];
  for (const [field, label] of FACTOR_LABELS) {
    const value = factors[field];
    if (typeof value === "number" && Number.isFinite(value) && value !== 1) {
      chips.push(`${multiplier(value)} ${label}`);
    }
  }
  if (factors.capped === true) chips.push("capped");
  return chips;
}

/** A recorded score change with its sign: "+2.3", "−0.4" (a true minus). */
export function signed(x: number): string {
  const text = Math.abs(x).toFixed(1);
  return x < 0 ? `−${text}` : `+${text}`;
}
