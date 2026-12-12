/// <reference types="node" />
import assert from "node:assert/strict";
import { test } from "node:test";
import { runPreset } from "./savedRuns.ts";

test("a saved run shows the preset it was played with", () => {
  assert.equal(runPreset({ tone: "hyped", choices: ["m0-bold", "m1-bold"] }), "Hyped");
  assert.equal(runPreset({ tone: "upbeat", choices: ["m0-upbeat", "m1-honest"] }), "Upbeat");
});

test("a run saved before presets were kept falls back to each announcement's option", () => {
  assert.equal(runPreset({ tone: "", choices: ["m0-honest", "m1-bold"] }), "honest → bold");
  assert.equal(runPreset({ tone: "", choices: [] }), "No announcements");
});
