// Geometry the dashboard charts share: axis ticks, and which round a pointer is over. Pure maths, so
// the tests can check it without a browser.
import type { PulseDomain } from "../timeline.ts";

function clamp(value: number, low: number, high: number) {
  return Math.min(Math.max(value, low), high);
}

const twoPlaces = (n: number) => Math.round(n * 100) / 100;

/** The round whose point is nearest `share` (0–1) across a chart of `total` rounds, up to `done`. */
export function roundAt(share: number, total: number, done: number): number {
  if (total <= 0) return 0;
  return clamp(Math.round(share * total), 0, Math.max(0, Math.min(done, total)));
}

/** Evenly spaced tick values across `domain`, `step` apart, including both ends. */
export function ticks(domain: PulseDomain, step: number): number[] {
  const [low, high] = domain;
  if (step <= 0 || high < low) return [];
  const out: number[] = [];
  for (let v = low; v <= high + 1e-9; v += step) out.push(twoPlaces(v));
  return out;
}
