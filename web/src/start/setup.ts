// What the player picks before a run: who writes the blobs' lines, how bold the company's
// announcements are, and the map. Pure data and maths, so the screens and the tests share it.
import type { MapName } from "../hud/settings.ts";
import type { Mood } from "../scene/blobMood.ts";

/** Who writes what the blobs say: ready-made lines, or a model (the server decides if it has one). */
export type Voice = "precomputed" | "ai";

/** How far the company's announcements oversell what it ships. */
export type Tone = "honest" | "upbeat" | "hyped";

export type Setup = { voice: Voice; tone: Tone; map: MapName };

/**
 * What a run starts from when nobody picked: opening the game's link, or reloading it. Never the
 * paid voice, so a reload can't spend money nobody asked to spend.
 */
export const DEFAULT_SETUP: Setup = { voice: "precomputed", tone: "honest", map: "city" };

/** Each tone as the same news told louder (headlines from the sim's own announcements). */
export const TONES: readonly {
  id: Tone;
  label: string;
  headline: string;
  note: string;
  /** How the blobs on the start screen take it. */
  reaction: Mood;
}[] = [
  {
    id: "honest",
    label: "Honest",
    headline: "TalkBot can now book appointments",
    note: "Slow, but it lasts.",
    reaction: "smile",
  },
  {
    id: "upbeat",
    label: "Upbeat",
    headline: "TalkBot does your errands",
    note: "A little shine.",
    reaction: "o",
  },
  {
    id: "hyped",
    label: "Hyped",
    headline: "TalkBot runs your life!",
    note: "Huge, until it ships.",
    reaction: "angry",
  },
];

/**
 * The announcement a tone makes. The sim lists the options from the mildest claim to the boldest:
 * honest takes the one closest to what will ship, hyped the last, and upbeat the middle one (the
 * bolder of two middles).
 */
export function optionForTone<T extends { claimed: number; delivered: number }>(
  options: readonly T[],
  tone: Tone,
): T {
  const last = options.length - 1;
  if (tone === "hyped") return options[last];
  if (tone === "upbeat") return options[Math.ceil(last / 2)];
  const gap = (o: T) => Math.abs(o.claimed - o.delivered);
  return options.reduce((best, o) => (gap(o) < gap(best) ? o : best));
}

/** A run is simulated a stretch at a time, one per announcement. */
export const STRETCHES = 5;
const ROUNDS_PER_STRETCH = 10;

/** The rounds in stretch `i`, counted from 1: "1–10". */
export function stretchRounds(i: number): string {
  return `${i * ROUNDS_PER_STRETCH + 1}–${(i + 1) * ROUNDS_PER_STRETCH}`;
}
