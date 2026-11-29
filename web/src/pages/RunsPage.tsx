import { type CSSProperties, useCallback, useEffect, useId, useMemo, useState } from "react";
import type { Emotions, RunDigest, RunLog } from "../generated/types.ts";
import GameHud from "../hud/GameHud.tsx";
import { ArrowIcon, BrandMark, PlayIcon } from "../hud/icons.tsx";
import { MAPS } from "../hud/settings.ts";
import { pulseDomain, roundShare, sparkArea, sparkPath } from "../hud/timeline.ts";
import { BlobSelectionProvider } from "../inspector/BlobSelection.tsx";
import { cityCatalog, EMPTY_CITY_CATALOG } from "../inspector/cityProfiles.ts";
import {
  capitalise,
  emotionShares,
  interestLabel,
  perceptionLabel,
} from "../inspector/inspectorModel.ts";
import { EMOTION_MOOD, MOOD_COLOR, MOOD_MEANING } from "../scene/blobMood.ts";
import { useReducedMotion } from "../scene/blobMedia.ts";
import {
  archiveBests,
  dominantFeeling,
  filterRuns,
  finalScores,
  ORDERS,
  savedWhen,
  signed,
  sortRuns,
  spinOf,
  toneOf,
  type MapFilter,
  type RunOrder,
  type SavedRun,
} from "./archive.ts";
import MapStage from "./MapStage.tsx";
import "../hud/hud.css";
import "../inspector/inspector.css";
import "./runs.css";

type Load<T> =
  { state: "loading" } | { state: "error"; message: string } | { state: "ok"; data: T };

const UNREACHABLE = "Can't reach the sim server. Start it with make dev.";

/** Fetches JSON from `url` into a Load, starting over whenever `url` or `attempt` changes. */
function useJson<T>(url: string, attempt: number): Load<T> {
  const [result, setResult] = useState<{ key: string; load: Load<T> } | null>(null);
  const key = `${url}/${attempt}`;
  useEffect(() => {
    const controller = new AbortController();
    fetch(url, { signal: controller.signal })
      .then(async (response) => {
        if (response.status === 404) throw new Error("That run is no longer saved.");
        if (!response.ok) throw new Error(UNREACHABLE);
        return (await response.json()) as T;
      })
      .then(
        (data) => setResult({ key, load: { state: "ok", data } }),
        (error: unknown) => {
          if (controller.signal.aborted) return;
          const message = error instanceof Error && error.message ? error.message : UNREACHABLE;
          setResult({ key, load: { state: "error", message } });
        },
      );
    return () => controller.abort();
  }, [url, key]);
  return result?.key === key ? result.load : { state: "loading" };
}

const mapLabel = (id: string) => MAPS.find((m) => m.id === id)?.label ?? capitalise(id);

/** Staggers a card's entrance by its place in the grid (capped, so long lists don't wait). */
const stagger = (index: number) => ({ "--i": Math.min(index, 8) }) as CSSProperties;

const SPIN_TEXT = {
  under: "Claimed less than shipped",
  straight: "Claimed what shipped",
  polished: "Claimed a little more than shipped",
  hyped: "Claimed far more than shipped",
} as const;

// The chart's drawing units; the SVG stretches to the card and its strokes don't scale.
const CHART_WIDTH = 300;
const CHART_HEIGHT = 84;

/**
 * The run's pulse, the same chart the playback bar draws: the town's average perception and
 * interest across every round, with a mark under each announcement in the colour of its spin.
 */
