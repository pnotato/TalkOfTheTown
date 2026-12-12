import { useEffect, useState } from "react";
import { ArrowIcon } from "../hud/icons.tsx";
import { MAPS } from "../hud/settings.ts";
import FrontPage from "./FrontPage.tsx";
import { replayHash, type SavedRun } from "./savedRuns.ts";

/** "m2-bold" reads as "bold": the tone the player picked at that announcement. */
const tone = (optionId: string) => optionId.replace(/^m\d+-/, "");

type State = { runs: SavedRun[] } | { error: string } | null;

/** The saved runs menu: every finished run the server kept, newest first, each one to replay. */
export default function SavedRunsPage() {
  const [state, setState] = useState<State>(null);
  useEffect(() => {
    const controller = new AbortController();
    fetch("/api/runs", { signal: controller.signal })
      .then((r) => (r.ok ? (r.json() as Promise<SavedRun[]>) : Promise.reject(new Error())))
      .then(
        (runs) => setState({ runs }),
        () => {
          if (!controller.signal.aborted) setState({ error: "Can't reach the sim server." });
        },
      );
    return () => controller.abort();
  }, []);

  return (
    <FrontPage
      screen="setup"
      band={
        <a className="front-back" href="#/">
          <ArrowIcon direction="back" />
          Back
        </a>
      }
    >
      <div className="brief saved-runs">
        <h1 className="display">Back issues</h1>
        <h2>Saved runs</h2>
        {state === null && <p>Loading…</p>}
        {state && "error" in state && <p role="alert">{state.error}</p>}
        {state && "runs" in state && state.runs.length === 0 && (
          <p>No saved runs yet. Play one to the end and it lands here.</p>
        )}
        {state && "runs" in state && state.runs.length > 0 && (
          <ul className="saved-runs-list">
            {state.runs.map((r) => (
              <li key={r.name}>
                <a href={replayHash(r.name)}>
                  <span className="display">
                    Seed {r.seed} · {MAPS.find((m) => m.id === r.map)?.label ?? r.map}
                  </span>
                  <span className="pick-note">
                    {r.choices.map(tone).join(" → ") || "No announcements"} ·{" "}
                    {r.ai ? "AI-generated" : "Precomputed"} · {new Date(r.saved).toLocaleString()}
                  </span>
                </a>
              </li>
            ))}
          </ul>
        )}
      </div>
    </FrontPage>
  );
}
