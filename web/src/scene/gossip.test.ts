/// <reference types="node" />
// Run: node --test web/src/scene/gossip.test.ts (Node strips the types natively).
import assert from "node:assert/strict";
import { describe, test } from "node:test";
import { SHAPES } from "./blobGeometry.ts";
import { MOODS } from "./blobMood.ts";
import { ageGroup } from "./blobSize.ts";
import { CAST, CAST_WIDTH, castOf, gossipBeats, staging, stillBeat } from "./gossip.ts";

const COUNTS = [3, 4, 5, 6];
const rank = (i: number) => MOODS.indexOf(CAST[i].mood);

describe("CAST", () => {
  test("has one blob per shape, with a child and an elder", () => {
    assert.deepEqual(new Set(CAST.map((c) => c.shape)), new Set(SHAPES));
    assert.equal(CAST.length, SHAPES.length);
    const ages = CAST.map((c) => ageGroup(c.age));
    assert.ok(ages.includes("child") && ages.includes("elder"));
  });

  test("takes the rumour worse and worse along the line", () => {
    for (let i = 1; i < CAST.length; i++) assert.ok(rank(i) >= rank(i - 1), CAST[i].shape);
    assert.equal(CAST[0].mood, "smile");
    assert.equal(CAST.at(-1)!.mood, "angry");
  });
});

describe("gossipBeats", () => {
  test("give every blob a part, and only speak through blobs on stage", () => {
    for (const on of COUNTS.map(castOf)) {
      for (const { seconds, speaker, parts } of gossipBeats(on)) {
        assert.ok(seconds > 0);
        assert.equal(parts.length, CAST.length);
        assert.ok(speaker === null || on.includes(speaker));
      }
    }
  });

  test("pass it left to right, about two seconds a telling, and end on a post", () => {
    for (const on of COUNTS.map(castOf)) {
      const told = new Map<number, number>();
      for (const { speaker, seconds } of gossipBeats(on)) {
        if (speaker !== null) told.set(speaker, (told.get(speaker) ?? 0) + seconds);
      }
      assert.deepEqual([...told.keys()], on);
      for (const seconds of told.values()) assert.ok(seconds >= 1.8 && seconds <= 2.6);
      const posting = gossipBeats(on).filter((b) => b.parts.some((p) => p.pose === "phone"));
      assert.deepEqual(
        posting.map((b) => b.speaker),
        [on.at(-1)],
      );
    }
  });

  test("change the listener's mood partway through the telling, and it sticks", () => {
    const beats = gossipBeats(castOf(6));
    for (let listener = 1; listener < CAST.length; listener++) {
      const [told, landed] = beats.filter((b) => b.speaker === listener - 1);
      assert.equal(told.parts[listener].mood, CAST[listener].rest);
      assert.equal(landed.parts[listener].mood, CAST[listener].mood);
      const next = beats.find((b) => b.speaker === listener)!;
      assert.equal(next.parts[listener].mood, CAST[listener].mood);
    }
  });

  test("have one beat where everyone is angry, then end where they start", () => {
    const beats = gossipBeats(castOf(6));
    assert.equal(beats.filter((b) => b.parts.every((p) => p.mood === "angry")).length, 1);
    assert.deepEqual(beats.at(-1)!.parts, beats[0].parts);
  });

  test("hold still mid-rumour, with a line and several moods showing", () => {
    for (const on of COUNTS.map(castOf)) {
      const beats = gossipBeats(on);
      const { speaker, parts } = beats[stillBeat(beats)];
      assert.notEqual(speaker, null);
      assert.ok(new Set(on.map((i) => parts[i].mood)).size >= 3);
    }
  });
});

describe("staging", () => {
  test("keeps a line apart, in order and inside the view at any size", () => {
    for (const [width, height] of [
      [390, 260],
      [600, 500],
      [900, 300],
      [1440, 340],
      [2560, 400],
    ]) {
      const { on, spots, viewHeight } = staging("line", width, height);
      const right = (viewHeight * width) / height / 2;
      let edge = -right;
      for (const i of on) {
        assert.ok(spots[i][0] - CAST_WIDTH[i] / 2 > edge, `${width}×${height}, ${i}`);
        edge = spots[i][0] + CAST_WIDTH[i] / 2;
      }
      assert.ok(edge < right, `${width}×${height}`);
    }
  });

  test("shows fewer blobs on a narrow canvas, and all six on a wide one or in a huddle", () => {
    assert.equal(staging("line", 390, 260).on.length, 3);
    assert.equal(staging("line", 1440, 340).on.length, 6);
    assert.equal(staging("huddle", 390, 260).on.length, 6);
  });
});
