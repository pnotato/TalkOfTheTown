import { useCallback, useEffect, useMemo, useState } from "react";
import { flushSync } from "react-dom";
import type { RunLog } from "../generated/types.ts";
import GameHud from "../hud/GameHud.tsx";
import { revealFrom } from "../hud/reveal.ts";
import { MAPS, type MapName } from "../hud/settings.ts";
import { BlobSelectionProvider, useBlobSelection } from "../inspector/BlobSelection.tsx";
import { cityCatalog, EMPTY_CITY_CATALOG } from "../inspector/cityProfiles.ts";
import { useReducedMotion } from "../scene/blobMedia.ts";
import CityScene from "../scene/CityScene.tsx";
import HarbourScene from "../scene/HarbourScene.tsx";
import TownScene from "../scene/TownScene.tsx";
import LoadingPage from "../start/LoadingPage.tsx";
import { optionForTone, type Setup, type Tone, type Voice } from "../start/setup.ts";

const FIRST_SEED = 1;
// A run asks for one announcement every 10 rounds, so a server still asking after this many is
// broken; stop rather than ask forever.
const MAX_ANNOUNCEMENTS = 50;
// Once the first run is in, the loading screen stays this long, so its last step is seen and the
// map behind it can draw everyone before it is shown.
const LOADED_MS = 600;

const UNREACHABLE = "Can't reach the sim server. Start it with make dev.";

/** The server answered, but refused the run; the message says why. */
class RunRefused extends Error {}

/**
 * Plays the run for `seed` to the end, the way the newsroom will: POST the choices so far, and
 * while the sim stops at an announcement with no choice yet, pick one and ask again. Until the
 * newsroom exists, `tone` picks every announcement. Each answer calls `onProgress` with how many
 * announcements it has played out.
 */
async function fetchRun(
  { seed, map, voice, tone }: { seed: number; map: MapName; voice: Voice; tone: Tone },
  signal: AbortSignal,
  onProgress: (played: number) => void,
): Promise<RunLog> {
  const choices: string[] = [];
  while (choices.length <= MAX_ANNOUNCEMENTS) {
    const response = await fetch("/api/run", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ seed, choices, map, voice, tone }),
      signal,
    });
    // The Vite proxy answers 5xx when the Go server is down.
    if (response.status >= 400 && response.status < 500) {
      const body = (await response.json().catch(() => ({}))) as { error?: string };
      throw new RunRefused(body.error ?? `HTTP ${response.status}`);
    }
    if (!response.ok) throw new Error(`HTTP ${response.status}`);
    const run = (await response.json()) as RunLog;
    onProgress(choices.length);
    if (run.next === null) return run;
    choices.push(optionForTone(run.next.options, tone).id);
  }
  throw new RunRefused("the sim kept asking for announcements");
}

/** A saved run, as the server wrote it: nothing is simulated and no model is called. */
async function fetchSavedRun(name: string, signal: AbortSignal): Promise<RunLog> {
  const response = await fetch(`/api/runs/${encodeURIComponent(name)}`, { signal });
  if (response.status === 404) throw new RunRefused("that saved run is gone");
  if (!response.ok) throw new Error(`HTTP ${response.status}`);
  return (await response.json()) as RunLog;
}

/** The map a saved run walked, from its name (runFileName in internal/server). */
function savedRunMap(name: string): MapName {
  const m = /_map-([a-z]+)/.exec(name)?.[1];
  return MAPS.find((x) => x.id === m)?.id ?? "city";
}

type Result = { key: string; run: RunLog } | { key: string; error: string };

/**
 * A map replaying the run, inside the selection provider: it rings the selected blob, makes every
 * blob clickable, and reports what they are doing for the inspector. Every map shares it.
 */
function MapStage({
  map,
  run,
  playing,
  speed,
  showGrid,
  onRound,
  onEnd,
}: {
  map: MapName;
  run: RunLog | null;
  playing: boolean;
  speed: number;
  showGrid: boolean;
  onRound: (round: number) => void;
  onEnd: () => void;
}) {
  const { selectedId, selectBlob, updateActivities } = useBlobSelection();
  const props = {
    run,
    playing,
    speed,
    showGrid,
    onRound,
    onEnd,
    selectedId,
    onSelect: selectBlob,
    onActivities: updateActivities,
  };
  if (map === "town") return <TownScene {...props} />;
  if (map === "harbour") return <HarbourScene {...props} />;
  return <CityScene {...props} />;
}

/**
 * The city replaying a simulated run: the town walks the streets as the sim moved it, and moods
 * change as each round's talk lands. Fetches the run for the seed, then plays it, starting from what
 * the player picked on the setup screen. With `savedRun`, it replays that saved run instead; asking
 * for another seed or map leaves the replay for a new game.
 */
