import assert from "node:assert/strict";
import { test } from "node:test";
import { type KeywordRun, topKeywords, words } from "./keywords.ts";

test("words drops short words, stop words, contractions and possessives", () => {
  assert.deepEqual(words("Did you hear? TalkBot's a TOTAL game-changer, it'll never fail!"), [
    "talkbot",
    "total",
    "game-changer",
    "never",
    "fail",
  ]);
});

const say = (f: number, to: number[], w: string) => ({ f, to, w });
const RUN: KeywordRun = {
  company: "Outrage AI Company",
  moments: [
    { round: 0, headline: "TalkBot helps with homework", text: "It explains maths step by step." },
    { round: 2, headline: "TalkBot books appointments", text: "It fills in forms." },
  ],
  rounds: [
    { events: [say(0, [1, 2], "TalkBot helps with homework, it explains maths. A genius!")] },
    {
      events: [
        say(1, [3], "Outrage says homework is solved. Teachers are obsolete, genius stuff."),
        { f: 2, to: [0], s: true, w: "Teachers obsolete! Maths solved." },
      ],
    },
    { events: [say(3, [0], "TalkBot books appointments and fills forms.")] },
  ],
};

test("headline and company words are left out; the rest rank by share of messages", () => {
  const top = topKeywords(RUN, [0, 1, 2, 3], 2, 4);
  assert.deepEqual(
    top?.map((k) => [k.word, k.share]),
    [
      ["genius", 75],
      ["maths", 75],
      // Ties go alphabetically.
      ["explains", 50],
      ["obsolete", 50],
    ],
  );
});

test("words the announcement never used are marked invented", () => {
  const top = topKeywords(RUN, [0, 1, 2, 3], 2, 4) ?? [];
  assert.deepEqual(
    top.map((k) => k.invented),
    [true, false, false, true],
  );
});

test("a scroll counts for its reader, and groups count only what their members saw", () => {
  assert.deepEqual(
    topKeywords(RUN, [2], 2, 2)?.map((k) => k.word),
    ["maths", "explains"],
  );
  assert.equal(topKeywords(RUN, [0], 1), null);
});

test("only the latest story, and nothing past the rounds played", () => {
  assert.equal(topKeywords(RUN, [0], 0), null);
  assert.deepEqual(
    topKeywords(RUN, [0], 3)?.map((k) => k.word),
    ["fills", "forms"],
  );
});

test("without the announcement's text, nothing is called invented", () => {
  const old = { ...RUN, moments: RUN.moments.map(({ round, headline }) => ({ round, headline })) };
  assert.ok(topKeywords(old, [0, 1, 2, 3], 2)?.every((k) => !k.invented));
});
