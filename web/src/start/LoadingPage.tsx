import { useEffect, useRef } from "react";
import GossipStage from "../scene/GossipStage.tsx";
import FrontPage from "./FrontPage.tsx";
import { STRETCHES, stretchRounds, type Voice } from "./setup.ts";

/**
 * Over the game until its first run arrives. `done` is how many of the run's stretches the server
 * has finished, so the bar shows real progress.
 */
export default function LoadingPage({
  done,
  voice,
  onPrecomputed,
}: {
  done: number;
  voice: Voice;
  /** Gives up on the model and starts again with the ready-made lines. */
  onPrecomputed: () => void;
}) {
  const ai = voice === "ai";
  const heading = useRef<HTMLHeadingElement>(null);
  // Whatever was pressed to get here is gone or covered, so focus moves to the title.
  useEffect(() => heading.current?.focus(), [voice]);
  const status =
    done < STRETCHES ? `Rounds ${stretchRounds(done)} of ${STRETCHES * 10}` : "Hot off the press";
  return (
    <FrontPage
      screen="loading"
      band={
        <>
          <div className="press">
            <p className="press-status" role="status">
              {status}
            </p>
            <div
              className="press-track"
              role="progressbar"
              aria-label="Simulating the town"
              aria-valuemin={0}
              aria-valuemax={STRETCHES}
              aria-valuenow={done}
            >
              {Array.from({ length: STRETCHES }, (_, i) => (
                <span
                  key={i}
                  data-state={i < done ? "done" : i === done ? "printing" : "waiting"}
                />
              ))}
            </div>
          </div>
          {ai && (
            <button type="button" className="front-switch" onClick={onPrecomputed}>
              Use precomputed instead
            </button>
          )}
        </>
      }
    >
      <h1 className="poster display" ref={heading} tabIndex={-1}>
        <span className="poster-line poster-line-1">
          <span>
            Hold <em>the</em> <mark>front page</mark>
          </span>
        </span>
      </h1>
      <p className="loading-deck">
        {ai
          ? "Claude is writing what 100 blobs say. It takes a few minutes."
          : "100 blobs are getting their story straight."}
      </p>
      <div className="front-stage">
        <GossipStage layout="huddle" />
      </div>
    </FrontPage>
  );
}
