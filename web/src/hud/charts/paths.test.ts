/// <reference types="node" />
import assert from "node:assert/strict";
import { describe, test } from "node:test";
import { bandPath, playedDomain, roundAt, stackLayers, ticks } from "./paths.ts";

describe("bandPath", () => {
  test("runs along the top, back along the bottom, and closes", () => {
    assert.equal(
      bandPath([0, 10, 20], [50, 60, 70], 2, 2, 100, 100),
      "M0 50 L50 40 L100 30 L100 80 L50 90 L0 100 Z",
    );
  });

  test("draws nothing past done", () => {
    assert.equal(bandPath([0, 10, 20], [50, 60, 70], 0, 2, 100, 100), "M0 50 L0 100 Z");
  });

  test("an empty series draws nothing", () => {
    assert.equal(bandPath([], [], 3, 10, 100, 100), "");
    assert.equal(bandPath([1], [2], 0, 0, 100, 100), "");
  });
});

describe("stackLayers", () => {
  test("each layer sits on the running total of the ones below", () => {
    assert.deepEqual(
      stackLayers([
        [10, 20],
        [30, 40],
      ]),
      [
        { lower: [0, 0], upper: [10, 20] },
        { lower: [10, 20], upper: [40, 60] },
      ],
    );
  });

  test("no layers, no stack", () => {
    assert.deepEqual(stackLayers([]), []);
  });
});

describe("playedDomain", () => {
  test("reads only the rounds played, rounded up to a ten, at least the floor", () => {
    assert.deepEqual(playedDomain([5, 12, 90], 1), [0, 30]);
    assert.deepEqual(playedDomain([5, 12, 41], 2), [0, 50]);
    assert.deepEqual(playedDomain([], 4), [0, 30]);
    assert.deepEqual(playedDomain([120], 0), [0, 100]);
  });
});

describe("roundAt", () => {
  test("snaps to the nearest round, never past done", () => {
    assert.equal(roundAt(0.5, 50, 50), 25);
    assert.equal(roundAt(0.9, 50, 10), 10);
    assert.equal(roundAt(-1, 50, 10), 0);
    assert.equal(roundAt(0.5, 0, 0), 0);
  });
});

test("ticks include both ends", () => {
  assert.deepEqual(ticks([0, 100], 25), [0, 25, 50, 75, 100]);
  assert.deepEqual(ticks([0, 30], 10), [0, 10, 20, 30]);
});