function RunChart({ digest }: { digest: RunDigest }) {
  const gradient = `g${useId().replace(/[^\w-]/g, "")}`;
  const domain = pulseDomain(digest);
  const total = digest.perception.length - 1;
  const share = (round: number) => roundShare(round, total);
  const lines = (["perception", "interest"] as const).map((key) => ({
    key,
    line: sparkPath(digest[key], total, total, CHART_WIDTH, CHART_HEIGHT, domain),
    area: sparkArea(digest[key], total, total, CHART_WIDTH, CHART_HEIGHT, domain),
  }));
  return (
    <figure className="run-chart">
      <div className="run-chart-plot">
        <svg
          viewBox={`0 0 ${CHART_WIDTH} ${CHART_HEIGHT}`}
          preserveAspectRatio="none"
          aria-hidden
          focusable="false"
        >
          <defs>
            {lines.map(({ key }) => (
              <linearGradient key={key} id={`${gradient}-${key}`} x1="0" x2="0" y1="0" y2="1">
                <stop offset="0%" stopColor={`var(--${key})`} stopOpacity="0.3" />
                <stop offset="100%" stopColor={`var(--${key})`} stopOpacity="0" />
              </linearGradient>
            ))}
          </defs>
          {lines.map(({ key, area }) => (
            <path key={key} d={area} fill={`url(#${gradient}-${key})`} />
          ))}
          {digest.moments.map((m) => (
            <line
              key={m.id}
              className="run-moment-line"
              x1={share(m.round) * CHART_WIDTH}
              x2={share(m.round) * CHART_WIDTH}
              y1={0}
              y2={CHART_HEIGHT}
            />
          ))}
          {lines.map(({ key, line }) => (
            <path key={key} d={line} className={`run-line run-line-${key}`} />
          ))}
        </svg>
        <span className="run-chart-domain" aria-hidden>
          <span>{domain[1]}</span>
          <span>{domain[0]}</span>
        </span>
      </div>
      <ol className="run-ticks" aria-label="Announcements">
        {digest.moments.map((m) => {
          const spin = spinOf(m);
          return (
            <li
              key={m.id}
              className="run-tick"
              data-spin={spin}
              data-broken={m.broken || undefined}
              style={
                { left: `${share(m.round) * 100}%`, "--share": share(m.round) } as CSSProperties
              }
              title={`Round ${m.round + 1}: ${m.headline}`}
            >
              <span className="run-tick-dot" aria-hidden />
              <span className="run-tick-tone">{toneOf(m.optionId)}</span>
              <span className="visually-hidden">
                , round {m.round + 1}: {m.headline}. {SPIN_TEXT[spin]}
                {m.broken ? ". Broken promise" : ""}
              </span>
            </li>
          );
        })}
      </ol>
      <figcaption className="visually-hidden">
        Town average perception and interest over {total} rounds
      </figcaption>
    </figure>
  );
}

/** One final score: the number, how far it moved, and the words the blob card uses for it. */
function Score({
  kind,
  value,
  moved,
}: {
  kind: "perception" | "interest";
  value: number;
  moved: number;
}) {
  return (
    <div className="run-score" data-kind={kind}>
      <dt>
        <span className="run-score-dot" aria-hidden />
        {capitalise(kind)}
      </dt>
      <dd>
        <span className="run-score-value">{value}</span>
        <span className="run-score-moved" data-dir={Math.sign(moved)}>
          {signed(moved)}
          <span className="visually-hidden"> since the start</span>
        </span>
        <span className="run-score-words">
          {kind === "perception" ? perceptionLabel(value) : interestLabel(value)}
        </span>
      </dd>
    </div>
  );
}

/** How the town feels once the run is over: the blob card's split bar, and the leading feelings. */
function TownMood({ mood }: { mood: Emotions }) {
  const shares = emotionShares(mood);
  const lead = dominantFeeling(mood);
  const next = shares.find((s) => s.emotion !== lead.emotion);
  const feeling = (emotion: keyof Emotions) => MOOD_MEANING[EMOTION_MOOD[emotion]];
  return (
    <div className="run-mood">
      <div className="emotion-bar" aria-hidden>
        {shares.map(({ emotion, percent }) => (
          <span
            key={emotion}
            className="emotion-segment"
            style={{ flexGrow: percent, background: MOOD_COLOR[EMOTION_MOOD[emotion]] }}
          />
        ))}
      </div>
      <p>
        <span
          className="emotion-dot"
          style={{ background: MOOD_COLOR[EMOTION_MOOD[lead.emotion]] }}
          aria-hidden
        />
        Town ends{" "}
        <strong>
          {lead.percent}% {feeling(lead.emotion)}
        </strong>
        {next && (
          <span className="run-mood-next">
            {" "}
            · {next.percent}% {feeling(next.emotion)}
          </span>
        )}
      </p>
    </div>
  );
}

function RunCard({
  run,
  index,
  lead,
  now,
  onOpen,
}: {
  run: SavedRun;
  index: number;
  lead: string | null;
  now: Date;
  onOpen: () => void;
}) {
  const titleId = useId();
  const { digest } = run;
  const f = finalScores(digest);
  const when = savedWhen(new Date(run.modified), now);
  const broken = digest.moments.filter((m) => m.broken).length;
  const opening = digest.moments[0]?.headline;
  return (
    <article
      className="run-card hud-sheet"
      data-lead={lead ? "" : undefined}
      style={stagger(index)}
      aria-labelledby={titleId}
    >
      <header className="run-card-top">
        <span className="run-place">
          {mapLabel(run.map)} <span aria-hidden>·</span> Seed {digest.seed}
        </span>
        <time dateTime={run.modified}>
          {when.day} <span aria-hidden>·</span> {when.time}
        </time>
      </header>

      <div className="run-card-body">
        <div className="run-card-title">
          {lead && <span className="run-lead">{lead}</span>}
          <h2 id={titleId} className="display">
            {perceptionLabel(f.perception)}, {interestLabel(f.interest).toLowerCase()}
          </h2>
          {opening && (
            <p className="run-opening">
              Opened with <q>{opening}</q>
            </p>
          )}
        </div>

        <RunChart digest={digest} />

        <dl className="run-scores">
          <Score kind="perception" value={f.perception} moved={f.perceptionMoved} />
          <Score kind="interest" value={f.interest} moved={f.interestMoved} />
        </dl>

        <TownMood mood={digest.mood} />
      </div>

      <footer className="run-card-foot">
        <span className="run-broken" data-broken={broken > 0 || undefined}>
          {broken === 0
            ? "Every promise kept"
            : `${broken} broken ${broken === 1 ? "promise" : "promises"}`}
        </span>
        <button type="button" className="run-open" onClick={onOpen} aria-describedby={titleId}>
          <PlayIcon />
          Replay
        </button>
      </footer>
    </article>
  );
}

