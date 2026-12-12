/// <reference types="node" />
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { describe, test } from "node:test";
import type { Round, RunEvent, RunLog } from "../generated/types.ts";
import {
  factorChips,
  factorsAt,
  hasThoughtData,
  MAX_FACTOR_CHIPS,
  signed,
  type ThoughtFactors,
  thoughtsFor,
} from "./thoughtLog.ts";

function event(overrides: Partial<RunEvent>): RunEvent {
  return {
    f: 0,
    to: [1],
    p: false,
    s: false,
    c: 50,
    dp: [1],
    di: [2],
    w: "TalkBot is out.",
    t: "People should know.",
    r: ["Huh."],
    ...overrides,
  };
}

function rounds(...events: RunEvent[][]): { rounds: Pick<Round, "events">[] } {
  return { rounds: events.map((list) => ({ events: list })) };
}

// Blob 1's world over three rounds: told by 0, then tells 2 and reads 3's post, then scrolls.
const RUN = rounds(
  [event({ f: 0, to: [1], dp: [1.5], di: [3], r: ["Okay, noted."] })],
  [
    event({ f: 1, to: [2], dp: [0.4], di: [0.9], t: "Ooh, news to share!" }),
    event({
      f: 3,
      to: [4, 1, 5],
      p: true,
      dp: [0.1, -0.6, 0.2],
      di: [1, 2, 3],
      r: ["a", "b", "c"],
    }),
    event({ f: 6, to: [7] }),
  ],
  [
    event({ f: 1, to: [3], s: true, dp: [-1.2], di: [0.5], w: "An old post.", t: "Hm.", r: [] }),
    // Someone scrolling to blob 1's own post isn't blob 1's doing.
    event({ f: 8, to: [1], s: true, r: [] }),
  ],
);

describe("thoughtsFor", () => {
  test("never returns events after the round", () => {
    for (let round = -1; round < 5; round++) {
      for (const thought of thoughtsFor(RUN, 1, round)) {
        assert.ok(thought.round <= round, `round ${thought.round} shown at ${round}`);
      }
    }
    assert.deepEqual(thoughtsFor(RUN, 1, -1), []);
    assert.equal(thoughtsFor(RUN, 1, 0).length, 1);
    assert.equal(thoughtsFor(RUN, 1, 1).length, 3);
    // Past the last round, the log is the whole run.
    assert.equal(thoughtsFor(RUN, 1, 99).length, 4);
  });

  test("keeps time order: rounds in order, then the sim's order within a round", () => {
    const keys = thoughtsFor(RUN, 1, 2).map((t) => [t.round, t.index, t.kind]);
    assert.deepEqual(keys, [
      [0, 0, "heard"],
      [1, 0, "told"],
      [1, 1, "read"],
      [2, 0, "scrolled"],
    ]);
  });

  test("a listener gets the teller, its own reply and its own score change", () => {
    const [heard] = thoughtsFor(RUN, 1, 0);
    assert.deepEqual(heard.others, [0]);
    assert.equal(heard.thought, "Okay, noted.");
    assert.equal(heard.dp, 1.5);
    assert.equal(heard.di, 3);

    // Second of three readers: its own column of dp, di and replies.
    const read = thoughtsFor(RUN, 1, 1)[2];
    assert.equal(read.kind, "read");
    assert.deepEqual(read.others, [3]);
    assert.equal(read.thought, "b");
    assert.equal(read.dp, -0.6);
    assert.equal(read.di, 2);
  });

  test("a teller gets its listeners and its own thought, and no score change", () => {
    const told = thoughtsFor(RUN, 1, 1)[1];
    assert.equal(told.kind, "told");
    assert.deepEqual(told.others, [2]);
    assert.equal(told.thought, "Ooh, news to share!");
    assert.equal(told.dp, undefined);
    assert.equal(told.di, undefined);

    const posted = thoughtsFor(RUN, 3, 1)[0];
    assert.equal(posted.kind, "posted");
    assert.deepEqual(posted.others, [4, 1, 5]);
    assert.equal(posted.dp, undefined);
  });

  test("a scroller reads the author's post and keeps its own score change", () => {
    const scrolled = thoughtsFor(RUN, 1, 2)[3];
    assert.equal(scrolled.kind, "scrolled");
    assert.deepEqual(scrolled.others, [3]);
    assert.equal(scrolled.words, "An old post.");
    assert.equal(scrolled.dp, -1.2);
    assert.equal(scrolled.di, 0.5);
    // Blob 3, whose post was scrolled to, did nothing in round 2.
    assert.ok(thoughtsFor(RUN, 3, 2).every((t) => t.round < 2));
  });

  test("a blob nobody talked to, and an empty run, have empty logs", () => {
    assert.deepEqual(thoughtsFor(RUN, 42, 2), []);
    assert.deepEqual(thoughtsFor({ rounds: [] }, 1, 10), []);
    assert.deepEqual(thoughtsFor(rounds([]), 1, 0), []);
  });

  test("tolerates events without narration", () => {
    const bare = rounds([event({ w: "", t: "", r: [] })]);
    const [heard] = thoughtsFor(bare, 1, 0);
    assert.equal(heard.words, "");
    assert.equal(heard.thought, "");
  });
});

