import { type ReactNode, type RefObject, useMemo, useState } from "react";
import type { Split } from "../analytics/cohorts.ts";
import { storiesAt } from "../analytics/stories.ts";
import type { RunLog } from "../generated/types.ts";
import LineChart from "./charts/LineChart.tsx";
import StoryRows from "./charts/StoryRows.tsx";
import Demographics from "./Demographics.tsx";
import { CloseIcon } from "./icons.tsx";
import { pulseAt, pulseSeries, roundsDoneAt } from "./timeline.ts";
import "./dashboard.css";

// Only credulity clearly separates blobs in test runs, so it stands for traits here.
const SPLITS: readonly { id: Split; label: string }[] = [
  { id: "age", label: "Age" },
  { id: "shape", label: "Shape" },
  { id: "credulity", label: "Trait" },
];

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
  wide = false,
  tools,
  children,
}: {
  title: string;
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
    </section>
  );
}

/** The charts, for a run that has loaded. Reads nothing past round `done`. */
function Charts({ run, done }: { run: RunLog; done: number }) {
  const total = run.rounds.length;
  const [split, setSplit] = useState<Split>("age");
  const pulse = useMemo(() => pulseSeries(run), [run]);
  const stories = useMemo(() => storiesAt(run, done), [run, done]);
  const ships = run.moments.flatMap((m) => (m.shippedRound >= 0 ? [m.shippedRound] : []));
  const now = pulseAt(pulse, done);
  const shared = { done, total, ships };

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
            <span className="dash-stat dash-stat-ship">Shipped</span>
          </span>
        }
      >
        <LineChart
          {...shared}
          legend={false}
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
        />
      </Panel>
      {stories && (
        <Panel title="Announcements">
          <StoryRows stories={stories} />
        </Panel>
      )}
      <Panel
        title="Who thinks what"
        wide
        tools={
          <Segmented label="Split the town by" options={SPLITS} value={split} onChange={setSplit} />
        }
      >
        <Demographics run={run} split={split} done={done} />
      </Panel>
    </div>
  );
}

/**
 * The town's analytics, over the replay: scores, announcements and demographics up to the round playing and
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

  return (
    <section id={id} className="hud-dashboard hud-sheet" aria-labelledby={`${id}-title`}>
      <header className="dash-head">
        <h2 id={`${id}-title`} className="display" ref={heading} tabIndex={-1}>
          Analytics
        </h2>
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
          <Charts run={run} done={done} />
        )}
      </div>
    </section>
  );
}