function Masthead({ runs }: { runs: SavedRun[] | null }) {
  const bests = runs ? archiveBests(runs) : null;
  return (
    <header className="runs-masthead">
      <div className="runs-masthead-row">
        <div className="hud-brand hud-glass">
          <BrandMark />
          <span className="brand-text">
            <span className="brand-title display">
              Talk <em>of the</em> Town
            </span>
            <span className="brand-kicker">
              Simulated{runs?.[0] && ` · ${runs[0].digest.company}`}
            </span>
          </span>
        </div>
        <a className="runs-home hud-glass" href="#/play" aria-label="Back to the game">
          <ArrowIcon direction="back" />
          <span className="runs-home-label">Back to the game</span>
        </a>
      </div>
      <div className="runs-title">
        <h1 className="display">
          <em>The</em> archive
        </h1>
        <p className="runs-lede">
          Every finished run, kept. See how each story landed, then replay it to watch the town pass
          it round again.
        </p>
      </div>
      {runs && runs.length > 0 && bests && (
        <dl className="runs-stats">
          <div>
            <dt>Runs saved</dt>
            <dd>{runs.length}</dd>
          </div>
          <div data-kind="perception">
            <dt>Best perception</dt>
            <dd>{bests.perception}</dd>
          </div>
          <div data-kind="interest">
            <dt>Best interest</dt>
            <dd>{bests.interest}</dd>
          </div>
        </dl>
      )}
    </header>
  );
}

/** Two choices of view: which map, and in what order. */
function Toolbar({
  runs,
  map,
  onMap,
  order,
  onOrder,
}: {
  runs: SavedRun[];
  map: MapFilter;
  onMap: (map: MapFilter) => void;
  order: RunOrder;
  onOrder: (order: RunOrder) => void;
}) {
  const maps: readonly { id: MapFilter; label: string }[] = [{ id: "all", label: "All" }, ...MAPS];
  return (
    <div className="runs-toolbar">
      <div className="segmented" role="group" aria-label="Map">
        {maps.map((m) => {
          const count = filterRuns(runs, m.id).length;
          return (
            <button
              key={m.id}
              type="button"
              aria-pressed={map === m.id}
              disabled={count === 0 && m.id !== map}
              onClick={() => onMap(m.id)}
            >
              {m.label} <span className="runs-count">{count}</span>
            </button>
          );
        })}
      </div>
      <div className="segmented" role="group" aria-label="Order">
        {ORDERS.map((o) => (
          <button
            key={o.id}
            type="button"
            aria-pressed={order === o.id}
            onClick={() => onOrder(o.id)}
          >
            {o.label}
          </button>
        ))}
      </div>
      <ul className="runs-legend" aria-label="Key to the announcement marks">
        <li>
          <span className="run-tick-dot" data-spin="under" aria-hidden />
          Undersold
        </li>
        <li>
          <span className="run-tick-dot" data-spin="straight" aria-hidden />
          Straight
        </li>
        <li>
          <span className="run-tick-dot" data-spin="polished" aria-hidden />
          Polished
        </li>
        <li>
          <span className="run-tick-dot" data-spin="hyped" aria-hidden />
          Hyped
        </li>
        <li>
          <span className="run-tick-dot" data-broken aria-hidden />
          Broken promise
        </li>
      </ul>
    </div>
  );
}

