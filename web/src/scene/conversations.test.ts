/// <reference types="node" />
// Run: node --test web/src/scene/conversations.test.ts (Node strips the types natively).
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { describe, test } from "node:test";
import type { Emotions, RunEvent, RunLog } from "../generated/types.ts";
import { CALL_DISTANCE, MEET_FRACTION, stageRun } from "./conversations.ts";
import { SPOT_SPACING } from "./mapLayout.ts";
import type { ReplayRun } from "./replay.ts";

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
        assert.deepEqual(round.blobs[speaker].role, {
          speaker: true,
          partner: listener,
          node: speakerNode,
        });
        assert.deepEqual(round.blobs[listener].role, {
          speaker: false,
          partner: speaker,
          node: listenerNode,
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

  test("never sends a pair across the map: those too far apart talk by phone", () => {
    let calls = 0;
    for (const [r, round] of staged.entries()) {
      const apart = (a: number, b: number) =>
        Math.hypot(
          round.blobs[a].from.x - round.blobs[b].from.x,
          round.blobs[a].from.z - round.blobs[b].from.z,
        );
      for (const { speaker, listener } of round.conversations) {
        assert.ok(apart(speaker, listener) <= CALL_DISTANCE, `round ${r}: ${speaker}, ${listener}`);
      }
      const busy = new Set(GOLDEN.rounds[r].events.filter((e) => e.p || e.s).map((e) => e.f));
      round.blobs.forEach((blob, b) => {
        if (!blob.call) return;
        calls++;
        assert.equal(blob.role, null, `round ${r}: blob ${b} calls and meets`);
        assert.ok(!busy.has(b), `round ${r}: blob ${b} calls while posting or scrolling`);
      });
      const side = (call: string) => round.blobs.filter((blob) => blob.call === call).length;
      assert.equal(side("speaker"), side("listener"), `round ${r}`);
    }
    assert.ok(calls > 0, "the golden run has far-off talks");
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
