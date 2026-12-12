import { useState, useSyncExternalStore } from "react";
import { ArrowIcon, BrandMark } from "./hud/icons.tsx";
import CityPage from "./pages/CityPage.tsx";
import ShapesPage from "./pages/ShapesPage.tsx";
import TownPage from "./pages/TownPage.tsx";
import { DEFAULT_SETUP, type Setup, type Voice } from "./start/setup.ts";
import { replayName } from "./start/savedRuns.ts";
import SavedRunsPage from "./start/SavedRunsPage.tsx";
import StartPage from "./start/StartPage.tsx";

// Pages are switched on location.hash; no router dependency. The game is #/play; the cover (#/) is
// the default for an empty or unknown hash, and #/setup comes between them. The sandboxes are
// developer views, reached from the game's settings.
const SANDBOXES = [
  { hash: "#/town", label: "Town map sandbox", Page: TownPage },
  { hash: "#/shapes", label: "Shapes sandbox", Page: ShapesPage },
];

function subscribeToHash(onChange: () => void) {
  window.addEventListener("hashchange", onChange);
  return () => window.removeEventListener("hashchange", onChange);
}

/** Over a sandbox: which one it is, and the way back to the game. */
function SandboxBar({ label }: { label: string }) {
  return (
    <nav className="sandbox-bar hud-glass" aria-label="Sandbox">
      <a className="sandbox-back" href="#/play">
        <ArrowIcon direction="back" />
        Back to the game
      </a>
      <span className="sandbox-name">
        <BrandMark />
        {label}
      </span>
      <span className="sandbox-tag">Simulated</span>
    </nav>
  );
}

/**
 * The whole window is the stage: each page draws its scene edge to edge and floats its own
 * controls over it. Every page shows the SIMULATED label; the sandboxes say they are sandboxes.
 */
export default function App() {
  const hash = useSyncExternalStore(subscribeToHash, () => location.hash);
  const [setup, setSetup] = useState<Setup>(DEFAULT_SETUP);
  // Who writes the game's lines. Only pressing Start can make it the paid voice, and leaving the game
  // ends that: a reload, a link or the Back button must never start a paid run.
  const [voice, setVoice] = useState<Voice>("precomputed");
  if (voice === "ai" && hash !== "#/play") setVoice("precomputed");
  const chooseVoice = (next: Voice) => {
    setVoice(next);
    setSetup({ ...setup, voice: next });
  };
  const sandbox = SANDBOXES.find((s) => s.hash === hash);
  const replay = replayName(hash);

  return (
    <main className="app" aria-label="Talk of the Town">
      {sandbox ? (
        <>
          <sandbox.Page />
          <SandboxBar label={sandbox.label} />
        </>
      ) : hash === "#/runs" ? (
        <SavedRunsPage />
      ) : replay !== null ? (
        <CityPage key={replay} setup={setup} onVoice={chooseVoice} savedRun={replay} />
      ) : hash === "#/play" ? (
        <CityPage setup={{ ...setup, voice }} onVoice={chooseVoice} />
      ) : (
        <StartPage
          screen={hash === "#/setup" ? "setup" : "cover"}
          setup={setup}
          onSetup={setSetup}
          onStart={(next) => {
            location.hash = "#/play";
            chooseVoice(next);
          }}
        />
      )}
    </main>
  );
}
