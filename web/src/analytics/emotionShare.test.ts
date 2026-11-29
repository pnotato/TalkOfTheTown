/// <reference types="node" />
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { describe, test } from "node:test";
import type { EmotionLog, Emotions, RunLog } from "../generated/types.ts";
import { EMOTIONS } from "../scene/blobMood.ts";
import { angerShare, EMOTION_STACK, emotionShares, type EmotionRun } from "./emotionShare.ts";

const CALM: Emotions = { calm: 100, joy: 0, trust: 0, surprise: 0, fear: 0, sadness: 0, anger: 0 };

/** A round's log from each blob's mix. */
function log(mixes: Emotions[]): EmotionLog {
  return {
    calm: mixes.map((m) => m.calm),
    joy: mixes.map((m) => m.joy),
    trust: mixes.map((m) => m.trust),
    surprise: mixes.map((m) => m.surprise),
    fear: mixes.map((m) => m.fear),
    sadness: mixes.map((m) => m.sadness),
    anger: mixes.map((m) => m.anger),
  };
}

function run(): EmotionRun {
  return {
    town: { blobs: [{ emotions: CALM }, { emotions: CALM }, { emotions: CALM }] },
    rounds: [
      {
        // Rounded to whole percent, as the sim logs them: these add up to 99, 101 and 100.
        emotions: log([
          { ...CALM, calm: 33, anger: 33, joy: 33 },
          { ...CALM, calm: 20, anger: 41, fear: 40 },
          { ...CALM, calm: 50, surprise: 50 },
        ]),
      },
      {
        emotions: log([
          { ...CALM, calm: 10, anger: 60, trust: 30 },
          { ...CALM, calm: 40, anger: 40, sadness: 20 },
          { ...CALM, calm: 0, joy: 100 },
        ]),
      },
    ],
  };
}

describe("emotionShares", () => {
  test("every round's shares add up to 100", () => {
    const shares = emotionShares(run());
    for (let k = 0; k < 3; k++) {
      const total = EMOTIONS.reduce((sum, e) => sum + shares[e][k], 0);
      assert.ok(Math.abs(total - 100) < 1e-9, `round ${k}: ${total}`);
    }
  });

  test("the town starts all calm, and later rounds share by total emotion", () => {
    const shares = emotionShares(run());
    assert.equal(shares.calm[0], 100);
    assert.equal(shares.anger[0], 0);
    assert.ok(Math.abs(shares.anger[2] - 100 / 3) < 1e-9);
    assert.ok(Math.abs(shares.joy[2] - 100 / 3) < 1e-9);
  });

  test("an empty or loading run gives empty series without throwing", () => {
    const shares = emotionShares({ town: { blobs: [] }, rounds: [] });
    assert.ok(EMOTIONS.every((e) => shares[e].length === 0));
    assert.deepEqual(angerShare({ town: { blobs: [] }, rounds: [] }), []);
  });

  test("the stack holds every emotion once", () => {
    assert.deepEqual([...EMOTION_STACK].sort(), [...EMOTIONS].sort());
  });
});

describe("angerShare", () => {
  test("counts blobs whose strongest feeling is anger, calm winning ties", () => {
    // Round 1: blob 0 ties calm, anger and joy (calm wins); blob 1 is angriest.
    // Round 2: blob 0 is angriest; blob 1 ties calm and anger (calm wins).
    assert.deepEqual(angerShare(run()), [0, 100 / 3, 100 / 3]);
  });
});

test("the golden run's emotion shares add up to 100 every round", () => {
  const url = new URL("../../../internal/sim/testdata/golden_run.json", import.meta.url);
  const golden = JSON.parse(readFileSync(url, "utf8")) as RunLog;
  const shares = emotionShares(golden);
  assert.equal(shares.calm.length, golden.rounds.length + 1);
  shares.calm.forEach((_, k) => {
    const total = EMOTIONS.reduce((sum, e) => sum + shares[e][k], 0);
    assert.ok(Math.abs(total - 100) < 1e-9, `round ${k}: ${total}`);
  });
  assert.equal(angerShare(golden).length, golden.rounds.length + 1);
});
