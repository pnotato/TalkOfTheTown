import assert from "node:assert/strict";
import { test } from "node:test";
import { storiesAt, type StoryRun } from "./stories.ts";

const spread = (p50: number, n = 5) => ({ n, p10: p50 - 5, p50, p90: p50 + 5 });
const moment = (id: string, round: number) => ({
  id,
  round,
  headline: id,
  claimed: 40,
  delivered: 30,
  shippedRound: round + 2,
});
const RUN: StoryRun = {
  moments: [moment("a", 0), moment("b", 3)],
  stats: {
    moments: [
      { heard: [spread(45), spread(50), spread(99)], shipShock: -4 },
      { heard: [spread(0, 0), spread(60), spread(70)], shipShock: -8 },
    ],
  },
};

test("logs without stats have no stories", () => {
  assert.equal(storiesAt({ moments: RUN.moments }, 5), null);
});

test("a story hides what shipped, and later stories, until they have played", () => {
  const [a, ...rest] = storiesAt(RUN, 2)!;
  assert.deepEqual(rest, []);
  assert.equal(a.shipped, null);
  assert.equal(a.heard?.p50, 50);
  assert.equal(storiesAt(RUN, 0)![0].heard, null);
});

test("a shipped story keeps what was heard going into the ship", () => {
  const [a] = storiesAt(RUN, 3)!;
  assert.equal(a.heard?.p50, 50);
  assert.deepEqual(a.shipped, { delivered: 30, gap: -20, shock: -4 });
});

test("a story nobody has heard has nothing heard", () => {
  assert.equal(storiesAt(RUN, 4)![1].heard, null);
});
