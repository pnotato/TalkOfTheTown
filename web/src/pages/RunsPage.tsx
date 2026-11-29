import { useCallback, useEffect, useMemo, useState } from "react";
import type { RunLog } from "../generated/types.ts";
import GameHud from "../hud/GameHud.tsx";
import { ArrowIcon, BrandMark } from "../hud/icons.tsx";
import { MAPS, type MapName } from "../hud/settings.ts";
import { BlobSelectionProvider } from "../inspector/BlobSelection.tsx";
import { cityCatalog, EMPTY_CITY_CATALOG } from "../inspector/cityProfiles.ts";
import { useReducedMotion } from "../scene/blobMedia.ts";
import MapStage from "./MapStage.tsx";
import "./runs.css";

/** One saved run, as GET /api/runs lists it. */
type RunSummary = {
  file: string;
  map: MapName;
  seed: number;
  choices: string[];
  modified: string;
};

type Load<T> =
  { state: "loading" } | { state: "error"; message: string } | { state: "ok"; data: T };

const UNREACHABLE = "Can't reach the sim server. Start it with make dev.";

/** Fetches JSON from `url` into a Load, starting over whenever `url` or `attempt` changes. */
function useJson<T>(url: string | null, attempt: number): Load<T> {
  const [result, setResult] = useState<{ key: string; load: Load<T> } | null>(null);
  const key = `${url}/${attempt}`;
  useEffect(() => {
    if (url === null) return;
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

const when = new Intl.DateTimeFormat(undefined, { dateStyle: "medium", timeStyle: "short" });

/** A choice id like "m2-honest" reads as "honest". */
function choiceLabel(id: string): string {
  return id.replace(/^m\d+-/, "");
}

function RunList({ onOpen }: { onOpen: (run: RunSummary) => void }) {
  const [attempt, setAttempt] = useState(0);
  const runs = useJson<RunSummary[]>("/api/runs", attempt);

  return (
    <div className="runs-page">
      <section className="runs-panel hud-sheet" aria-labelledby="runs-title">
        <header className="runs-head">
          <a className="sandbox-back" href="#/play">
            <ArrowIcon direction="back" />
            Back to the game
          </a>
          <h1 id="runs-title" className="display">
            <BrandMark />
            Past runs
          </h1>
          <p>Every finished run the server saved, newest first. Pick one to replay it.</p>
        </header>

        {runs.state === "loading" && <p className="runs-note">Loading runs…</p>}
        {runs.state === "error" && (
          <p className="runs-note" role="alert">
            {runs.message}{" "}
            <button type="button" className="hud-button" onClick={() => setAttempt((a) => a + 1)}>
              Retry
            </button>
          </p>
        )}
        {runs.state === "ok" && runs.data.length === 0 && (
          <p className="runs-note">
            No saved runs yet. Finish a run in the game, with <code>RUNS_DIR</code> set, and it
            shows up here.
          </p>
        )}
        {runs.state === "ok" && runs.data.length > 0 && (
          <ul className="runs-list">
            {runs.data.map((r) => (
              <li key={r.file}>
                <button type="button" className="run-row" onClick={() => onOpen(r)}>
                  <span className="run-when">{when.format(new Date(r.modified))}</span>
                  <span className="run-meta">
                    {MAPS.find((m) => m.id === r.map)?.label ?? r.map} · seed {r.seed}
                  </span>
                  <span className="run-choices">
                    {r.choices.map((c, k) => (
                      <span key={k} className="run-chip">
                        {choiceLabel(c)}
                      </span>
                    ))}
                  </span>
                  <ArrowIcon direction="out" />
                </button>
              </li>
            ))}
          </ul>
        )}
      </section>
    </div>
  );
}

/** A saved run, replayed with the game's own scene and HUD; the map and seed are fixed. */
function RunReplay({ summary, onBack }: { summary: RunSummary; onBack: () => void }) {
  const reduceMotion = useReducedMotion();
  const [attempt, setAttempt] = useState(0);
  const load = useJson<RunLog>(`/api/runs/${encodeURIComponent(summary.file)}`, attempt);
  const run = load.state === "ok" ? load.data : null;
  const [playing, setPlaying] = useState(!reduceMotion);
  const [ended, setEnded] = useState(false);
  const [speed, setSpeed] = useState<number>(1);
  const [round, setRound] = useState(0);
  const [grid, setGrid] = useState(false);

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
      aria-label={`Replay of ${summary.file}`}
      style={{ position: "relative", height: "100%" }}
    >
      <BlobSelectionProvider catalog={catalog}>
        <MapStage
          map={summary.map}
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
          map={summary.map}
          seed={summary.seed}
          grid={grid}
          onGrid={setGrid}
        />
      </BlobSelectionProvider>
      <button type="button" className="runs-back sandbox-back" onClick={onBack}>
        <ArrowIcon direction="back" />
        All runs
      </button>
    </section>
  );
}

/** The saved runs: a list, and a replay of whichever one is open. */
export default function RunsPage() {
  const [open, setOpen] = useState<RunSummary | null>(null);
  return open ? (
    <RunReplay key={open.file} summary={open} onBack={() => setOpen(null)} />
  ) : (
    <RunList onOpen={setOpen} />
  );
}
