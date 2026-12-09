import assert from "node:assert/strict";
import { test } from "node:test";
import { EMOTIONS } from "../scene/blobMood.ts";
import {
  type DemographicRun,
  firstHeard,
  MOOD_GROUPS,
  moodMix,
  sourceMix,
} from "./demographics.ts";

const CALM = { calm: 100, joy: 0, trust: 0, surprise: 0, fear: 0, sadness: 0, anger: 0 };
const none = [0, 0, 0, 0];
const emotions = {
  calm: [100, 50, 0, 100],
  joy: none,
  trust: none,
  surprise: none,
  fear: none,
  sadness: none,
  anger: [0, 50, 100, 0],
};
const talk = (f: number, to: number[]) => ({ f, to, p: false });
const RUN: DemographicRun = {
  town: { blobs: [0, 1, 2, 3].map(() => ({ emotions: CALM })) },
  moments: [{ round: 0 }, { round: 2 }],
  rounds: [
    { emotions, co: [0], events: [talk(0, [1]), { f: 1, to: [0, 2], p: true }] },
    { emotions, events: [{ f: 3, to: [1], p: false, s: true }, talk(0, [2])] },
    { emotions, co: [2], events: [talk(2, [3])] },
  ],
};

test("the moods hold every emotion once", () => {
  const all: string[] = Object.values(MOOD_GROUPS).flat();
  assert.deepEqual(all.sort(), [...EMOTIONS].sort());
});

test("a group's mood averages its members, and starts calm", () => {
  assert.deepEqual(moodMix(RUN, [1, 2], 0), { upset: 0, neutral: 100, happy: 0 });
  assert.deepEqual(moodMix(RUN, [1, 2], 1), { upset: 75, neutral: 25, happy: 0 });
  assert.equal(moodMix(RUN, [], 1), null);
});

test("only a blob's first hearing of each story counts", () => {
  const [a, b] = firstHeard(RUN, 3);
  assert.deepEqual(Object.fromEntries(a), { 0: "company", 1: "mouth", 2: "social", 3: "social" });
  assert.deepEqual(Object.fromEntries(b), { 2: "company", 3: "mouth" });
});

test("nothing past the rounds played is read", () => {
  assert.deepEqual(firstHeard(RUN, 0), []);
  const played = firstHeard(RUN, 1);
  assert.equal(played.length, 1);
  assert.equal(played[0].has(3), false);
});

test("a group's sources are shared over every story", () => {
  const mix = sourceMix(firstHeard(RUN, 3), [2, 3]);
  assert.deepEqual(mix, { mouth: 25, social: 50, company: 25 });
  assert.equal(sourceMix([], [1]), null);
});
