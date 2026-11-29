/// <reference types="node" />
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { describe, test } from "node:test";
import {
  cohortSeries,
  cohorts,
  type CohortRun,
  isSmall,
  quantile,
  townBand,
  townMean,
} from "./cohorts.ts";
import type { RunLog, Shape, Trait } from "../generated/types.ts";

const SHAPES: Shape[] = ["square", "circle", "triangle", "star", "tear", "capsule"];
const TRAITS: Trait[][] = [
  ["skeptic", "quiet"],
  ["gullible", "leader", "family-oriented"],
  ["chatty"],
  ["recluse", "skeptic"],
];

/** A town of `size` blobs with spread-out ages, shapes, traits and scores over `rounds` rounds. */
function run(size = 23, rounds = 4): CohortRun {
  const blobs = Array.from({ length: size }, (_, i) => ({
    id: i,
    shape: SHAPES[i % SHAPES.length],
    age: (i * 13) % 90,
    traits: TRAITS[i % TRAITS.length],
    perception: 50,
    interest: 20,
  }));
  return {
    town: { blobs },
    rounds: Array.from({ length: rounds }, (_, r) => ({
      perception: blobs.map((_, i) => Math.round(((i * 37 + r * 11) % 100) * 10) / 10),
      interest: blobs.map((_, i) => ((i * 7 + r * 23) % 100) + 0.3),
    })),
  };
}

const close = (a: number, b: number) => Math.abs(a - b) < 1e-9;

describe("cohorts", () => {
  test("age bands follow docs/BLOBS.md and cover the town once", () => {
    const groups = cohorts(run().town.blobs, "age");
    assert.deepEqual(
      groups.map((g) => g.id),
      ["child", "adult", "elder"],
    );
    const all = groups.flatMap((g) => g.members).sort((a, b) => a - b);
    assert.deepEqual(
      all,
      run().town.blobs.map((_, i) => i),
    );
  });

  test("shapes keep a fixed order, even for a shape nobody has", () => {
    const groups = cohorts(run(4).town.blobs, "shape");
    assert.deepEqual(
      groups.map((g) => g.id),
      SHAPES,
    );
    assert.equal(groups[5].members.length, 0);
  });

  test("a trait category lists its tags, then no tag for the rest", () => {
    const blobs = run(8).town.blobs;
    const credulity = cohorts(blobs, "credulity");
    assert.equal(credulity[2].label, "No tag");
    assert.deepEqual(
      credulity.map((g) => g.id),
      ["skeptic", "gullible", "none"],
    );
    assert.deepEqual(credulity[2].members, [2, 6]);
    const special = cohorts(blobs, "special");
    assert.deepEqual(
      special.map((g) => g.label),
      ["Family oriented", "Recluse", "Leader", "No special role"],
    );
  });

  test("a trait can put one blob in two groups", () => {
    const special = cohorts(run(8).town.blobs, "special");
    const counted = special.reduce((sum, g) => sum + g.members.length, 0);
    assert.ok(counted > 8, "blob 1 is both family-oriented and a leader");
  });
});

describe("cohortSeries", () => {
  for (const split of ["age", "shape"] as const) {
    for (const metric of ["perception", "interest"] as const) {
      test(`${split} cohorts' weighted mean ${metric} equals the town mean every round`, () => {
        const r = run();
        const series = cohortSeries(r, cohorts(r.town.blobs, split), metric);
        const town = townMean(r, metric);
        assert.equal(town.length, r.rounds.length + 1);
        town.forEach((avg, k) => {
          const total = series.reduce((sum, s) => sum + (s.n ? s.values[k] * s.n : 0), 0);
          const n = series.reduce((sum, s) => sum + s.n, 0);
          assert.ok(close(total / n, avg), `round ${k}: ${total / n} vs ${avg}`);
        });
      });
    }
  }

  test("index 0 is the start and n counts members", () => {
    const r = run();
    const [child] = cohortSeries(r, cohorts(r.town.blobs, "age"), "perception");
    assert.equal(child.values[0], 50);
    assert.equal(child.n, child.members.length);
  });

  test("an empty cohort has no values", () => {
    const r = run(4);
    const series = cohortSeries(r, cohorts(r.town.blobs, "shape"), "interest");
    assert.deepEqual(series[5].values, []);
    assert.equal(series[5].n, 0);
  });

  test("a loading or empty run gives empty series without throwing", () => {
    const empty: CohortRun = { town: { blobs: [] }, rounds: [] };
    for (const split of ["age", "shape", "credulity", "special"] as const) {
      const series = cohortSeries(empty, cohorts(empty.town.blobs, split), "perception");
      assert.ok(series.every((s) => s.n === 0 && s.values.length === 0));
    }
    assert.deepEqual(townMean(empty, "perception"), []);
    assert.deepEqual(townBand(empty, "interest"), { low: [], high: [] });
  });
});

describe("townBand and quantile", () => {
  test("quantile interpolates between neighbours", () => {
    assert.equal(quantile([], 0.5), 0);
    assert.equal(quantile([3, 1, 2], 0.5), 2);
    assert.equal(quantile([0, 10], 0.1), 1);
    assert.equal(quantile([0, 10, 20, 30, 40, 50, 60, 70, 80, 90, 100], 0.9), 90);
  });

  test("the band brackets the mean every round", () => {
    const r = run();
    const band = townBand(r, "perception");
    townMean(r, "perception").forEach((avg, k) => {
      assert.ok(band.low[k] <= avg && avg <= band.high[k]);
    });
  });
});

test("cohorts under ten are small", () => {
  assert.equal(isSmall(9), true);
  assert.equal(isSmall(10), false);
});

// The sim's golden run: a real RunLog, so the invariants are checked on real data too.
const GOLDEN = new URL("../../../internal/sim/testdata/golden_run.json", import.meta.url);

describe("the golden run", () => {
  const golden = JSON.parse(readFileSync(GOLDEN, "utf8")) as RunLog;

  for (const split of ["age", "shape"] as const) {
    test(`${split} cohorts' weighted mean is the town mean, within 0.1 of avgPerception`, () => {
      const series = cohortSeries(golden, cohorts(golden.town.blobs, split), "perception");
      const town = townMean(golden, "perception");
      golden.rounds.forEach((r, k) => {
        const total = series.reduce((sum, s) => sum + (s.n ? s.values[k + 1] * s.n : 0), 0);
        assert.ok(close(total / golden.town.blobs.length, town[k + 1]));
        // avgPerception averages unrounded scores; the per-blob log is rounded to 0.1.
        assert.ok(Math.abs(town[k + 1] - r.avgPerception) <= 0.1, `round ${k}`);
      });
    });
  }
});
