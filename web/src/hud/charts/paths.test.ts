/// <reference types="node" />
import assert from "node:assert/strict";
import { describe, test } from "node:test";
import { roundAt, ticks } from "./paths.ts";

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
