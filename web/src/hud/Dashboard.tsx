import { type CSSProperties, type ReactNode, type RefObject, useMemo, useState } from "react";
import {
  cohortSeries,
  cohorts,
  isSmall,
  type Metric,
  type Split,
  TRAIT_CATEGORIES,
  type TraitCategory,
  townBand,
} from "../analytics/cohorts.ts";
import { angerShare, EMOTION_STACK, emotionShares } from "../analytics/emotionShare.ts";
import type { RunLog } from "../generated/types.ts";
import { capitalise } from "../inspector/inspectorModel.ts";
import { EMOTION_MOOD, MOOD_COLOR, MOODS } from "../scene/blobMood.ts";
import BarList from "./charts/BarList.tsx";
import LineChart from "./charts/LineChart.tsx";
import { playedDomain } from "./charts/paths.ts";
import StackedArea from "./charts/StackedArea.tsx";
import { CloseIcon } from "./icons.tsx";
import { pulseAt, pulseSeries, roundsDoneAt } from "./timeline.ts";
import "./dashboard.css";

// The mood colours as CSS tokens (--mood-smile … --mood-angry), from the one table the blobs wear,
// so the charts can never drift from the town's colours.
const MOOD_TOKENS = Object.fromEntries(
  MOODS.map((mood) => [`--mood-${mood}`, MOOD_COLOR[mood]]),
) as CSSProperties;

const METRICS: readonly { id: Metric; label: string }[] = [
  { id: "perception", label: "Perception" },
  { id: "interest", label: "Interest" },
];

type SplitKind = "age" | "shape" | "trait";

const SPLITS: readonly { id: SplitKind; label: string }[] = [
  { id: "age", label: "Age band" },
  { id: "shape", label: "Shape" },
  { id: "trait", label: "Trait" },
];

// What a reader should know about each split. Checked against 16 stub runs (8 games each of
// all-bold and all-honest, against a label-shuffled null): only credulity separates its groups
// clearly; socialness, persuasiveness and special roles barely do.
const PARTITION = "Each blob is in exactly one of these groups. No tag means average on this axis.";
const FLAT = "The lines overlap: this trait barely changes what a group thinks.";

const SPLIT_NOTE: Record<Split, string> = {
  age: "No blob under 13 posts, but they can read posts.",
  shape:
    "Shape sets whom a blob trusts most. Gaps between shapes are small, and change from one game to the next.",
  credulity: PARTITION,
  socialness: `${PARTITION} ${FLAT}`,
  persuasiveness: `${PARTITION} ${FLAT}`,
  special: `Groups overlap: a few blobs have two special roles, so these groups don't add up to the town. Recluses always post instead of talking. ${FLAT}`,
};

/** The colour of categorical slot `i`, in a fixed order so a group keeps its colour. */
const series = (i: number) => `var(--series-${i + 1})`;

function Segmented<T extends string>({
  label,
  options,
  value,
  onChange,
}: {
  label: string;
  options: readonly { id: T; label: string }[];
  value: T;
  onChange: (value: T) => void;
}) {
  return (
    <div className="segmented" role="group" aria-label={label}>
      {options.map((o) => (
        <button
          key={o.id}
          type="button"
          aria-pressed={value === o.id}
          onClick={() => onChange(o.id)}
        >
          {o.label}
        </button>
      ))}
    </div>
  );
}

function Panel({
  title,
  note,
  wide = false,
  tools,
  children,
}: {
  title: string;
  note?: ReactNode;
  wide?: boolean;
  tools?: ReactNode;
  children: ReactNode;
}) {
  return (
    <section className="dash-panel" data-wide={wide}>
      <header className="dash-panel-head">
        <h3>{title}</h3>
        {tools}
      </header>
      {children}
      {note && <p className="dash-note">{note}</p>}
    </section>
  );
}

/** A slot kept for a view that arrives in a later change, so the layout doesn't shift. */
function ComingSoon({ title, children }: { title: string; children: ReactNode }) {
  return (
    <section className="dash-panel dash-soon">
      <header className="dash-panel-head">
        <h3>{title}</h3>
        <span className="dash-soon-tag">Coming soon</span>
      </header>
      <p>{children}</p>
    </section>
  );
}