describe("hasThoughtData", () => {
  test("needs a numeric version", () => {
    assert.equal(hasThoughtData({}), false);
    assert.equal(hasThoughtData({ version: "1" }), false);
    assert.equal(hasThoughtData({ version: 1 }), true);
  });
});

const PLAIN: ThoughtFactors = { trust: 1, cred: 1, pers: 1, channel: 1, repeat: 1, capped: false };

describe("factorChips", () => {
  test("shows nothing when the log has no factors, or none mattered", () => {
    assert.deepEqual(factorChips(undefined), []);
    assert.deepEqual(factorChips(PLAIN), []);
    assert.deepEqual(factorChips({ ...PLAIN, credibility: 1 }), []);
  });

  test("shows the biggest multipliers first, up or down, then the cap and the feeling", () => {
    assert.deepEqual(
      factorChips({
        ...PLAIN,
        trust: 1.8,
        cred: 0.6,
        pers: 1.5,
        channel: 0.5,
        repeat: 1.25,
        credibility: 0.8,
        capped: true,
        feeling: "anger",
      }),
      ["×0.5 social media", "×1.8 trust", "×0.6 credulity", "capped", "now angry"],
    );
  });

  test(`keeps at most ${MAX_FACTOR_CHIPS} multipliers, ties in a fixed order`, () => {
    const chips = factorChips({ ...PLAIN, trust: 2, cred: 2, pers: 2, repeat: 2 });
    assert.deepEqual(chips, ["×2 trust", "×2 credulity", "×2 persuasion"]);
    assert.deepEqual(factorChips({ ...PLAIN, credibility: 0.64 }), ["×0.64 credibility"]);
  });
});

describe("factorsAt", () => {
  const told = event({
    f: 0,
    to: [4, 1],
    p: true,
    tr: [1, 2],
    cr: [1, 0.6],
    pe: [1.5, 1.5],
    ch: [0.5, 0.5],
    re: [1, 1.25],
    a: [0.01, 0.02],
    gp: [3, 4],
    gi: [5, 6],
    x: [false, true],
    de: ["", "anger"],
  });

  test("reads each array at the listener's index, with the round's credibility", () => {
    assert.deepEqual(factorsAt(told, 1, 0.8), {
      trust: 2,
      cred: 0.6,
      pers: 1.5,
      channel: 0.5,
      repeat: 1.25,
      credibility: 0.8,
      capped: true,
      feeling: "anger",
    });
    const first = factorsAt(told, 0, undefined);
    assert.equal(first?.capped, false);
    assert.equal(first?.feeling, undefined);
  });

  test("x and de may be absent when nothing was capped or changed", () => {
    const quiet = { ...told, x: undefined, de: undefined };
    assert.equal(factorsAt(quiet, 1, 1)?.capped, false);
    assert.equal(factorsAt(quiet, 1, 1)?.feeling, undefined);
  });

  test("an event without the factor arrays has none", () => {
    assert.equal(factorsAt(event({}), 0, 1), undefined);
  });
});

describe("thoughtsFor with factors", () => {
  const withFactors = (version?: number) => ({
    version,
    rounds: [
      {
        cy: 0.64,
        events: [
          event({
            f: 0,
            to: [1],
            tr: [2],
            cr: [1],
            pe: [1],
            ch: [1],
            re: [1],
            x: [true],
            de: ["surprise"],
          }),
          // A scroll: blob 1 read blob 5's post, so index 0 is blob 1 itself.
          event({
            f: 1,
            to: [5],
            s: true,
            r: [],
            tr: [0.75],
            cr: [1],
            pe: [1],
            ch: [0.5],
            re: [2],
          }),
        ],
      },
    ],
  });

  test("a versioned log gives listeners and scrollers their factors", () => {
    const [heard, scrolled] = thoughtsFor(withFactors(1), 1, 0);
    assert.equal(heard.factors?.trust, 2);
    assert.equal(heard.factors?.credibility, 0.64);
    assert.deepEqual(factorChips(heard.factors), [
      "×2 trust",
      "×0.64 credibility",
      "capped",
      "now surprised",
    ]);
    assert.equal(scrolled.kind, "scrolled");
    assert.equal(scrolled.factors?.channel, 0.5);
    assert.equal(scrolled.factors?.repeat, 2);
  });

  test("a teller has no factors: the listener's scores moved, not its own", () => {
    const [told] = thoughtsFor(withFactors(1), 0, 0);
    assert.equal(told.kind, "told");
    assert.equal(told.factors, undefined);
  });

  test("a log without a version never shows factors", () => {
    assert.ok(thoughtsFor(withFactors(undefined), 1, 0).every((t) => t.factors === undefined));
  });

  test("the golden run's hearings all carry factors", () => {
    const url = new URL("../../../internal/sim/testdata/golden_run.json", import.meta.url);
    const golden = JSON.parse(readFileSync(url, "utf8")) as RunLog;
    assert.ok(hasThoughtData(golden));
    const heard = thoughtsFor(golden, 1, golden.rounds.length).filter(
      (t) => t.kind !== "told" && t.kind !== "posted",
    );
    assert.ok(heard.length > 0);
    assert.ok(heard.every((t) => t.factors !== undefined && t.factors.credibility !== undefined));
  });
});

describe("signed", () => {
  test("uses a true minus", () => {
    assert.equal(signed(2.34), "+2.3");
    assert.equal(signed(-0.4), "−0.4");
  });
});
