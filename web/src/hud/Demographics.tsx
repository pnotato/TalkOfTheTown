import { useMemo } from "react";
import { cohortSeries, cohorts, isSmall, type Split } from "../analytics/cohorts.ts";
import {
  firstHeard,
  type Mood,
  moodMix,
  type Source,
  sourceMix,
} from "../analytics/demographics.ts";
import { topKeywords } from "../analytics/keywords.ts";
import { hasThoughtData } from "../analytics/thoughtLog.ts";
import type { RunLog } from "../generated/types.ts";
import { EMOTION_MOOD, MOOD_COLOR } from "../scene/blobMood.ts";
import MixBar, { type MixPart } from "./charts/MixBar.tsx";
import { sparkPath } from "./timeline.ts";

const DARK = "#121212";

const MOODS: readonly MixPart<Mood>[] = [
  { id: "upset", label: "Upset", color: MOOD_COLOR[EMOTION_MOOD.anger], ink: "#fff" },
  { id: "neutral", label: "Neutral", color: MOOD_COLOR[EMOTION_MOOD.calm], ink: DARK },
  { id: "happy", label: "Happy", color: MOOD_COLOR[EMOTION_MOOD.joy], ink: DARK },
];

const SOURCES: readonly MixPart<Source>[] = [
  { id: "mouth", label: "In person", color: "var(--series-3)", ink: DARK },
  { id: "social", label: "Social", color: "var(--series-2)", ink: DARK },
  { id: "company", label: "Company", color: "var(--fill-strong)", ink: "var(--ink)" },
];

function Key({ title, parts }: { title: string; parts: readonly MixPart<string>[] }) {
  return (
    <th scope="col">
      {title}
      <span className="demo-key" aria-hidden>
        {parts.map((p) => (
          <span key={p.id}>
            <span className="chart-key" style={{ background: p.color }} />
            {p.label}
          </span>
        ))}
      </span>
    </th>
  );
}

/** A group's top words, the ones the company never said marked. */
function Words({ keywords }: { keywords: ReturnType<typeof topKeywords> }) {
  if (!keywords?.length) return <span className="mix-empty">–</span>;
  return (
    <span className="words">
      {keywords.map((k) => (
        <span
          key={k.word}
          className={k.invented ? "word word-invented" : "word"}
          title={`In ${Math.round(k.share)}% of messages${k.invented ? ", never announced" : ""}`}
        >
          {k.word}
          <span className="visually-hidden">
            , {Math.round(k.share)}%{k.invented ? ", never announced" : ""}
          </span>
        </span>
      ))}
    </span>
  );
}

/** The town and each of its groups: perception so far, mood now, where they first heard news, and
 * the words they are seeing most. */
export default function Demographics({
  run,
  split,
  done,
}: {
  run: RunLog;
  split: Split;
  done: number;
}) {
  const groups = useMemo(() => {
    const everyone = { id: "all", label: "Everyone", members: run.town.blobs.map((_, i) => i) };
    const all = [everyone, ...cohorts(run.town.blobs, split)];
    return cohortSeries(run, all, "perception").filter((g) => g.n > 0);
  }, [run, split]);
  const heard = useMemo(() => firstHeard(run, done), [run, done]);
  // Older logs don't say whom the company told, which would pass its hearings off as gossip.
  const sources = hasThoughtData(run);
  const total = run.rounds.length;

  return (
    <table className="demo">
      <thead>
        <tr>
          <th scope="col">
            <span className="visually-hidden">Group</span>
          </th>
          <th scope="col">Perception</th>
          <Key title="Mood" parts={MOODS} />
          {sources && <Key title="First heard from" parts={SOURCES} />}
          <th scope="col">
            Top words
            <span className="demo-key" aria-hidden>
              <span>
                <span className="word word-invented">abc</span>
                Never announced
              </span>
            </span>
          </th>
        </tr>
      </thead>
      <tbody>
        {groups.map((g) => (
          <tr key={g.id} data-all={g.id === "all"} data-small={isSmall(g.n)}>
            <th scope="row">{g.id === "none" ? "Average" : g.label}</th>
            <td>
              <span className="demo-score">
                <svg viewBox="0 0 90 20" aria-hidden>
                  <path d={sparkPath(g.values, done, total, 90, 20)} />
                </svg>
                {Math.round(g.values[Math.min(done, total)] ?? 0)}
              </span>
            </td>
            <td>
              <MixBar parts={MOODS} mix={moodMix(run, g.members, done)} />
            </td>
            {sources && (
              <td>
                <MixBar parts={SOURCES} mix={sourceMix(heard, g.members)} />
              </td>
            )}
            <td>
              <Words keywords={topKeywords(run, g.members, done)} />
            </td>
          </tr>
        ))}
      </tbody>
    </table>
  );
}