/** The four charts, for a run that has loaded. Reads nothing past round `done`. */
function Charts({ run, done }: { run: RunLog; done: number }) {
  const total = run.rounds.length;
  const [kind, setKind] = useState<SplitKind>("age");
  const [category, setCategory] = useState<TraitCategory>("credulity");
  const [metric, setMetric] = useState<Metric>("perception");
  const split: Split = kind === "trait" ? category : kind;

  const pulse = useMemo(() => pulseSeries(run), [run]);
  const bands = useMemo(
    () => ({ perception: townBand(run, "perception"), interest: townBand(run, "interest") }),
    [run],
  );
  const groups = useMemo(
    () => cohortSeries(run, cohorts(run.town.blobs, split), metric),
    [run, split, metric],
  );
  const shares = useMemo(() => emotionShares(run), [run]);
  const anger = useMemo(() => angerShare(run), [run]);
  const markers = run.moments.map((m) => m.round);
  const now = pulseAt(pulse, done);
  const angerNow = Math.round(anger[Math.min(done, anger.length - 1)] ?? 0);
  const angerMeanNow = Math.round(shares.anger[Math.min(done, shares.anger.length - 1)] ?? 0);
  const angerDomain = playedDomain(
    anger.map((v, k) => Math.max(v, shares.anger[k] ?? 0)),
    done,
  );
  const at = done === 0 ? "at the start" : `after round ${done}`;
  const metricLabel = METRICS.find((m) => m.id === metric)?.label ?? metric;

  return (
    <div className="dash-grid">
      <Panel
        title="The town"
        tools={
          <span className="dash-stats">
            <span className="dash-stat dash-stat-perception">
              Perception <strong>{now.perception}</strong>
            </span>
            <span className="dash-stat dash-stat-interest">
              Interest <strong>{now.interest}</strong>
            </span>
          </span>
        }
        note="Lines are the town average. Shading covers the middle 80% of blobs (10th to 90th percentile). Ticks mark each announcement."
      >
        <LineChart
          caption="Town average perception and interest, out of 100, by round"
          series={[
            {
              id: "perception",
              label: "Perception",
              values: pulse.perception,
              color: "var(--perception)",
            },
            { id: "interest", label: "Interest", values: pulse.interest, color: "var(--interest)" },
          ]}
          bands={[
            { id: "perception", ...bands.perception, color: "var(--perception)" },
            { id: "interest", ...bands.interest, color: "var(--interest)" },
          ]}
          done={done}
          total={total}
          markers={markers}
        />
      </Panel>

      <Panel
        title="Feelings"
        note="Each feeling's share of all the town's feelings. Feelings colour the blobs but never change a score."
      >
        <StackedArea
          caption="Share of the town's feelings, in percent, by round"
          layers={EMOTION_STACK.map((e) => ({
            id: e,
            label: capitalise(e),
            values: shares[e],
            color: `var(--mood-${EMOTION_MOOD[e]})`,
          }))}
          done={done}
          total={total}
          markers={markers}
        />
      </Panel>

      <Panel
        title="Who thinks what"
        wide
        tools={
          <div className="dash-tools">
            <Segmented label="Split the town by" options={SPLITS} value={kind} onChange={setKind} />
            {kind === "trait" && (
              <Segmented
                label="Trait category"
                options={TRAIT_CATEGORIES}
                value={category}
                onChange={setCategory}
              />
            )}
            <Segmented label="Score" options={METRICS} value={metric} onChange={setMetric} />
          </div>
        }
        note={`${SPLIT_NOTE[split]} Groups under 10 blobs are greyed: one blob can swing their average.`}
      >
        <div className="dash-cohorts">
          <LineChart
            caption={`Average ${metric} by ${kind === "trait" ? `${category} tag` : kind}, out of 100, by round`}
            series={groups.flatMap((g, i) =>
              g.n === 0
                ? []
                : [
                    {
                      id: g.id,
                      label: isSmall(g.n) ? `${g.label} (few)` : g.label,
                      values: g.values,
                      color: series(i),
                      muted: isSmall(g.n),
                    },
                  ],
            )}
            done={done}
            total={total}
            markers={markers}
          />
          <BarList
            caption={`${metricLabel} ${at}`}
            rows={groups.map((g, i) => ({
              id: g.id,
              label: g.label,
              value: g.n === 0 ? null : (g.values[Math.min(done, g.values.length - 1)] ?? null),
              n: g.n,
              color: series(i),
            }))}
          />
        </div>
      </Panel>

      <div className="dash-row">
        <Panel
          title="Anger"
          tools={
            <span className="dash-stats">
              <span className="dash-stat">
                <strong>{angerMeanNow}%</strong> of feelings
              </span>
              <span className="dash-stat">
                <strong>{angerNow}%</strong> look angry
              </span>
            </span>
          }
          note="Red: anger's share of all the town's feelings. Dashed grey: blobs whose strongest feeling is anger, so they wear an angry face; the town tends to flip at once, so it jumps each time a feature ships and fades within a few rounds."
        >
          <LineChart
            caption="Anger by round, in percent: anger's share of all feelings, and blobs wearing an angry face"
            series={[
              {
                id: "share",
                label: "Share of feelings",
                values: shares.anger,
                color: "var(--mood-angry)",
              },
              // Secondary: drawn faint and dashed so the steadier headline line leads.
              {
                id: "angry",
                label: "Look angry",
                values: anger,
                color: "var(--muted)",
                muted: true,
              },
            ]}
            done={done}
            total={total}
            domain={angerDomain}
            yStep={angerDomain[1] > 50 ? 25 : 10}
            unit="%"
            markers={markers}
          />
        </Panel>
        <ComingSoon title="How the story grew">
          What people heard against what shipped: the gap between them (delivered − heard), round by
          round.
        </ComingSoon>
        <ComingSoon title="Spreaders">
          Who passed the story on most, and how far each telling travelled.
        </ComingSoon>
      </div>
    </div>
  );
}

