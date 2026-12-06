// The archive of saved runs: what GET /api/runs sends, and the pure maths its page draws from,
// so the tests can check it without a browser.
import type { Emotions, MomentLog, RunDigest } from "../generated/types.ts";
import type { MapName } from "../hud/settings.ts";
import { emotionShares } from "../inspector/inspectorModel.ts";
import type { Emotion } from "../scene/blobMood.ts";

/** One saved run, as GET /api/runs lists it (internal/server SavedRun). */
export type SavedRun = {
  file: string;
  map: MapName;
  /** When the server saved it, as an RFC 3339 time. */
  modified: string;
  digest: RunDigest;
};

/** Which saved runs to show: every map, or one. */
export type MapFilter = MapName | "all";

/** How to order the archive. */
export type RunOrder = "newest" | "perception" | "interest";

export const ORDERS: readonly { id: RunOrder; label: string; lead: string }[] = [
  { id: "newest", label: "Newest", lead: "Latest" },
  { id: "perception", label: "Perception", lead: "Best perception" },
  { id: "interest", label: "Interest", lead: "Most interest" },
];

/**
 * How far a claim ran ahead of what shipped: under (it promised less), straight (exactly what
 * shipped), polished (a little more) or hyped (a lot more). The edges sit between the content's
 * gaps: modest options claim 15 under, upbeat ones 10–15 over, bold ones 30–45 over.
 */
export type Spin = "under" | "straight" | "polished" | "hyped";

export const HYPED_GAP = 20;

export function spinOf(moment: Pick<MomentLog, "claimed" | "delivered">): Spin {
  const gap = moment.claimed - moment.delivered;
  if (gap < 0) return "under";
  if (gap === 0) return "straight";
  return gap < HYPED_GAP ? "polished" : "hyped";
}

/** The tone the player picked, from the option id: "m2-honest" is "honest". */
export function toneOf(optionId: string): string {
  return optionId.replace(/^m\d+-/, "");
}

/** Where a run ended up, rounded for display, and how far each score moved from the start. */
export function finalScores(digest: Pick<RunDigest, "perception" | "interest">) {
  const end = (xs: readonly number[]) => Math.round(xs.at(-1) ?? 0);
  const moved = (xs: readonly number[]) => end(xs) - Math.round(xs[0] ?? 0);
  return {
    perception: end(digest.perception),
    interest: end(digest.interest),
    perceptionMoved: moved(digest.perception),
    interestMoved: moved(digest.interest),
  };
}

/** A signed change for display: "+12", "−4" (a true minus sign) or "±0". */
export function signed(n: number): string {
  if (n > 0) return `+${n}`;
  if (n < 0) return `−${-n}`;
  return "±0";
}

/** The feeling most of the town ends on, with its share; calm if nothing has stirred it. */
export function dominantFeeling(mood: Emotions): { emotion: Emotion; percent: number } {
  return emotionShares(mood)[0] ?? { emotion: "calm", percent: 100 };
}

export function filterRuns(runs: readonly SavedRun[], map: MapFilter): SavedRun[] {
  return map === "all" ? [...runs] : runs.filter((r) => r.map === map);
}

/** Runs in `order`, best first; ties (and "newest") fall back to the newest first. */
export function sortRuns(runs: readonly SavedRun[], order: RunOrder): SavedRun[] {
  const time = (r: SavedRun) => Date.parse(r.modified) || 0;
  const score = (r: SavedRun) => {
    if (order === "newest") return 0;
    const f = finalScores(r.digest);
    return order === "perception" ? f.perception : f.interest;
  };
  return [...runs].sort((a, b) => score(b) - score(a) || time(b) - time(a));
}

/** The best final score of each kind across `runs`, or null with none. */
export function archiveBests(runs: readonly SavedRun[]) {
  if (runs.length === 0) return null;
  const all = runs.map((r) => finalScores(r.digest));
  return {
    perception: Math.max(...all.map((f) => f.perception)),
    interest: Math.max(...all.map((f) => f.interest)),
  };
}

const sameDay = (a: Date, b: Date) =>
  a.getFullYear() === b.getFullYear() &&
  a.getMonth() === b.getMonth() &&
  a.getDate() === b.getDate();

/**
 * When a run was saved, as people say it: "Today", "Yesterday", or the date (with the year only
 * when it isn't this one), then the time.
 */
export function savedWhen(saved: Date, now: Date, locale?: string): { day: string; time: string } {
  const time = new Intl.DateTimeFormat(locale, { timeStyle: "short" }).format(saved);
  const yesterday = new Date(now);
  yesterday.setDate(now.getDate() - 1);
  if (sameDay(saved, now)) return { day: "Today", time };
  if (sameDay(saved, yesterday)) return { day: "Yesterday", time };
  const day = new Intl.DateTimeFormat(locale, {
    month: "short",
    day: "numeric",
    year: saved.getFullYear() === now.getFullYear() ? undefined : "numeric",
  }).format(saved);
  return { day, time };
}