export default function CityPage({
  setup,
  onVoice,
  savedRun,
}: {
  setup: Setup;
  onVoice: (voice: Voice) => void;
  savedRun?: string;
}) {
  const reduceMotion = useReducedMotion();
  const [seed, setSeed] = useState(FIRST_SEED);
  const [attempt, setAttempt] = useState(0);
  const [map, setMap] = useState<MapName>(savedRun ? savedRunMap(savedRun) : setup.map);
  const { voice, tone } = setup;
  const [result, setResult] = useState<Result | null>(null);
  const [playing, setPlaying] = useState(!reduceMotion);
  const [ended, setEnded] = useState(false);
  const [speed, setSpeed] = useState<number>(1);
  const [round, setRound] = useState(0);
  const [grid, setGrid] = useState(true);
  const [progress, setProgress] = useState({ key: "", played: 0 });
  // Whether the loading screen still covers the game: until the first run is here, and again for
  // every run a model writes, which takes minutes.
  const [covered, setCovered] = useState(true);

  const key = `${savedRun ?? seed}/${attempt}/${map}/${voice}`;
  useEffect(() => {
    const controller = new AbortController();
    const onProgress = (played: number) => {
      if (!controller.signal.aborted) setProgress({ key, played });
    };
    const request = savedRun
      ? fetchSavedRun(savedRun, controller.signal)
      : fetchRun({ seed, map, voice, tone }, controller.signal, onProgress);
    request.then(
      (run) => {
        if (!controller.signal.aborted) setResult({ key, run });
      },
      (error: unknown) => {
        if (controller.signal.aborted) return;
        const message =
          error instanceof RunRefused ? `The sim server refused the run: ${error.message}` : null;
        setResult({ key, error: message ?? UNREACHABLE });
      },
    );
    return () => controller.abort();
  }, [key, seed, map, voice, tone, savedRun]);

  // Until the result for this seed, attempt, map and voice arrives, the page is loading.
  const current = result?.key === key ? result : null;
  const run = current && "run" in current ? current.run : null;
  const error = current && "error" in current ? current.error : null;

  const ready = run !== null;
  useEffect(() => {
    if (!covered || !ready) return;
    const timer = setTimeout(
      () => revealFrom(null, () => flushSync(() => setCovered(false))),
      LOADED_MS,
    );
    return () => clearTimeout(timer);
  }, [covered, ready]);
  // A failed run uncovers the game, whose notice says why and offers another try.
  const loading = covered && error === null;

  const handleEnd = useCallback(() => {
    setPlaying(false);
    setEnded(true);
  }, []);
  const togglePlay = () => {
    setEnded(false);
    setPlaying((p) => ended || !p);
  };
  const usePrecomputed = () => onVoice("precomputed");
  const newSeed = () => {
    if (savedRun) {
      location.hash = "#/play";
      return;
    }
    setCovered(voice === "ai");
    setSeed((s) => s + 1);
    setRound(0);
    setEnded(false);
    setPlaying(!reduceMotion);
  };
  const chooseMap = (next: MapName) => {
    if (next === map) return;
    if (savedRun) {
      location.hash = "#/play";
      return;
    }
    setCovered(voice === "ai");
    setMap(next);
    setRound(0);
    setEnded(false);
    setPlaying(!reduceMotion);
  };

  // The inspector's blob directory for this run; empty until the run arrives.
  const catalog = useMemo(() => (run ? cityCatalog(run) : EMPTY_CITY_CATALOG), [run]);

  return (
    <section
      aria-label={`${MAPS.find((m) => m.id === map)?.label ?? "City"} replay`}
      style={{ position: "relative", height: "100%" }}
    >
      {/* While covered, the map sets up behind the loading screen but the run waits to start. */}
      <div inert={loading} style={{ height: "100%" }}>
        <BlobSelectionProvider catalog={catalog}>
          <MapStage
            map={map}
            run={run}
            playing={playing && !loading}
            speed={speed}
            showGrid={grid}
            onRound={setRound}
            onEnd={handleEnd}
          />
          <GameHud
            run={loading ? null : run}
            error={error}
            onRetry={() => setAttempt((a) => a + 1)}
            onPrecomputed={voice === "ai" ? usePrecomputed : undefined}
            round={round}
            ended={ended}
            playing={playing}
            onTogglePlay={togglePlay}
            speed={speed}
            onSpeed={setSpeed}
            map={map}
            onMap={chooseMap}
            seed={savedRun && run ? run.seed : seed}
            onNewSeed={newSeed}
            grid={grid}
            onGrid={setGrid}
          />
        </BlobSelectionProvider>
      </div>
      {loading && (
        <LoadingPage
          done={progress.key === key ? progress.played : 0}
          voice={voice}
          onPrecomputed={usePrecomputed}
        />
      )}
    </section>
  );
}