/**
 * The town's analytics, over the replay: scores, cohorts and feelings up to the round playing and
 * never past it. It takes the RunLog as a prop and keeps no run state of its own, so it shows a
 * live game and a replayed past run alike.
 */
export default function Dashboard({
  id,
  run,
  error,
  round,
  ended,
  heading,
  onClose,
  onRetry,
}: {
  id: string;
  run: RunLog | null;
  /** Why the run failed, or null. With neither a run nor an error, the run is loading. */
  error: string | null;
  /** The index of the round whose walk is playing. */
  round: number;
  ended: boolean;
  heading: RefObject<HTMLHeadingElement | null>;
  onClose: () => void;
  onRetry?: () => void;
}) {
  const total = run?.rounds.length ?? 0;
  const done = roundsDoneAt(round, ended, total);
  const label = run?.label ?? "Simulated";

  return (
    <section
      id={id}
      className="hud-dashboard hud-sheet"
      aria-labelledby={`${id}-title`}
      style={MOOD_TOKENS}
    >
      <header className="dash-head">
        <div>
          <h2 id={`${id}-title`} className="display" ref={heading} tabIndex={-1}>
            Analytics
          </h2>
          <p>
            <span className="dash-label">{label}</span>
            {run
              ? ` ${run.company} · ${done === 0 ? "before round 1" : `after round ${done} of ${total}`}`
              : null}
          </p>
          <p className="dash-caveat">
            Stub brain: every retelling makes the claim a little bigger, so these patterns show the
            stub's rules, not real people.
          </p>
        </div>
        <button
          type="button"
          className="panel-close"
          aria-label="Close Analytics"
          onClick={onClose}
        >
          <CloseIcon />
        </button>
      </header>

      <div className="dash-body">
        {error ? (
          <div role="alert" className="dash-state">
            <p>{error}</p>
            {onRetry && (
              <button type="button" className="hud-button hud-button-strong" onClick={onRetry}>
                Retry
              </button>
            )}
          </div>
        ) : !run ? (
          <p role="status" className="dash-state">
            <span className="notice-spinner" aria-hidden />
            Simulating the town…
          </p>
        ) : run.town.blobs.length === 0 || total === 0 ? (
          <p className="dash-state">This run has no blobs or rounds to chart.</p>
        ) : (
          <>
            {done === 0 && (
              <p className="dash-empty" role="status">
                No rounds have played yet. The charts fill in as the replay plays.
              </p>
            )}
            <Charts run={run} done={done} />
          </>
        )}
      </div>
    </section>
  );
}