function RunList({ onOpen }: { onOpen: (run: SavedRun) => void }) {
  const [attempt, setAttempt] = useState(0);
  const [map, setMap] = useState<MapFilter>("all");
  const [order, setOrder] = useState<RunOrder>("newest");
  const load = useJson<SavedRun[]>("/api/runs", attempt);
  const runs = load.state === "ok" ? load.data : null;
  const shown = useMemo(
    () => (runs ? sortRuns(filterRuns(runs, map), order) : []),
    [runs, map, order],
  );
  const [now] = useState(() => new Date());
  const lead = ORDERS.find((o) => o.id === order)?.lead ?? null;

  return (
    <div className="runs-page">
      <div className="runs-backdrop" aria-hidden>
        <span />
        <span />
        <span />
      </div>
      <div className="runs-inner">
        <Masthead runs={runs} />

        {load.state === "loading" && (
          <div className="runs-grid" aria-busy="true" aria-label="Loading runs">
            {[0, 1, 2].map((k) => (
              <div key={k} className="run-card run-skeleton hud-sheet" style={stagger(k)} />
            ))}
          </div>
        )}

        {load.state === "error" && (
          <div className="runs-empty hud-sheet" role="alert">
            <BrandMark />
            <h2 className="display">The archive is out of reach</h2>
            <p>{load.message}</p>
            <button type="button" className="run-open" onClick={() => setAttempt((a) => a + 1)}>
              Try again
            </button>
          </div>
        )}

        {runs && runs.length === 0 && (
          <div className="runs-empty hud-sheet">
            <BrandMark />
            <h2 className="display">Nothing in the archive yet</h2>
            <p>
              Play a run to the end and it lands here. The server keeps runs while{" "}
              <code>RUNS_DIR</code> is set.
            </p>
            <a className="run-open" href="#/play">
              <PlayIcon />
              Play a run
            </a>
          </div>
        )}

        {runs && runs.length > 0 && (
          <>
            <Toolbar runs={runs} map={map} onMap={setMap} order={order} onOrder={setOrder} />
            <ul className="runs-grid" aria-label="Saved runs">
              {shown.map((r, k) => (
                <li key={r.file}>
                  <RunCard
                    run={r}
                    index={k}
                    lead={k === 0 && shown.length > 1 ? lead : null}
                    now={now}
                    onOpen={() => onOpen(r)}
                  />
                </li>
              ))}
            </ul>
          </>
        )}
      </div>
    </div>
  );
}

/** A saved run, replayed with the game's own scene and HUD; the map and seed are fixed. */
function RunReplay({ saved, onBack }: { saved: SavedRun; onBack: () => void }) {
  const reduceMotion = useReducedMotion();
  const [attempt, setAttempt] = useState(0);
  const load = useJson<RunLog>(`/api/runs/${encodeURIComponent(saved.file)}`, attempt);
  const run = load.state === "ok" ? load.data : null;
  const [playing, setPlaying] = useState(!reduceMotion);
  const [ended, setEnded] = useState(false);
  const [speed, setSpeed] = useState<number>(1);
  const [round, setRound] = useState(0);
  const [grid, setGrid] = useState(false);
  const [now] = useState(() => new Date());
  const when = savedWhen(new Date(saved.modified), now);

  const handleEnd = useCallback(() => {
    setPlaying(false);
    setEnded(true);
  }, []);
  const togglePlay = () => {
    setEnded(false);
    setPlaying((p) => ended || !p);
  };
  const catalog = useMemo(() => (run ? cityCatalog(run) : EMPTY_CITY_CATALOG), [run]);

  return (
    <section
      aria-label={`Replay of the ${mapLabel(saved.map)} run, seed ${saved.digest.seed}`}
      style={{ position: "relative", height: "100%" }}
    >
      <BlobSelectionProvider catalog={catalog}>
        <MapStage
          map={saved.map}
          run={run}
          playing={playing}
          speed={speed}
          showGrid={grid}
          onRound={setRound}
          onEnd={handleEnd}
        />
        <GameHud
          run={run}
          error={load.state === "error" ? load.message : null}
          onRetry={() => setAttempt((a) => a + 1)}
          round={round}
          ended={ended}
          playing={playing}
          onTogglePlay={togglePlay}
          speed={speed}
          onSpeed={setSpeed}
          map={saved.map}
          seed={saved.digest.seed}
          grid={grid}
          onGrid={setGrid}
        />
      </BlobSelectionProvider>
      <nav className="runs-back hud-glass" aria-label="Archive">
        <button type="button" onClick={onBack}>
          <ArrowIcon direction="back" />
          Archive
        </button>
        <span className="runs-back-meta">
          {mapLabel(saved.map)} · Seed {saved.digest.seed} · {when.day}
        </span>
      </nav>
    </section>
  );
}

/** The saved runs: the archive, and a replay of whichever one is open. */
export default function RunsPage() {
  const [open, setOpen] = useState<SavedRun | null>(null);
  return open ? (
    <RunReplay key={open.file} saved={open} onBack={() => setOpen(null)} />
  ) : (
    <RunList onOpen={setOpen} />
  );
}
