/// <reference types="node" />
import assert from "node:assert/strict";
import { describe, test } from "node:test";
import type { RunDigest } from "../generated/types.ts";
import {
  archiveBests,
  dominantFeeling,
  filterRuns,
  finalScores,
  savedWhen,
  signed,
  sortRuns,
  spinOf,
  toneOf,
  type SavedRun,
} from "./archive.ts";

const CALM = { calm: 100, joy: 0, trust: 0, surprise: 0, fear: 0, sadness: 0, anger: 0 };

function saved(file: string, overrides: Partial<SavedRun> & { end?: [number, number] }): SavedRun {
  const [p, i] = overrides.end ?? [50, 20];
  const digest: RunDigest = {
    company: "Outrage AI Company",
    seed: 1,
    perception: [50, p],
    interest: [20, i],
    moments: [],
    mood: CALM,
  };
  return { file, map: "city", modified: "2026-11-29T10:00:00Z", digest, ...overrides };
}

describe("spinOf", () => {
  test("sorts each content gap into the band the docs give it", () => {
    const at = (gap: number) => spinOf({ claimed: 40 + gap, delivered: 40 });
    assert.equal(at(-15), "under");
    assert.equal(at(0), "straight");
    assert.equal(at(10), "polished");
    assert.equal(at(15), "polished");
    assert.equal(at(30), "hyped");
    assert.equal(at(45), "hyped");
  });
});

test("toneOf drops the moment prefix", () => {
  assert.equal(toneOf("m2-honest"), "honest");
  assert.equal(toneOf("m10-bold"), "bold");
  assert.equal(toneOf("plain"), "plain");
});

test("finalScores rounds the end and measures the move from the start", () => {
  assert.deepEqual(finalScores({ perception: [50, 48.2, 61.6], interest: [20.4, 33] }), {
    perception: 62,
    interest: 33,
    perceptionMoved: 12,
    interestMoved: 13,
  });
});

test("signed writes a sign on every change", () => {
  assert.equal(signed(4), "+4");
  assert.equal(signed(-4), "−4");
  assert.equal(signed(0), "±0");
});

describe("dominantFeeling", () => {
  test("is the biggest share", () => {
    assert.deepEqual(dominantFeeling({ ...CALM, calm: 30, anger: 45, joy: 25 }), {
      emotion: "anger",
      percent: 45,
    });
  });
  test("is calm when nothing is felt", () => {
    assert.deepEqual(dominantFeeling({ ...CALM, calm: 0 }), { emotion: "calm", percent: 100 });
  });
});

describe("filter and sort", () => {
  const runs = [
    saved("a", { modified: "2026-11-27T10:00:00Z", end: [70, 30] }),
    saved("b", { modified: "2026-11-29T10:00:00Z", end: [40, 80], map: "town" }),
    saved("c", { modified: "2026-11-28T10:00:00Z", end: [70, 50] }),
  ];
  const files = (rs: SavedRun[]) => rs.map((r) => r.file);

  test("filters by map", () => {
    assert.deepEqual(files(filterRuns(runs, "city")), ["a", "c"]);
    assert.deepEqual(files(filterRuns(runs, "all")), ["a", "b", "c"]);
  });
  test("sorts newest first, and by score with the newest winning ties", () => {
    assert.deepEqual(files(sortRuns(runs, "newest")), ["b", "c", "a"]);
    assert.deepEqual(files(sortRuns(runs, "perception")), ["c", "a", "b"]);
    assert.deepEqual(files(sortRuns(runs, "interest")), ["b", "c", "a"]);
  });
  test("finds the best of each score", () => {
    assert.deepEqual(archiveBests(runs), { perception: 70, interest: 80 });
    assert.equal(archiveBests([]), null);
  });
});

describe("savedWhen", () => {
  const now = new Date(2026, 10, 29, 15, 0);
  test("says today and yesterday", () => {
    assert.equal(savedWhen(new Date(2026, 10, 29, 9, 5), now, "en-CA").day, "Today");
    assert.equal(savedWhen(new Date(2026, 10, 28, 23, 59), now, "en-CA").day, "Yesterday");
  });
  test("gives older dates, with the year only when it differs", () => {
    assert.equal(savedWhen(new Date(2026, 10, 2), now, "en-CA").day, "Nov 2");
    assert.equal(savedWhen(new Date(2025, 10, 2), now, "en-CA").day, "Nov 2, 2025");
  });
});
