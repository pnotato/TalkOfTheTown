import { type MouseEvent, useEffect, useRef, useState } from "react";
import { ArrowIcon, ChatIcon, CheckIcon, MegaphoneIcon, PackageIcon } from "../hud/icons.tsx";
import { revealFrom } from "../hud/reveal.ts";
import { MAPS } from "../hud/settings.ts";
import type { Mood } from "../scene/blobMood.ts";
import GossipStage from "../scene/GossipStage.tsx";
import FrontPage from "./FrontPage.tsx";
import { type Setup, TONES, type Voice } from "./setup.ts";

const STEPS = [
  { Icon: MegaphoneIcon, text: "A company makes a big announcement." },
  { Icon: ChatIcon, text: "100 blobs pass it on, and twist it." },
  { Icon: PackageIcon, text: "Overpromise, and the town turns on you." },
];

const VOICES: readonly { id: Voice; label: string; note: string }[] = [
  { id: "precomputed", label: "Precomputed", note: "Ready-made lines. Instant and free." },
  { id: "ai", label: "AI-generated", note: "Claude writes every line. Takes a few minutes." },
];

const FORM_ID = "setup-form";

// How long the blobs react to a tone before they go back to gossiping.
const REACTION_MS = 2000;

/** Whether the server can write the blobs' lines with a model; null until it answers for `screen`. */
function useAiVoice(screen: string): boolean | null {
  const [ai, setAi] = useState<boolean | null>(null);
  useEffect(() => {
    const controller = new AbortController();
    fetch("/api/voices", { signal: controller.signal })
      .then((response) => (response.ok ? response.json() : { ai: false }))
      .then((body: { ai?: boolean }) => setAi(body.ai === true))
      // No answer is the same as no model.
      .catch(() => {
        if (!controller.signal.aborted) setAi(false);
      });
    return () => controller.abort();
  }, [screen]);
  return ai;
}

/** Opens a page of the app from a link to it, spreading out from the link. */
function openFrom(event: MouseEvent<HTMLAnchorElement>) {
  // A new tab or window is the browser's business.
  if (event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) return;
  event.preventDefault();
  const { hash } = event.currentTarget;
  // A second press while the first is under way.
  if (hash === location.hash) return;
  revealFrom(
    event.currentTarget,
    () =>
      new Promise((resolve) => {
        window.addEventListener("hashchange", () => resolve(), { once: true });
        location.hash = hash;
      }),
  );
}

/**
 * The two screens before the game: the cover, and the setup. They are one component so that one
 * set of blobs stays on stage and walks from the first to the second.
 */
