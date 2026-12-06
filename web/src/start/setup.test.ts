/// <reference types="node" />
import assert from "node:assert/strict";
import { test } from "node:test";
import { DEFAULT_SETUP, optionForTone, STRETCHES, stretchRounds } from "./setup.ts";

const options = (delivered: number, ...claims: number[]) =>
  claims.map((claimed) => ({ claimed, delivered }));

test("optionForTone goes from the mildest claim to the boldest", () => {
  const three = options(40, 40, 55, 85);
  assert.equal(optionForTone(three, "honest").claimed, 40);
  assert.equal(optionForTone(three, "upbeat").claimed, 55);
  assert.equal(optionForTone(three, "hyped").claimed, 85);
});

test("optionForTone takes the bolder middle of four", () => {
  assert.equal(optionForTone(options(60, 45, 60, 75, 95), "upbeat").claimed, 75);
});

test("honest promises what ships, not less", () => {
  assert.equal(optionForTone(options(60, 45, 60, 75, 95), "honest").claimed, 60);
  assert.equal(optionForTone(options(45, 30, 45, 90), "honest").claimed, 45);
});

test("optionForTone copes with a single option", () => {
  for (const tone of ["honest", "upbeat", "hyped"] as const) {
    assert.equal(optionForTone(options(40, 70), tone).claimed, 70);
  }
});

test("a run nobody set up never uses the paid voice", () => {
  assert.equal(DEFAULT_SETUP.voice, "precomputed");
});

test("the stretches cover the run's 50 rounds", () => {
  assert.equal(stretchRounds(0), "1–10");
  assert.equal(stretchRounds(STRETCHES - 1), "41–50");
});
