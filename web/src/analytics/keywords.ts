// The words the town is passing round for the story playing now: how often each turns up in the
// messages blobs heard or read, and whether the company ever said it. Pure derivations of the
// RunLog's narrated words, never reading past the rounds played.
import type { MomentLog, RunEvent } from "../generated/types.ts";

/** Words too common to say anything about a story. */
const STOP = new Set(
  (
    "about after again all also and any are around back because been before being both but can " +
    "come could did does doing done down each even ever every for from get gets getting going " +
    "gonna got had has have having hear heard hey him his her hers how into its just know let " +
    "like look made make many may maybe might more most much must new not now off okay one only " +
    "our out over own people really right said say says see seems she should since some something " +
    "still such sure take tell than that the their them then there these they thing things think " +
    "this those though through too told try very want was way well were what when where which " +
    "while who why will with would yeah yes yet you your apparently honestly"
  ).split(" "),
);

/**
 * The words of `text` worth counting: lower case, at least three letters, without possessive
 * "'s", contractions or stop words.
 */
export function words(text: string): string[] {
  const out: string[] = [];
  for (const raw of text.toLowerCase().match(/[\p{L}][\p{L}'’-]*/gu) ?? []) {
    const word = raw
      .replace(/[-'’]+$/, "")
      .replace(/['’]s$/, "")
      .normalize("NFC");
    if (word.length >= 3 && !/['’]/.test(word) && !STOP.has(word)) out.push(word);
  }
  return out;
}

export type Keyword = {
  word: string;
  /** Percent of the messages heard that use it. */
  share: number;
  /** True when the company's announcement never used it: the town made it up. */
  invented: boolean;
};

/** The parts of a RunLog read here, so tests can build small runs. */
export type KeywordRun = {
  company: string;
  rounds: { events: Pick<RunEvent, "f" | "to" | "s" | "w">[] }[];
  moments: (Pick<MomentLog, "round" | "headline"> & { text?: string })[];
};

/** Who saw `event`'s words: a scroll's reader, else its listeners. */
const viewers = (event: Pick<RunEvent, "f" | "to" | "s">) => (event.s ? [event.f] : event.to);

/** The words each of `run`'s blobs saw, one entry per message, for the latest story told by round `done`. */
function seen(run: KeywordRun, done: number) {
  const k = run.moments.findLastIndex((m) => m.round < done);
  if (k < 0) return null;
  const moment = run.moments[k];
  const end = Math.min(done, run.moments[k + 1]?.round ?? Infinity);
  const views = new Map<number, Set<string>[]>();
  for (const round of run.rounds.slice(moment.round, end)) {
    for (const event of round.events) {
      if (!event.w) continue;
      const set = new Set(words(event.w));
      for (const id of viewers(event)) {
        const list = views.get(id) ?? [];
        list.push(set);
        views.set(id, list);
      }
    }
  }
  return { moment, views };
}

/**
 * The `limit` words that turn up in the most messages `members` saw about the story playing now
 * (the latest one announced within the first `done` rounds). The company's name, and the words of
 * the headline everyone repeats, are left out, so what's left is what the town adds. Null when no
 * story has been told yet, or nobody in the group has seen a word of it.
 */
export function topKeywords(
  run: KeywordRun,
  members: readonly number[],
  done: number,
  limit = 3,
): Keyword[] | null {
  const story = seen(run, done);
  if (!story) return null;
  const headline = new Set([...words(story.moment.headline), ...words(run.company)]);
  const said = new Set(words(story.moment.text ?? ""));
  const counts = new Map<string, number>();
  let total = 0;
  for (const id of members) {
    for (const set of story.views.get(id) ?? []) {
      total++;
      for (const word of set) {
        if (!headline.has(word)) counts.set(word, (counts.get(word) ?? 0) + 1);
      }
    }
  }
  if (total === 0) return null;
  return [...counts]
    .sort(([a, x], [b, y]) => y - x || a.localeCompare(b))
    .slice(0, limit)
    .map(([word, n]) => ({
      word,
      share: (n * 100) / total,
      // Without the announcement's text (an older log), nothing can be called invented.
      invented: story.moment.text !== undefined && !said.has(word),
    }));
}