export default function StartPage({
  screen,
  setup,
  onSetup,
  onStart,
}: {
  screen: "cover" | "setup";
  setup: Setup;
  onSetup: (setup: Setup) => void;
  onStart: (voice: Voice) => void;
}) {
  const ai = useAiVoice(screen);
  // A server without a model can't have it picked, even if it had one last time.
  const voice = ai ? setup.voice : "precomputed";
  const [reaction, setReaction] = useState<Mood | null>(null);
  const heading = useRef<HTMLHeadingElement>(null);

  // Changing screen removes the control that did it, so focus moves to the new screen's title.
  useEffect(() => heading.current?.focus(), [screen]);

  useEffect(() => {
    if (!reaction) return;
    const timer = setTimeout(() => setReaction(null), REACTION_MS);
    return () => clearTimeout(timer);
  }, [reaction]);

  const cover = screen === "cover";
  return (
    <FrontPage
      screen={screen}
      band={
        cover ? (
          <>
            <p className="front-deck">
              You make the announcement. <strong>100 blobs do the rest.</strong>
            </p>
            <a className="front-go" href="#/setup" onClick={openFrom}>
              Read all about it
              <span className="front-go-arrow" aria-hidden>
                <ArrowIcon direction="forward" />
              </span>
            </a>
          </>
        ) : (
          <>
            <a className="front-back" href="#/">
              <ArrowIcon direction="back" />
              Back
            </a>
            <button type="submit" form={FORM_ID} className="front-go">
              Start the rumour
              <span className="front-go-arrow" aria-hidden>
                <ArrowIcon direction="forward" />
              </span>
            </button>
          </>
        )
      }
    >
      {cover ? (
        <h1 key="cover" className="poster display" ref={heading} tabIndex={-1}>
          <span className="poster-line poster-line-1">
            <span>What’s going on</span>
          </span>{" "}
          <span className="poster-line poster-line-2">
            <span>
              <span className="poster-small">
                with <span>the</span>
              </span>{" "}
              <mark>
                talk <em>of the</em> town?
              </mark>
            </span>
          </span>
        </h1>
      ) : (
        <div key="setup" className="brief">
          <h1 className="display" ref={heading} tabIndex={-1}>
            Before we <br />
            go to print
          </h1>
          <ol className="steps">
            {STEPS.map(({ Icon, text }) => (
              <li key={text}>
                <span className="headline-icon" aria-hidden>
                  <Icon />
                </span>
                <span>{text}</span>
              </li>
            ))}
          </ol>
        </div>
      )}
      <div key="stage" className="front-stage">
        <GossipStage layout={cover ? "line" : "huddle"} reaction={cover ? null : reaction} />
      </div>
      {!cover && (
        <form
          key="desk"
          id={FORM_ID}
          className="desk"
          onSubmit={(event) => {
            event.preventDefault();
            onStart(voice);
          }}
        >
          <fieldset className="desk-voices">
            <legend className="display">Who writes the gossip?</legend>
            {VOICES.map(({ id, label, note }) => {
              const off = id === "ai" && !ai;
              const why = id === "ai" && ai === false ? "Not switched on for this server." : note;
              return (
                <label key={id} className="pick">
                  <input
                    type="radio"
                    name="voice"
                    value={id}
                    checked={voice === id}
                    disabled={off}
                    onChange={() => onSetup({ ...setup, voice: id })}
                  />
                  <span className="pick-title display">{label}</span>
                  <span className="pick-note">{why}</span>
                  {id === "precomputed" && (
                    <a
                      className="pick-link"
                      href="#/runs"
                      aria-label="Saved runs"
                      title="Saved runs"
                    >
                      <ArrowIcon direction="forward" />
                    </a>
                  )}
                  <Stamp />
                </label>
              );
            })}
          </fieldset>

          <fieldset className="desk-tones">
            <legend className="display">How loud is the news?</legend>
            {TONES.map(({ id, label, headline, note, reaction: mood }) => (
              <label
                key={id}
                className="pick"
                data-tone={id}
                onPointerEnter={() => setReaction(mood)}
              >
                <input
                  type="radio"
                  name="tone"
                  value={id}
                  checked={setup.tone === id}
                  onFocus={() => setReaction(mood)}
                  onChange={() => {
                    setReaction(mood);
                    onSetup({ ...setup, tone: id });
                  }}
                />
                <span className="pick-headline display" aria-hidden>
                  {headline}
                </span>
                <span className="pick-foot">
                  <span className="pick-title display">{label}</span>{" "}
                  <span className="pick-note">{note}</span>
                </span>
                <Stamp />
              </label>
            ))}
          </fieldset>

          <fieldset className="desk-maps">
            <legend className="display">Where?</legend>
            {MAPS.map(({ id, label }) => (
              <label key={id} className="pick">
                <input
                  type="radio"
                  name="map"
                  value={id}
                  checked={setup.map === id}
                  onChange={() => onSetup({ ...setup, map: id })}
                />
                <img src={`/maps/${id}.webp`} alt="" draggable={false} />
                <span className="pick-title display">{label}</span>
                <Stamp />
              </label>
            ))}
          </fieldset>
        </form>
      )}
    </FrontPage>
  );
}

/** The mark on whichever choice is picked. */
function Stamp() {
  return (
    <span className="pick-stamp" aria-hidden>
      <CheckIcon />
    </span>
  );
}
