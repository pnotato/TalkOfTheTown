import { useEffect, useState } from "react";
import { MAPS } from "../hud/settings.ts";
import { claimLabel, replayHash, type SavedRun } from "./savedRuns.ts";

/**
 * The precomputed voice's other way in: replay a run the server saved, with the claims the company
 * made in it. A replay simulates nothing and calls no model. Hidden while there are none.
 */
export default function SavedRuns() {
  const [runs, setRuns] = useState<SavedRun[]>([]);
  useEffect(() => {
    const controller = new AbortController();
    fetch("/api/runs", { signal: controller.signal })
      .then((r) => (r.ok ? (r.json() as Promise<SavedRun[]>) : []))
      .then(setRuns)
      // No server, no saved runs.
      .catch(() => {});
    return () => controller.abort();
  }, []);
  if (runs.length === 0) return null;

  return (
    <details className="desk-saved">
      <summary className="display">Or replay a saved run ({runs.length})</summary>
      <ul className="saved-runs-list">
        {runs.map((r) => (
          <li key={r.name}>
            <a href={replayHash(r.name)}>
              <span className="saved-run-title display">
                Seed {r.seed} · {MAPS.find((m) => m.id === r.map)?.label ?? r.map}
              </span>
              <span className="pick-note">
                {r.ai ? "AI-generated" : "Precomputed"} · {new Date(r.saved).toLocaleString()}
              </span>
              <ol className="saved-run-claims">
                {r.claims.map((c) => (
                  <li key={c.optionId} data-tone={c.tone}>
                    <span className="saved-run-tone">{claimLabel(c.tone)}</span> {c.headline}
                  </li>
                ))}
              </ol>
            </a>
          </li>
        ))}
      </ul>
    </details>
  );
}
