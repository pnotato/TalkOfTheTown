// Geometry the dashboard charts share, on top of the playback bar's sparkPath and sparkArea: a band
// between two lines, a stack of bands, and which round a
// pointer is over. Pure maths, so the tests can check it without a browser.
import type { PulseDomain } from "../timeline.ts";

function clamp(value: number, low: number, high: number) {
  return Math.min(Math.max(value, low), high);
}

const twoPlaces = (n: number) => Math.round(n * 100) / 100;

/**
 * A closed SVG path between `lower` and `upper` over rounds 0..done: along the top left to right,
 * then back along the bottom. x spreads `total` rounds across `width`; `domain` maps onto `height`.
 * Nothing past `done` is drawn.
 */
export function bandPath(
  lower: readonly number[],
  upper: readonly number[],
  done: number,
  total: number,
  width: number,
  height: number,
  domain: PulseDomain = [0, 100],
): string {
  const last = Math.min(done, lower.length - 1, upper.length - 1);
  const [low, high] = domain;
  if (last < 0 || total <= 0 || high <= low) return "";
  const x = (k: number) => twoPlaces((k / total) * width);
  const y = (v: number) =>
    twoPlaces(height - ((clamp(v, low, high) - low) / (high - low)) * height);
  const top: string[] = [];
  const bottom: string[] = [];
  for (let k = 0; k <= last; k++) {
    top.push(`${k === 0 ? "M" : "L"}${x(k)} ${y(upper[k])}`);
    bottom.push(`L${x(last - k)} ${y(lower[last - k])}`);
  }
  return `${top.join(" ")} ${bottom.join(" ")} Z`;
}

/**
 * Piles `layers` (each a series of shares) on top of each other: for each layer, the running total
 * beneath it and the running total including it, round by round.
 */
export function stackLayers(layers: readonly (readonly number[])[]): {
  lower: number[];
  upper: number[];
}[] {
  const length = Math.min(...layers.map((l) => l.length));
  if (layers.length === 0 || !Number.isFinite(length)) return [];
  const floor = Array.from({ length }, () => 0);
  return layers.map((layer) => {
    const lower = [...floor];
    for (let k = 0; k < length; k++) floor[k] += layer[k];
    return { lower, upper: [...floor] };
  });
}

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
