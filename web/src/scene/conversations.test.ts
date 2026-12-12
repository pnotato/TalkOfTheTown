/// <reference types="node" />
// Run: node --test web/src/scene/conversations.test.ts (Node strips the types natively).
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { describe, test } from "node:test";
import type { Emotions, RunEvent, RunLog } from "../generated/types.ts";
import {
  CALL_DISTANCE,
  CATCH_UP_FRACTION,
  displayAt,
  MEET_FRACTION,
  stageRun,
} from "./conversations.ts";
import { SPOT_SPACING } from "./mapLayout.ts";
import { positionAt, type ReplayRun } from "./replay.ts";

// The golden run (internal/sim/testdata), as the server sends it: 100 blobs walking the city for
// 50 rounds, with the talks the sim decided each round.
const GOLDEN = JSON.parse(
  readFileSync(new URL("../../../internal/sim/testdata/golden_run.json", import.meta.url), "utf8"),
) as RunLog;

describe("stageRun", () => {
  const staged = stageRun(GOLDEN);

  test("gives each round a stage for every blob", () => {
    assert.equal(staged.length, GOLDEN.rounds.length);
    for (const [r, round] of staged.entries()) {
      assert.equal(round.blobs.length, GOLDEN.town.blobs.length, `round ${r}`);
    }
  });

  test("stages only in-person talks the sim recorded", () => {
    GOLDEN.rounds.forEach((round, r) => {
      const talks = new Set(
        round.events
          .filter((e) => !e.p && !e.s && e.to.length === 1)
          .map((e) => `${e.f}>${e.to[0]}`),
      );
      for (const { speaker, listener } of staged[r].conversations) {
        assert.ok(talks.has(`${speaker}>${listener}`), `round ${r}: ${speaker} → ${listener}`);
      }
    });
  });

  test("never stages a blob twice in a round, or one that posts or scrolls", () => {
    for (const [r, round] of staged.entries()) {
      const seen = new Set<number>();
      for (const { speaker, listener } of round.conversations) {
        for (const b of [speaker, listener]) {
          assert.ok(!seen.has(b), `round ${r}: blob ${b} staged twice`);
          seen.add(b);
        }
      }
      const posters = new Set(GOLDEN.rounds[r].events.filter((e) => e.p || e.s).map((e) => e.f));
      for (const b of seen)
        assert.ok(!posters.has(b), `round ${r}: poster or scroller ${b} is staged`);
    }
  });

  test("stands each pair on two adjacent hex cells, and no cell twice", () => {
    for (const [r, round] of staged.entries()) {
      const cells = new Set<number>();
      for (const { speakerNode, listenerNode } of round.conversations) {
        assert.notEqual(speakerNode, listenerNode, `round ${r}`);
        const [px, pz] = GOLDEN.map.nodes[speakerNode];
        const [qx, qz] = GOLDEN.map.nodes[listenerNode];
        const gap = Math.hypot(px - qx, pz - qz);
        assert.ok(
          Math.abs(gap - SPOT_SPACING) <= 0.06,
          `round ${r}: cells ${gap.toFixed(3)} apart`,
        );
        for (const node of [speakerNode, listenerNode]) {
          assert.ok(node < GOLDEN.map.stand, `round ${r}: node ${node} is a standing spot`);
          assert.ok(!cells.has(node), `round ${r}: cell ${node} reused`);
          cells.add(node);
        }
      }
    }
  });

  test("gives both halves of a pair a role pointing at each other", () => {
    for (const round of staged) {
      for (const { speaker, listener, speakerNode, listenerNode } of round.conversations) {
        const tick = round.blobs[speaker].role?.tick;
        assert.deepEqual(round.blobs[speaker].role, {
          speaker: true,
          partner: listener,
          node: speakerNode,
          tick,
        });
        assert.deepEqual(round.blobs[listener].role, {
          speaker: false,
          partner: speaker,
          node: listenerNode,
          tick,
        });
      }
    }
  });

  test("carries each blob from a round's end to the next round's start", () => {
    for (let r = 1; r < staged.length; r++) {
      for (let b = 0; b < GOLDEN.town.blobs.length; b++) {
        assert.deepEqual(
          staged[r].blobs[b].from,
          staged[r - 1].blobs[b].end,
          `round ${r} blob ${b}`,
        );
      }
    }
  });

  test("starts round 0 where the run starts everyone", () => {
    for (let b = 0; b < GOLDEN.town.blobs.length; b++) {
      const [x, z] = GOLDEN.map.nodes[GOLDEN.start[b]];
      assert.deepEqual(staged[0].blobs[b].from, { x, z });
    }
  });

  test("leaves a blob's end on its sim path when it is not talking", () => {
    for (const [r, round] of staged.entries()) {
      round.blobs.forEach((blob, b) => {
        if (blob.role) return;
        const path = GOLDEN.rounds[r].paths[b];
        const [x, z] = GOLDEN.map.nodes[path[path.length - 1]];
        assert.deepEqual(blob.end, { x, z }, `round ${r} blob ${b}`);
      });
    }
  });

  test("has a pair meet if the sim has them close as the round starts or ends, else call", () => {
    let calls = 0;
    for (const [r, round] of staged.entries()) {
      const { events, paths } = GOLDEN.rounds[r];
      const apart = (a: number, b: number, tick: number) => {
        const [ax, az] = GOLDEN.map.nodes[paths[a][tick]];
        const [bx, bz] = GOLDEN.map.nodes[paths[b][tick]];
        return Math.hypot(ax - bx, az - bz);
      };
      const nearest = (a: number, b: number) =>
        Math.min(apart(a, b, 0), apart(a, b, GOLDEN.map.ticksPerRound));
      for (const { speaker, listener } of round.conversations) {
        const gap = nearest(speaker, listener);
        assert.ok(gap <= CALL_DISTANCE, `round ${r}: ${speaker}, ${listener} meet from ${gap}`);
      }
      // A blob is in at most one call a round, but a caller may have had other talks in the sim,
      // so a call is whichever of its talks is with a blob on the other end of one.
      const busy = new Set(events.filter((e) => e.p || e.s).map((e) => e.f));
      round.blobs.forEach((blob, b) => {
        if (!blob.call) return;
        calls++;
        assert.equal(blob.role, null, `round ${r}: blob ${b} calls and meets`);
        assert.ok(!busy.has(b), `round ${r}: blob ${b} calls while posting or scrolling`);
        if (blob.call === "listener") return;
        const others = events
          .filter((e) => !e.p && !e.s && e.f === b && round.blobs[e.to[0]].call === "listener")
          .map((e) => e.to[0]);
        assert.ok(
          others.some((other) => nearest(b, other) > CALL_DISTANCE),
          `round ${r}: blob ${b} phones someone close by`,
        );
      });
      const side = (call: string) => round.blobs.filter((blob) => blob.call === call).length;
      assert.equal(side("speaker"), side("listener"), `round ${r}`);
    }
    assert.ok(calls > 0, "the golden run has far-off talks");
  });

  test("never lets talks carry a blob away from its sim path", () => {
    for (const [r, round] of staged.entries()) {
      round.blobs.forEach((blob, b) => {
        if (!blob.role) return;
        const [x, z] = GOLDEN.map.nodes[GOLDEN.rounds[r].paths[b][blob.role.tick]];
        const gap = Math.hypot(blob.end.x - x, blob.end.z - z);
        assert.ok(gap < 2 * CALL_DISTANCE, `round ${r}: blob ${b} ends ${gap} off its path`);
      });
    }
  });

  test("stands no pair on a cell someone else walks over while they talk", () => {
    const talkTick = Math.floor(MEET_FRACTION * GOLDEN.map.ticksPerRound);
    for (const [r, round] of staged.entries()) {
      const cells = new Set(
        round.conversations.flatMap(({ speakerNode, listenerNode }) => [speakerNode, listenerNode]),
      );
      round.blobs.forEach((blob, b) => {
        if (blob.role) return;
        for (const node of GOLDEN.rounds[r].paths[b].slice(talkTick)) {
          assert.ok(!cells.has(node), `round ${r}: blob ${b} walks through a conversation`);
        }
      });
    }
  });

  test("is deterministic", () => {
    assert.deepEqual(stageRun(GOLDEN), staged);
  });

  test("has nothing to stage before any round", () => {
    assert.deepEqual(stageRun({ ...GOLDEN, rounds: [] }), []);
  });
});

