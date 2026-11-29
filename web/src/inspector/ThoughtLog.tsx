import { type MouseEvent, useMemo, useRef } from "react";
import {
  type Thought,
  type ThoughtFactors,
  factorChips,
  hasThoughtData,
  signed,
  thoughtsFor,
} from "../analytics/thoughtLog.ts";
import type { RunLog } from "../generated/types.ts";
import { useBlobSelection } from "./BlobSelection.tsx";

/** How each kind of entry starts, before the other blob's name. */
const LEAD: Record<Thought["kind"], string> = {
  heard: "Heard from",
  read: "Read a post by",
  scrolled: "Scrolled to a post by",
  told: "Told",
  posted: "Posted for",
};

/** A blob named in the log; pressing it selects that blob and takes the camera there. */
function NameButton({
  id,
  onGo,
}: {
  id: number;
  onGo: (id: number, viaKeyboard: boolean) => void;
}) {
  const { catalog } = useBlobSelection();
  const name = catalog.get(id)?.name ?? `Blob ${id}`;
  return (
    <button
      type="button"
      className="thought-name"
      // A click from the keyboard (Enter or Space) has no pointer position: its `detail` is 0.
      onClick={(event: MouseEvent<HTMLButtonElement>) => onGo(id, event.detail === 0)}
    >
      {name}
    </button>
  );
}

function ScoreChip({
  value,
  tone,
}: {
  value: number | undefined;
  tone: "perception" | "interest";
}) {
  // The log rounds to 0.1, so anything that shows as 0.0 didn't move the score.
  if (value === undefined || Math.abs(value) < 0.05) return null;
  return (
    <span className={`thought-chip thought-chip-${tone}`} data-sign={value < 0 ? "down" : "up"}>
      {signed(value)} {tone}
    </span>
  );
}

/** Why the scores moved ("×2 trust", "capped"). Draws nothing for logs without factors. */
function FactorChips({ factors }: { factors: ThoughtFactors | undefined }) {
  const chips = factorChips(factors);
  if (chips.length === 0) return null;
  return (
    <ul className="thought-factors" aria-label="Why" role="list">
      {chips.map((chip) => (
        <li key={chip} className="thought-chip thought-chip-factor">
          {chip}
        </li>
      ))}
    </ul>
  );
}

function Entry({
  thought,
  onGo,
}: {
  thought: Thought;
  onGo: (id: number, viaKeyboard: boolean) => void;
}) {
  const group = thought.kind === "posted";
  return (
    <li className="thought" data-kind={thought.kind}>
      <div className="thought-head">
        <span className="thought-round">R{thought.round + 1}</span>
        <span className="thought-lead">
          {LEAD[thought.kind]}{" "}
          {group ? (
            `${thought.others.length} ${thought.others.length === 1 ? "reader" : "readers"}`
          ) : (
            <NameButton id={thought.others[0]} onGo={onGo} />
          )}
        </span>
      </div>
      {thought.words && <q className="thought-words">{thought.words}</q>}
      {thought.thought && <p className="thought-mind">{thought.thought}</p>}
      {(thought.dp !== undefined || thought.di !== undefined || thought.factors) && (
        <div className="thought-chips">
          <ScoreChip value={thought.dp} tone="perception" />
          <ScoreChip value={thought.di} tone="interest" />
          <FactorChips factors={thought.factors} />
        </div>
      )}
    </li>
  );
}

/**
 * The selected blob's thought log: what it heard, read, told and posted so far, newest first.
 * It replays the RunLog's events and never shows a round that hasn't played. Score changes are the
 * sim's recorded dp/di; nothing is computed here.
 */
export default function ThoughtLog({
  run,
  round,
  blobId,
}: {
  run: RunLog;
  /** The playing round index; nothing later is shown. */
  round: number;
  blobId: number;
}) {
  const { focusBlob } = useBlobSelection();
  const summary = useRef<HTMLElement>(null);
  const thoughts = useMemo(() => thoughtsFor(run, blobId, round).reverse(), [run, blobId, round]);
  const telemetry = hasThoughtData(run);

  // The pressed name goes away with this blob's log, so a keyboard user lands on the summary,
  // which stays, instead of dropping to the page.
  function go(id: number, viaKeyboard: boolean) {
    if (viaKeyboard) summary.current?.focus();
    focusBlob(id);
  }

  return (
    <details className="thoughts">
      <summary ref={summary} className="thoughts-summary">
        <span>Thought log</span>
        <span className="thoughts-count">
          {thoughts.length} {thoughts.length === 1 ? "entry" : "entries"}
        </span>
      </summary>
      {!telemetry && (
        <p className="thoughts-note">
          No thought data in this log, so why scores moved is not shown.
        </p>
      )}
      {thoughts.length === 0 ? (
        <p className="thoughts-empty">Nothing heard or said yet.</p>
      ) : (
        <ol className="thoughts-list" aria-label="Newest first">
          {thoughts.map((thought) => (
            <Entry key={thought.key} thought={thought} onGo={go} />
          ))}
        </ol>
      )}
    </details>
  );
}
