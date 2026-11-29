// The dashboard's score series: the town as a whole, and the town split into cohorts (age band,
// shape, or one trait category). Pure derivations of what the RunLog already holds, so the tests
// can check them without a browser. Nothing here changes a score; it only averages recorded ones.
import type { Blob, Round, Shape, Trait } from "../generated/types.ts";
import { AGE_GROUPS, ageGroup } from "../scene/blobSize.ts";

/** The parts of a RunLog the cohort maths reads, so tests can build small runs. */
export type CohortRun = {
  town: { blobs: Pick<Blob, "id" | "shape" | "age" | "traits" | "perception" | "interest">[] };
  rounds: Pick<Round, "perception" | "interest">[];
};

export type Metric = "perception" | "interest";

/** A cohort with fewer members than this is too small to read much into; the UI greys it out. */
export const MIN_COHORT = 10;

export function isSmall(n: number): boolean {
  return n < MIN_COHORT;
}

/** Ways to split the town. Trait categories each split it into a low tag, a high tag and no tag. */
export type Split = "age" | "shape" | TraitCategory;

export type TraitCategory = "credulity" | "socialness" | "persuasiveness" | "special";

export const TRAIT_CATEGORIES: readonly { id: TraitCategory; label: string }[] = [
  { id: "credulity", label: "Credulity" },
  { id: "socialness", label: "Socialness" },
  { id: "persuasiveness", label: "Persuasiveness" },
  { id: "special", label: "Special" },
];

const SHAPES: readonly Shape[] = ["square", "circle", "triangle", "star", "tear", "capsule"];

const CATEGORY_TAGS: Record<TraitCategory, readonly Trait[]> = {
  credulity: ["skeptic", "gullible"],
  socialness: ["quiet", "chatty"],
  persuasiveness: ["unconvincing", "charismatic"],
  special: ["family-oriented", "recluse", "leader"],
};

const AGE_LABEL = { child: "Children 0–17", adult: "Adults 18–64", elder: "Elders 65+" } as const;

/** A named group of blobs, by index into town.blobs (which is also the index into each round). */
export type Cohort = { id: string; label: string; members: number[] };

function capitalise(text: string) {
  return text.charAt(0).toUpperCase() + text.slice(1);
}

/**
 * The town split by `split`, in a fixed order so a cohort keeps its colour whatever its size.
 * Age and shape split the town into disjoint groups. A trait category lists each of its tags, then
 * "no tag" for blobs with none of them (average on that axis; "no special role" for the special tags). The special tags can overlap, so a
 * blob may sit in more than one of those groups.
 */
export function cohorts(blobs: CohortRun["town"]["blobs"], split: Split): Cohort[] {
  const where = (keep: (b: (typeof blobs)[number]) => boolean) =>
    blobs.flatMap((b, i) => (keep(b) ? [i] : []));
  if (split === "age") {
    return AGE_GROUPS.map((g) => ({
      id: g,
      label: AGE_LABEL[g],
      members: where((b) => ageGroup(b.age) === g),
    }));
  }
  if (split === "shape") {
    return SHAPES.map((s) => ({
      id: s,
      label: capitalise(s),
      members: where((b) => b.shape === s),
    }));
  }
  const tags = CATEGORY_TAGS[split];
  const tagged: Cohort[] = tags.map((tag) => ({
    id: tag,
    label: capitalise(tag.replace("-", " ")),
    members: where((b) => b.traits.includes(tag)),
  }));
  const none = where((b) => !tags.some((t) => b.traits.includes(t)));
  const label = split === "special" ? "No special role" : "No tag";
  return [...tagged, { id: "none", label, members: none }];
}

function mean(values: readonly number[]) {
  return values.length === 0 ? 0 : values.reduce((sum, v) => sum + v, 0) / values.length;
}

/**
 * Every blob's `metric` at each point of the run: index 0 before any round (the town's starting
 * scores), index k once k rounds are done. Rounds missing a blob count it as unrecorded.
 */
function scoresByRound(run: CohortRun, metric: Metric): number[][] {
  return [run.town.blobs.map((b) => b[metric]), ...run.rounds.map((r) => r[metric])];
}

export type CohortSeries = Cohort & { n: number; values: number[] };

/** Each cohort's mean `metric` per round (index 0 = start). An empty cohort has no values. */
export function cohortSeries(
  run: CohortRun,
  groups: readonly Cohort[],
  metric: Metric,
): CohortSeries[] {
  const byRound = scoresByRound(run, metric);
  return groups.map((group) => ({
    ...group,
    n: group.members.length,
    values:
      group.members.length === 0
        ? []
        : byRound.map((scores) => mean(group.members.map((i) => scores[i] ?? 0))),
  }));
}

/** The town's per-blob mean of `metric` per round, from the same per-blob scores the cohorts use. */
export function townMean(run: CohortRun, metric: Metric): number[] {
  if (run.town.blobs.length === 0) return [];
  return scoresByRound(run, metric).map(mean);
}

/** The `q` quantile (0–1) of `values`, interpolating between neighbours. */
export function quantile(values: readonly number[], q: number): number {
  if (values.length === 0) return 0;
  const sorted = [...values].sort((a, b) => a - b);
  const at = Math.min(Math.max(q, 0), 1) * (sorted.length - 1);
  const low = Math.floor(at);
  const high = Math.ceil(at);
  return sorted[low] + (sorted[high] - sorted[low]) * (at - low);
}

/** How spread out the town is: the 10th and 90th percentile of `metric` per round. */
export function townBand(run: CohortRun, metric: Metric): { low: number[]; high: number[] } {
  if (run.town.blobs.length === 0) return { low: [], high: [] };
  const byRound = scoresByRound(run, metric);
  return {
    low: byRound.map((scores) => quantile(scores, 0.1)),
    high: byRound.map((scores) => quantile(scores, 0.9)),
  };
}