// Blobs on a straight row of hex cells, one spacing apart, for one round of four ticks in which
// the talking starts on tick 2. Blob b starts where its path starts.
const CALM: Emotions = { calm: 100, joy: 0, trust: 0, surprise: 0, fear: 0, sadness: 0, anger: 0 };
function row(paths: number[][], talks: [number, number][]): ReplayRun {
  const each = <T>(value: T) => paths.map(() => value);
  const none = each(0);
  const events = talks.map(([f, to]): RunEvent => ({
    f,
    to: [to],
    p: false,
    s: false,
    c: 50,
    dp: [0],
    di: [0],
    w: "",
    t: "",
    r: [],
  }));
  return {
    town: { blobs: each({ perception: 50, interest: 20, emotions: CALM }) },
    map: {
      nodes: Array.from({ length: 20 }, (_, i) => [i * SPOT_SPACING, 0]),
      stand: 20,
      ticksPerRound: 4,
    },
    start: paths.map((path) => path[0]),
    rounds: [
      {
        events,
        perception: each(50),
        interest: each(20),
        emotions: {
          calm: each(100),
          joy: none,
          trust: none,
          surprise: none,
          fear: none,
          sadness: none,
          anger: none,
        },
        paths,
      },
    ],
  };
}
const still = (node: number) => [node, node, node, node, node];

