/// <reference types="node" />
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { test } from "node:test";
import { isThemeName, revealRadius, startingTheme, THEMES } from "./theme.ts";

test("startingTheme keeps the theme chosen last time", () => {
  assert.equal(startingTheme("tabloid"), "tabloid");
  assert.equal(startingTheme("matcha"), "matcha");
});

test("startingTheme is Tabloid without a saved choice, and the settings list it first", () => {
  assert.equal(startingTheme(null), "tabloid");
  // A theme from an older build, or junk, counts as no choice.
  assert.equal(startingTheme("neon"), "tabloid");
  assert.equal(startingTheme(""), "tabloid");
  assert.equal(THEMES[0].id, "tabloid");
});

test("isThemeName accepts only the offered themes", () => {
  assert.ok(THEMES.every((t) => isThemeName(t.id)));
  assert.equal(isThemeName("Sherbet"), false);
  assert.equal(isThemeName(undefined), false);
});

test("revealRadius reaches the window's farthest corner", () => {
  assert.equal(revealRadius(0, 0, 300, 400), 500);
  assert.equal(revealRadius(300, 400, 300, 400), 500);
  assert.equal(revealRadius(100, 100, 400, 500), 500);
});

test("every theme but Sherbet, the base, has its tokens in index.css", () => {
  const css = readFileSync(new URL("../index.css", import.meta.url), "utf8");
  for (const { id } of THEMES.filter((t) => t.id !== "sherbet")) {
    assert.ok(css.includes(`[data-theme="${id}"] {`), `index.css has no block for ${id}`);
  }
});
