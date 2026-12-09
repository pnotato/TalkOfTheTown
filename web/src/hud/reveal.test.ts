/// <reference types="node" />
import assert from "node:assert/strict";
import { test } from "node:test";
import { revealRadius } from "./reveal.ts";

test("revealRadius reaches the window's farthest corner", () => {
  assert.equal(revealRadius(0, 0, 300, 400), 500);
  assert.equal(revealRadius(300, 400, 300, 400), 500);
  assert.equal(revealRadius(100, 100, 400, 500), 500);
});