describe("stageRun on a row of cells", () => {
  test("has a pair close together meet", () => {
    const [round] = stageRun(row([still(3), still(6)], [[0, 1]]));
    assert.deepEqual(round.conversations, [
      { speaker: 0, listener: 1, speakerNode: 4, listenerNode: 5 },
    ]);
    assert.deepEqual(
      round.blobs.map((blob) => blob.call),
      [null, null],
    );
  });

  test("has a pair too far apart talk by phone, each on its own path", () => {
    const [near, far] = [Math.floor(CALL_DISTANCE / SPOT_SPACING), 18];
    assert.equal(stageRun(row([still(0), still(near)], [[0, 1]]))[0].conversations.length, 1);
    const [round] = stageRun(row([[0, 1, 2, 3, 3], still(far)], [[0, 1]]));
    assert.deepEqual(round.conversations, []);
    assert.deepEqual(
      round.blobs.map(({ role, call }) => ({ role, call })),
      [
        { role: null, call: "speaker" },
        { role: null, call: "listener" },
      ],
    );
    assert.deepEqual(round.blobs[0].end, { x: 3 * SPOT_SPACING, z: 0 });
    assert.deepEqual(round.blobs[1].end, { x: far * SPOT_SPACING, z: 0 });
  });

  test("keeps a pair off cells another blob is on while they talk", () => {
    // Blob 2 stands on cell 4, between the pair's own cells and their usual meeting place.
    const [round] = stageRun(row([still(3), still(6), still(4)], [[0, 1]]));
    const [{ speakerNode, listenerNode }] = round.conversations;
    assert.ok(speakerNode !== 4 && listenerNode !== 4, `${speakerNode}, ${listenerNode}`);
  });

  test("lets a pair use a cell that is clear by the time they talk", () => {
    const [round] = stageRun(row([still(3), still(6), [4, 5, 8, 9, 10]], [[0, 1]]));
    assert.deepEqual(
      round.conversations.map(({ speakerNode, listenerNode }) => [speakerNode, listenerNode]),
      [[4, 5]],
    );
  });
});

// One run of several rounds, from runs of one.
const inTurn = (...runs: ReplayRun[]): ReplayRun => ({
  ...runs[0],
  rounds: runs.flatMap((run) => run.rounds),
});

describe("a blob that talks round after round", () => {
  // Blob 0 walks along the row, talking to blob 1 as it leaves and to blob 2 when it gets there.
  const run = inTurn(
    row([[0, 1, 2, 3, 4], still(1), still(13)], [[0, 1]]),
    row([[4, 5, 6, 7, 8], still(1), still(13)], [[0, 1]]),
    row([[8, 9, 10, 11, 12], still(1), still(13)], [[0, 2]]),
  );
  const staged = stageRun(run);

  test("meets whoever the sim has it close to by then, instead of phoning them", () => {
    assert.deepEqual(
      staged.map(({ conversations }) => conversations.map((c) => [c.speaker, c.listener])),
      [[[0, 1]], [[0, 1]], [[0, 2]]],
    );
    for (const { blobs } of staged) for (const blob of blobs) assert.equal(blob.call, null);
  });

  test("turns off its path at the last moment its partner is still close", () => {
    // 1.8 a cell: by the end of round 1, blobs 0 and 1 are seven cells and 12.6 apart.
    assert.deepEqual(
      staged.map(({ blobs }) => blobs[0].role?.tick),
      [4, 3, 4],
    );
    assert.deepEqual(
      staged.map(({ blobs }) => blobs[0].lag),
      [0, 0, 1],
    );
  });
});

describe("displayAt", () => {
  const staged = stageRun(GOLDEN);
  const ticks = GOLDEN.map.ticksPerRound;
  const near = (got: { x: number; z: number }, want: { x: number; z: number }, what: string) =>
    assert.ok(Math.hypot(got.x - want.x, got.z - want.z) < 1e-6, what);

  test("goes from the start of every round's stage to the end of it", () => {
    for (const [r, { blobs }] of staged.entries()) {
      blobs.forEach((blob, b) => {
        for (const [frac, want] of [[0, blob.from] as const, [1, blob.end] as const]) {
          const got = displayAt(GOLDEN, blob, b, r, frac, { x: 0, z: 0 });
          near(got, want, `round ${r} blob ${b} at ${frac}`);
        }
      });
    }
  });

  test("has talkers on their cells, and everyone else on their path, in time", () => {
    for (const [r, { blobs }] of staged.entries()) {
      blobs.forEach((blob, b) => {
        for (const frac of [Math.max(MEET_FRACTION, CATCH_UP_FRACTION), 0.8]) {
          const path = positionAt(GOLDEN, b, (r + frac) * ticks, { x: 0, z: 0 });
          const got = displayAt(GOLDEN, blob, b, r, frac, { x: 0, z: 0 });
          near(got, blob.role ? blob.end : path, `round ${r} blob ${b} at ${frac}`);
        }
      });
    }
  });

  test("goes to a talk along the path, not straight across", () => {
    // Blob 0 walks out and back, so a straight line to its cell would not move it at all.
    const run = row([[6, 7, 8, 7, 6], still(5)], [[0, 1]]);
    const [{ blobs }] = stageRun(run);
    assert.deepEqual(blobs[0].end, blobs[0].from);
    const half = displayAt(run, blobs[0], 0, 0, MEET_FRACTION / 2, { x: 0, z: 0 });
    near(half, { x: 8 * SPOT_SPACING, z: 0 }, "half way there");
  });

  test("snaps for reduced motion: to its cell in one step, else from node to node", () => {
    const run = row([[6, 7, 8, 7, 6], still(5), [12, 13, 14, 15, 16]], [[0, 1]]);
    const [{ blobs }] = stageRun(run);
    const x = (b: number, frac: number) =>
      displayAt(run, blobs[b], b, 0, frac, { x: 0, z: 0 }, true).x / SPOT_SPACING;
    assert.deepEqual([x(0, 0.5), x(2, 0.3)], [6, 13]);
    assert.ok(Math.abs(x(1, MEET_FRACTION) - blobs[1].end.x / SPOT_SPACING) < 1e-9);
  });
});
