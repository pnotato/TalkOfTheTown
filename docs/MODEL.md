# Model

Exact numbers for the simulation. `docs/BLOBS.md` says what blobs are like; this file says how many and how likely.
Every rule is cited or marked *(design)*. References use the numbering in [BLOBS.md](./BLOBS.md#references).
Section headings are stable anchors. Reference them from Go constants, e.g. `// MODEL.md#shapes`.

# Population

All counts are for a town of `N = 100` blobs. Counts are exact, not sampled: the generator places exactly these numbers and then shuffles *(design)*.
For other `N`, scale each count and round with largest remainder so totals still match *(design)*.

## Generation order

`NewTown(seed)` builds the town in this order, from one seeded RNG *(design)*:

1. Age groups ([#ages](#ages)).
2. Families ([#families](#families)), taking adults and children from step 1.
3. Shapes ([#shapes](#shapes)): families first, then everyone else.
4. Leaders ([#leaders](#leaders)).
5. Recluses ([#recluses](#recluses)).
6. Trait tags ([#traits](#traits)).
7. Homes and neighbourhoods ([#homes](#homes), [#neighbourhoods](#neighbourhoods)).
8. Starting scores ([#starting-scores](#starting-scores)).

## Ages

Ages are dealt from these bands, which copy Canada's age mix in StatCan table 17-10-0005 [47]:

| Group | Band: blobs | Total |
|---|---|---|
| Child | 5–9: 7, 10–14: 8, 15–17: 5 | 20 |
| Adult | 18–24: 8, 25–34: 14, 35–44: 14, 45–54: 12, 55–64: 12 | 60 |
| Elder | 65–69: 6, 70–74: 5, 75–79: 4, 80–84: 3, 85–94: 2 | 20 |
| **Total** | | **100** |

- Within a band, age is a uniform integer, both ends included *(design)*.
- No blob is under 5 *(design)*: a toddler passes no news on. The 20 children stand for everyone under 18.
- Elder ages stop at 94 *(design)*: 95+ is too few people to give a blob at N = 100.
- Children under 13 read social media but do not post ([BLOBS.md](./BLOBS.md#age)). Expect about 12 of the 20 children to be under 13.

## Families

| Family type | Families | Adults each | Children each | Share of families | Source |
|---|---|---|---|---|---|
| Two-parent | 7 | 2 | see below | 70% | *(design)*, [15] |
| Single-parent | 3 | 1 | see below | 30% | *(design)*, [15] |
| **Total** | **10** | **17 adults** | **20 children** | **100%** | |

| Children in family | Families | Children | Share of families |
|---|---|---|---|
| 1 | 3 | 3 | 30% |
| 2 | 4 | 8 | 40% |
| 3 | 3 | 9 | 30% |
| **Total** | **10** | **20** | **100%** |

- 10 families *(design)*. This is the smallest count that places all 20 children with at most 3 children per family.
- Every child belongs to exactly one family *(design)*. No child lives without a parent.
- Every family has at least 1 parent and at least 1 child ([BLOBS.md](./BLOBS.md#special-traits)).
- Single-parent share is 30% of families with children. Single parents are common in Canada [15]; the exact share is *(design)*, unverified against census tables, chosen near the lone-parent share of families with children.
- Assign child counts to families by shuffling the list `[1,1,1,2,2,2,2,3,3,3]` *(design)*. Child count is independent of family type.
- Parents are drawn from Adults only (18–64) *(design)*. Elders are not parents in a family.
- Each parent is at least 18 years older than their oldest child and at most 45 years older than their youngest *(design)*.
  - The first parent is the first free adult, in shuffled order, whose age fits.
  - A second parent is the free adult whose age fits and is closest to the first parent's.
  - If no free adult fits, redraw one's age within the allowed range. This is rare.
- Family sizes are therefore 2–5 blobs. Totals: 37 blobs in families (17 adults + 20 children), 63 not in a family.
- All members of a family share one shape ([BLOBS.md](./BLOBS.md#special-traits)).
- Trait tags are rolled per blob, not inherited [16].
- Family membership is shown as the special tag `family-oriented` on every family member *(design)*. It does not count toward the 1–3 tags in [#traits](#traits).

## Shapes

| Shape | Count | Share | Source |
|---|---|---|---|
| Square | 17 | 17% | *(design)* |
| Circle | 17 | 17% | *(design)* |
| Triangle | 17 | 17% | *(design)* |
| Star | 17 | 17% | *(design)* |
| Tear | 16 | 16% | *(design)* |
| Capsule | 16 | 16% | *(design)* |
| **Total** | **100** | **100%** | |

- Shapes are fictional cultures. No census maps onto them, so shares are equal *(design)*. 100 / 6 rounds to four 17s and two 16s.
- Which two shapes get 16 is fixed as above, not random *(design)*, so runs differ only by seed.
- Assign families first: give families 1–6 one shape each (shuffled), and families 7–10 four different shapes from the six (shuffled) *(design)*. No shape has more than 2 families; the largest two families total 10 blobs, below the 16 slots of any shape.
- Fill each shape's remaining slots from the 63 non-family blobs, shuffled *(design)*.
- Every shape has the same trait mix in expectation: tags are rolled after shape, independent of it ([BLOBS.md](./BLOBS.md#shape)). No shape is "the gullible one".

## Leaders

- Exactly 1 leader per shape, so 6 leaders ([BLOBS.md](./BLOBS.md#special-traits)).
- The leader is chosen uniformly from that shape's Adults and Elders *(design)*. Not a child.
- A leader is not a recluse *(design)*: a leader must talk in person.
- A leader may be a parent *(design)*.
- A leader always has `charismatic` ([BLOBS.md](./BLOBS.md#special-traits)). It fills the persuasiveness category; see [#traits](#traits).
- `leader` is a special tag. It does not count toward the 1–3 tags.
- Leader status never changes during a run ([BLOBS.md](./BLOBS.md#special-traits)).

## Recluses

| Group | Count | Share of town |
|---|---|---|
| Recluse | 5 | 5% |
| Not recluse | 95 | 95% |
| **Total** | **100** | **100%** |

- 5% recluse *(design)*. No verified source for a "stays home, online only" share; treat as tunable.
- Recluses are drawn uniformly from non-family, non-leader Adults and Elders *(design)*. A parent must talk to their child in person; a child cannot live alone.
- `recluse` is a special tag. It does not count toward the 1–3 tags.

## Traits

### Tag count

| Tags | Share | Source |
|---|---|---|
| 1 | 25% | *(design)* |
| 2 | 60% | *(design)* |
| 3 | 15% | *(design)* |
| **Total** | **100%** | |

- Most blobs have 2 tags, some 1 or 3 ([BLOBS.md](./BLOBS.md#traits)). The split is *(design)*.
- Counts are sampled per blob, not fixed. Expected tags per blob: 1.9.
- Max 1 tag per category ([BLOBS.md](./BLOBS.md#traits)).
- Only the 3 personality categories count. `family-oriented`, `recluse` and `leader` are extra.

### Tag choice

Per blob: roll the tag count, choose that many distinct categories uniformly at random, then pick low or high in each chosen category with these odds *(design)*:

| Category | Low tag | Low | High tag | High | Total |
|---|---|---|---|---|---|
| Credulity | `skeptic` | 50% | `gullible` | 50% | 100% |
| Socialness | `quiet` | 80% | `chatty` | 20% | 100% |
| Persuasiveness | `unconvincing` | 50% | `charismatic` | 50% | 100% |

- A category that is not chosen means average for that category.
- Each category is chosen with probability 1.9 / 3 ≈ 63%.

### Resulting tag rates

| Category | Low | Average (no tag) | High | Total |
|---|---|---|---|---|
| Credulity | 31.7% | 36.6% | 31.7% | 100% |
| Socialness | 50.7% | 36.6% | 12.7% | 100% |
| Persuasiveness | 31.7% | 36.6% | 31.7% | 100% |

- These follow from the two tables above; they are not separate inputs.
- `chatty` ≈ 13%: a small minority does most of the sharing [13], [14]. The exact share is *(design)*.
- Credulity and persuasiveness are symmetric *(design)*. Tag rates do not depend on shape or age ([BLOBS.md](./BLOBS.md#shape), [BLOBS.md](./BLOBS.md#age)).

### Leaders

- A leader's persuasiveness is fixed to `charismatic`. Roll the tag count as normal; persuasiveness is always one of the chosen categories, and the rest are chosen uniformly from credulity and socialness *(design)*.

## Homes

| Home type | Homes | Blobs each | Blobs | Source |
|---|---|---|---|---|
| Family home | 10 | 2–5 | 37 | [#families](#families) |
| Two-person home | 24 | 2 | 48 | [48] |
| One-person home | 15 | 1 | 15 | [48] |
| **Total** | **49** | | **100** | |

- Each family lives in one home together *(design)*.
- One-person homes are 15 / 49 ≈ 31% of homes, close to Canada's 2021 Census [48].
- All 5 recluses live alone *(design)*. The other 10 who live alone are drawn at random from the 58 other non-family blobs.
- The 48 left share two-person homes with someone near their own age: sort them by age and pair neighbours *(design)*. Pairs ignore shape, so they act as bridges between shapes [28].
- Every blob has exactly one home. Homes never change during a run *(design)*.

## Neighbourhoods

| Neighbourhood | Homes | Share of homes |
|---|---|---|
| 1 | 10 | 20.4% |
| 2 | 10 | 20.4% |
| 3 | 10 | 20.4% |
| 4 | 10 | 20.4% |
| 5 | 9 | 18.4% |
| **Total** | **49** | **100%** |

- 5 neighbourhoods *(design)*.
- Shuffle the 49 homes and deal them round-robin into neighbourhoods 1–5 *(design)*. Neighbourhood 5 gets 9 homes, the rest 10.
- Neighbourhoods are not sorted by shape *(design)*, so Tears' "neighbours, any shape" ([BLOBS.md](./BLOBS.md#shape)) mixes shapes.

## Starting scores

People do not all start neutral. Starting scores copy how Canadians answered a 2025 poll about AI (1,001 adults) [49]. Each answer is given a score *(design)*, and each age band gets its own mix of answers:

| `perception` | 80 | 62 | 50 | 38 | 20 |
|---|---|---|---|---|---|
| Under 35 | 19% | 33% | 9% | 21% | 18% |
| 35–54 | 7% | 32% | 15% | 28% | 18% |
| 55+ | 4% | 26% | 18% | 30% | 22% |

| `interest` | 45 | 23 | 12 | 3 |
|---|---|---|---|---|
| Under 35 | 21% | 45% | 24% | 10% |
| 35–54 | 16% | 40% | 32% | 12% |
| 55+ | 5% | 42% | 38% | 15% |

- The poll asked adults. Under-18s use the "under 35" row *(design)*.
- Scores are dealt like a deck, not rolled, so each band holds the poll's mix: shuffle the band, and blob `j` of `n` takes the answer at percentile `(2j + 1) × 50 / n`. Shuffle again for interest *(design)*.
- Then each score gets a whole-number jitter: ±6 for perception, ±3 for interest *(design)*. Scores stay in 0–100.
- Expect a mean perception of about 48 (spread, as a standard deviation, about 19) and a mean interest of about 21 (spread about 12).
- `emotions` start at calm 100 and everything else 0 *(design)* ([#emotions](#emotions)).
- A blob's starting scores are also where it drifts back to ([#decay](#decay)).

## Names

- Each blob gets a unique fictional name. Draw without replacement from a fictional name list in content data *(design)*. No real people.

# Interactions

Numbers for the round loop. Turns [BLOBS.md#interactions](./BLOBS.md#interactions) into rules.
All randomness comes from the run's one seeded RNG, drawn in a fixed order *(design)*. Same seed and choices give the same run.
The one exception is movement, which has its own seeded RNG ([#movement](#movement)).
`clamp(x, lo, hi)` limits `x` to `[lo, hi]`. Scores are `float64` inside the sim and rounded only for display *(design)*.

## Run state

Per blob, on top of [#starting-scores](#starting-scores) *(design)*:

| Field | Type | Range | Start | Reset |
|---|---|---|---|---|
| `heard` | float or none | 0–100 | none | none at each announcement; what shipped at each ship |
| `sources` | set of speaker ids | 0–100 ids | empty | empty at each announcement; just the company at each ship |
| `newsAt`, `spark` | round, float | 0–49, 0–1 | | when its latest news came and how fresh it was ([#novelty](#novelty)) |
| `F` | emotion mix, 7 floats | each 0–100, adding up to 100 | calm 100 | never ([#emotions](#emotions)) |

- `heard` is the claim strength this blob currently believes, or after a ship how good it thinks the product is. None means it has not heard the current story.
- The company itself is source id `-1`.

Town-wide *(design)*:

| Field | Type | Range | Start |
|---|---|---|---|
| `broken` | int | 0–5 | 0 |
| `credibility` | float | 0.30–1.00 | 1.00 |

## Round order

Each round `r` (0–49) runs these steps in order *(design)*:

```
if r % 10 == 0: announce(story[r/10])          // #announcements
if r % 10 == 8: ship(story[r/10])              // #shipping
repeat 10 times: move every blob one tick      // #movement
for b in shuffled(blobs): act(b)               // #actions
for b in blobs: drift back to where it started // #decay
for b in blobs: calm_down(b.F)                 // #calming-down
record town averages
```

- Updates from a hearing apply at once, so a blob told something early in a round can retell it later that round *(design)*. The order is shuffled every round from the run's RNG, so no blob gets a head start.
- Movement and the social steps do not read each other yet: walking changes no score, and partner choice does not look at positions *(design)*.

## Movement

Between conversations the blobs wander the city on its walk graph, without ever bumping into each other.

| Constant | Value | Meaning | Source |
|---|---|---|---|
| `TicksPerRound` | 10 | movement ticks per round; each tick a blob moves at most one edge or stays put | *(design)* |
| `WanderMinHops` | 3 | fewest hops to a new goal | *(design)* |
| `WanderMaxHops` | 20 | most hops to a new goal | *(design)* |
| `DwellMinTicks` | 2 | shortest stay at a goal | *(design)* |
| `DwellMaxTicks` | 12 | longest stay at a goal (before any extra ticks, below) | *(design)* |
| `StuckTicks` | 10 | a walker that has not moved for this many ticks in a row picks a new goal (a rare backstop; see "Why step 4") | *(design)* |
| `MinSep` | 1.2 | closest two blobs ever get, standing or moving: 2 × the blob radius 0.6 | *(design)*, `nav.DefaultParams()` |

- The walk graph is the city's standing spots plus extra nodes on crosswalks and round corners ([engine/NAV_GRAPH.md](./engine/NAV_GRAPH.md)). An edge is at most 1.95 units long.
- Goals and spawn points are only nodes that `Graph.GoalOK` accepts: standing spots in the graph's 2-core that are not pocket corners *(design)*. Other goals can wedge blobs for good ([engine/PIBT.md](./engine/PIBT.md#liveness-blobs-keep-reaching-their-goals)).

### Movement RNG

Movement draws from its own source, `NewMoveRNG(seed)` = PCG(seed, `0x6d6f7665`), the second word being `"move"` in ASCII *(design)*. It is the one exception to "all randomness comes from the run's one seeded RNG":

- The social sim's draws are exactly what they were before movement existed, so movement changed no event, score or moment.
- Movement depends on the seed only, never on the player's choices. A run with fewer choices is still an exact prefix of the full run, paths included.

### Spawn

Before round 0, in this order *(design)*:

1. Positions: one node per blob, distinct, uniform over the goal nodes.
2. Tiebreaks: a random permutation of `0..n-1`, one value per blob, fixed for the run.
3. Each blob's spawn node is its goal, so on the first tick every blob arrives and starts dwelling for a random time (step 3 below). Departures are staggered.

### Each tick

Blobs update in id order *(design)*:

1. A dwelling blob counts down by 1, even if it was pushed off its node.
2. When its count reaches 0, it picks a new goal uniformly from the goal nodes `WanderMinHops..WanderMaxHops` hops from where it stands, leaving out every other blob's goal. If none qualifies, it dwells 1 more tick and tries again.
3. A walking blob standing on its goal starts dwelling for `DwellMinTicks..DwellMaxTicks` ticks, uniform. It dwells on that tick and the next ones, and picks a new goal on the tick its count reaches 0.
4. A walking blob that has not moved for `StuckTicks` ticks in a row picks a new goal the same way as in step 2, if one qualifies, and its `ticksSinceGoal` starts again from 0. If none qualifies, it keeps its goal.

Then every blob moves at once, in one PIBT planner step ([engine/PIBT.md](./engine/PIBT.md)):

- A dweller's goal is the node it is dwelling at, so it steps back if pushed off. Goals are therefore always distinct.
- Priority: `ticksSinceGoal × 2^16 + tiebreak` for walkers, `tiebreak` for dwellers. Higher plans first and wins. A walker gains priority every tick until it arrives, which is what keeps every blob reaching its goals.
- Guarantees each tick: no two blobs on one node, no two blobs swapping nodes, and no two blobs closer than `MinSep` at any moment of the tick.
- Why step 4: a walker that outranks a blob it can never push would wait behind it for ever, and so would everyone queued behind it. A new goal drops its priority to the bottom, so the blob in front can move off on its own *(design)*. On the city it is a rare backstop. The walk graph has no node where a blob stepping in from one side clashes with every way out (a *trap entry*, ruled out by `CheckGraph` rule 4; see [engine/PIBT.md](./engine/PIBT.md#liveness-blobs-keep-reaching-their-goals)). Over seeds 1–200 step 4 fired 5 times in all, and turning it off changes no run on seeds 1–40: every blob reached at least 15 goals in a 50-round run (mean 23.3). Before trap entries were ruled out, 72 city nodes had one and step 4 fired about 14 times per run; without it, 29 of 40 seeds had a blob reach fewer than 2 goals.

## Announcements

- 5 stories per run, at rounds 0, 10, 20, 30, 40 ([GAME LOOP.md](./GAME%20LOOP.md)).
- Each story has `claimed` (0–100) and `delivered` (0–100). See [#claim-scale](#claim-scale).
- On announce, every blob's `heard` and `sources` reset *(design)*. Old stories live on only in perception, interest and `credibility`.
- The company reaches directly: all 6 leaders, plus each other blob with probability 0.30 *(design)*. Leaders "share news from outlets" ([BLOBS.md](./BLOBS.md#special-traits)), [18]. Expect about 34 of 100 blobs.
- A direct hearing is `hear(b, c = claimed, tone = 50 + claimed/2, k = cred(b) × credibility)`. See [#influence](#influence).
- The log lists who the company reached (`moments[].reached`).
- Content lives in `internal/sim/content/announcements.json`, loaded by `content.LoadAnnouncements()`. Company: Outrage AI Company (fictional).
- The file has `"label": "SIMULATED"`. The UI must show this label wherever content appears.
- An option counts as honest when `|claimed − delivered| ≤ 5` *(design)*.

## Actions

A blob with `heard == none` cannot pass the story on, so it does not talk or post. It may still scroll social media *(design)*.
Otherwise, per round:

```
keen    = min(0.90, soc(b) + 0.50 * b.interest/100 + 0.20 * |b.perception - 50|/50 + 0.20 * b.F[anger]/100)
pActive = keen * novelty(b)                    // #novelty
if b.heard == none or rng() >= pActive: idle
else if rng() < pPost(b):     post             // #posting
else if b.recluse:            scroll           // #scrolling
else:                         talk

if idle and rng() < ScrollChance: scroll
```

| Socialness tag | `soc(b)` | Source |
|---|---|---|
| `quiet` | 0.15 | *(design)* |
| none | 0.35 | *(design)* |
| `chatty` | 0.70 | *(design)*, [13], [14] |

- Chance to share rises with interest, not perception [1], [2]. Weight 0.50 per 100 points of interest *(design)*.
- Blobs far from neutral talk more [30]. Weight 0.20 at perception 0 or 100 *(design)*.
- Angry blobs talk more ([#feelings-change-behaviour](#feelings-change-behaviour)).
- Cap 0.90 so nobody acts every round *(design)*.
- Recluses never talk in person ([BLOBS.md](./BLOBS.md#special-traits)). When one would have talked, it reads a post instead. Most people online read far more than they post [13], [14].

### Novelty

News gets old. A blob talks most in the rounds after the story is new to it, and less and less after that:

```
novelty(b) = NoveltyFloor + (1 − NoveltyFloor) × spark × e^(−k / NoveltyTau)
k          = rounds since the blob's latest news
```

| Constant | Value | Meaning | Source |
|---|---|---|---|
| `NoveltyFloor` | 0.08 | share of its talk a blob keeps when the news is old | *(design)*, tuned to [#targets](#targets) |
| `NoveltyTau` | 1.9 | rounds for the rest to fade to about a third | *(design)*, tuned to [#targets](#targets) |
| `ShipSpark` | 0.25 | how fresh a ship is when it is just what a blob heard | *(design)* |
| `ShipSparkGap` | 0.0015 | extra freshness per point between what shipped and what the blob heard | *(design)* |

- A blob's latest news is when it first heard the story (`spark` = 1), or the ship: `spark = w × (0.25 + 0.0015 × |gap|)`, at most 1, with `w` and `gap` from [#shipping](#shipping).
- Hearing the same story again is not news. It does not restart the clock.
- So talk jumps at each announcement, fades over about 4 rounds to half, and jumps again when the product ships. That is the shape of real interest in product launches ([#targets](#targets)).

### Posting

`pPost(b)` is the chance that a blob who acts posts instead of talking: its age's chance times its socialness.

| Age | Chance | Source |
|---|---|---|
| 0–12 | 0 (never posts) | ([BLOBS.md](./BLOBS.md#age)), [35] |
| 13–17 | 0.50 | *(design)*, [36] |
| 18–34 | 0.36 | *(design)*, order from [51] |
| 35–64 | 0.28 | *(design)*, order from [51] |
| 65+ | 0.15 | *(design)*, order from [51] |

| Socialness tag | × | Source |
|---|---|---|
| `quiet` | 0.10 | *(design)*, [13], [14] |
| none | 0.20 | *(design)*, [13], [14] |
| `chatty` | 1.60 | *(design)*, [13], [14] |

- Posting is heavy-tailed: a few blobs write most posts and most blobs write none. In runs, the top 25 blobs write over 90% of posts.

| Constant | Value | Meaning | Source |
|---|---|---|---|
| `ScrollChance` | 0.01 | chance per round that a blob who did not act scrolls social media | *(design)*, [#scrolling](#scrolling) |

## Partner choice

A talking blob `a` picks one partner `b` from all blobs except itself and recluses, with weight *(design)*:

```
w(a, b) = home(a,b) × hood(a,b) × shape(a,b) × age(a,b)
```

| Factor | Same | Different | Source |
|---|---|---|---|
| `home` (same home, incl. family) | 4.0 | 1.0 | *(design)*, [4] |
| `hood` (same neighbourhood) | 2.0 | 1.0 | *(design)*, [20] |
| `shape` (same shape) | 1.5 | 1.0 | *(design)*, [20] |
| `age` (within 10 years) | 3.0 | 1.0 | *(design)*, [50] |

- Range of `w`: 1.0–36.0.
- People mostly meet people near their own age [50]. With 3.0, about half of talks are between blobs within 10 years of each other.
- Partner choice is who you meet. How much you believe them is [#trust](#trust); keep them separate *(design)*.
- Weight is the same for every shape, so contact patterns do not make a shape more exposed *(design)*.
- Mixed two-person homes and mixed neighbourhoods carry news across shapes [28].
- Recluses are never chosen as partners ([BLOBS.md](./BLOBS.md#special-traits)). Under-13s can be chosen.

## Trust

`trust(listener l, speaker s)`, range 0.75–3.0. Set by the listener's shape *(design within cited directions)*:

| Listener shape | Trust high | High | Everyone else | Source |
|---|---|---|---|---|
| Square | Same shape | 1.8 | 0.80 | [19], [21] |
| Circle | Everyone | 1.0 | 1.0 | [19] |
| Triangle | Age within ±10 years | 1.6 | 0.75 | [20] |
| Star | Own shape's leader | 3.0 | 0.95 (1.0 for own shape) | [18] |
| Tear | Same neighbourhood | 1.75 | 0.75 | [20] |
| Capsule | Same family | 3.0 | 0.92 | [22] |

Modifiers, applied after the table, then `clamp(t, 0.75, 3.0)`:
- Child listener (0–17) hearing their own parent: × 2.0 [4], [5].
- Elder listener (65+): × 1.2 [6]. This is trust, not credulity ([BLOBS.md](./BLOBS.md#age)).
- Company as speaker (`-1`): trust 1.0 for everyone *(design)*.
- The values are chosen so each shape's town-average trust is near 1.0 *(design)*. Shape sets **who** is trusted, not **how much**. Measured over seeds 1–100: 0.98 (Capsule) to 1.04 (Circle). `TestTrustIsEvenAcrossShapes` keeps every shape in 0.9–1.1.

## Influence

One hearing. Listener `l`, speaker `s`, claim strength `c` (0–100), tone `T` (0–100):

```
k     = cred(l) × pers(s) × trust(l, s) × channel × repeat(l, s) × credibility
alpha = min(0.50, 0.10 × k)
l.perception += alpha × (T - l.perception)
l.heard  = c                                   if l.heard == none
         = (l.heard × n + c) / (n + 1)         else, n = len(l.sources)
l.interest += min(0.50, InterestRate × 0.10 × k / credibility × novelty(l)) × ((50 + c/2) - l.interest)
l.sources.add(s)
```

- Scores move a fraction toward a target, so they never overshoot 0 or 100 *(design)*.
- Interest moves toward how exciting the story sounds, `50 + c/2`: a bolder claim pulls it higher [25], and any news pulls it above 50 *(design)*.
- Interest moves faster than perception (`InterestRate` = 5), but only while the story is new to the listener ([#novelty](#novelty)). Hearing old news again stirs little *(design)*.
- Interest leaves `credibility` out: people follow and share news about a company they do not believe [1], [2]. Lost credibility costs perception, not attention *(design)*.
- `alpha` range: 0 to 0.50. Typical (all average, trust 1): 0.10.
- Cap 0.50: no single hearing moves a blob more than halfway *(design)*.

Perception moves toward the tone `T`, which is mostly what the teller thinks of the company:

```
opinion  = clamp(p + ToneBend × (p − 50), 0, 100)                                  // p = s.perception
T        = opinion                                                                 once the product has shipped
         = opinion + ToneHype × credibility × p/100 × ((50 + c/2) − opinion)        before that
```

| Constant | Value | Meaning | Source |
|---|---|---|---|
| `ToneBend` | 0.20 | people put their opinion a bit more strongly than they hold it | *(design)*, [27] |
| `ToneHype` | 0.50 | how much of the claim's shine a fan passes on | *(design)* |

- So gossip cuts both ways. Someone who likes the company talks it up, and someone who dislikes it talks it down.
- Before the ship, a fan also repeats the claim's promise. The less the teller likes the company, and the less the town believes it, the less of that comes through. After the ship there is a real product to judge, so no hype is left.
- Examples, for a claim of 90 and credibility 1: a teller at 80 gives 89.6, at 50 gives 61.3, at 20 gives 22.1.

| Credulity tag | `cred(l)` | Source |
|---|---|---|
| `skeptic` | 0.6 | *(design)*, [10], [11] |
| none | 1.0 | |
| `gullible` | 1.5 | *(design)*, [10], [11] |

| Persuasiveness tag | `pers(s)` | Source |
|---|---|---|
| `unconvincing` | 0.6 | *(design)*, [12] |
| none | 1.0 | |
| `charismatic` | 1.5 | *(design)*, [12] |
| company (`-1`) | 1.0 | *(design)* |

| Channel | `channel` | Source |
|---|---|---|
| In person | 1.0 | *(design)* |
| Social media post | 0.5 | *(design)* |
| Company announcement | 1.0 | *(design)* |

### Repeat

```
repeat(l, s) = 0.5                                          if s in l.sources
             = 1.0 + 0.25 × min(len(l.sources) - 1, 4)      if len(l.sources) >= 1
             = 1.0                                          if l.sources is empty
```

- Hearing again counts [23]. A new source counts more than the same source twice [24].
- Same source again: × 0.5 *(design)*.
- New source: +0.25 per distinct earlier source beyond the first, up to × 2.0 at 5+ *(design)*.
- Range: 0.5–2.0.
- Note: `len(l.sources) - 1` uses the count **before** adding `s`.

## Drift

Each retelling changes the claim strength the next blob hears. Deterministic, so the stub brain can apply it *(design)*:

```
c_told = clamp(s.heard + lean(s) + post + 0.10 × (s.perception − 50), 0, 100)
```

| Teller | `lean` (points per retelling) | Source |
|---|---|---|
| `gullible` | +8 | *(design)*, [10], [27] |
| none | 0 | *(design)* |
| `skeptic` | −6 | *(design)*, [10], [27] |

| Channel | `post` | Source |
|---|---|---|
| In person | 0 | |
| Social media post | +2 | *(design)*, [25] |

- The teller bends the story to fit their view [27]: ±5 points at perception 0 or 100. Gullible blobs blow it up and skeptics play it down.
- On average a retelling barely changes the story (about +1 point). It is which people it passes through that decides whether it grows or shrinks.
- Range of one step: −11 to +15 points before clamping.
- After a ship, what is retold is the product: `s.heard` starts again from `delivered` ([#shipping](#shipping)).
- The number drives the sim. What a teller actually says is written after the run by a voice, which is told `c_told` and never changes it (`BRAIN=anthropic` uses a model; see [THINKING.md](./THINKING.md)).

## Social media

Most posts reach a handful of readers and a few reach a crowd:

```
readers = clamp(floor(ReadersMin × fame(s) × u^(−1/ReadersTail)), 1, ReadersMax)      // u uniform in (0, 1]
fame(s) = pers(s), × ReadersLeader for a leader
```

| Constant | Value | Meaning | Source |
|---|---|---|---|
| `ReadersMin` | 1.4 | the smallest audience, before rounding down | *(design)* |
| `ReadersTail` | 1.15 | how heavy the tail is; smaller is heavier | *(design)* |
| `ReadersMax` | 30 | the biggest audience | *(design)* |
| `ReadersLeader` | 2.0 | leaders reach this many times as many | *(design)*, [18] |

- A few accounts get most of the attention online [13]; the exact numbers are *(design)*. In runs, the median post has 2 readers and 1 in 20 has 22 or more.
- Charismatic blobs and leaders reach more readers, unconvincing ones fewer.
- The readers are distinct blobs drawn uniformly from everyone except `s`, including recluses and under-13s *(design)*. No feed algorithm.
- Each reader gets `hear(reader, c_told, T, k)` with `channel = 0.5`.
- Posts reach across shapes and neighbourhoods; in-person talk mostly does not [28].

## Scrolling

A blob who did not talk or post may still scroll social media *(design)*:

- Chance: `ScrollChance = 0.01` per round *(design)*. With posts' own readers, about 6 in 10 blobs read a post in each story. A recluse also scrolls whenever it would otherwise have talked.
- A scroller reads one post drawn uniformly from the feed, by a blob other than itself. It then gets `hear(reader, c_told, T, k)` with `channel = 0.5`, exactly as a post's readers do.
- Scrolling is how under-13s and recluses read: both may scroll. Scrolling is not posting.
- A blob that has heard nothing may still scroll, so social media can be its first contact with a story.
- The feed holds every post since the latest announcement or ship, oldest first. Old stories live on only in perception, interest and credibility ([#announcements](#announcements)), and once a product ships nobody reads the old hype.
- Drawn from the run's RNG with every other action, so the same seed and choices give the same scrolls.

## Decay

Every round, after all actions, each blob drifts back toward where it started:

```
interest   += 0.08 × (starting interest − interest)
perception += 0.03 × (starting perception − perception)
```

- Interest has a half-life of about 8 rounds without new hearings *(design)*. So it falls back part of the way in each story and the rest adds up over a run. Talk fades much faster, through [#novelty](#novelty).
- Perception comes back slowly: half-life about 23 rounds *(design)*. Over a run, one broken promise takes about 30 rounds to fade by half, because credibility stays lost ([#shipping](#shipping)). A debunked claim never fully wears off in a run [32].
- Coming back to their own starting point, not to one value, is also what keeps fans and critics apart.

## Emotions

Every blob also has an emotion mix `F`: seven shares in percent that always add up to 100 *(design)*. Six are basic emotions from Plutchik's wheel [42]; disgust and anticipation are left out, folded into anger and surprise *(design)*. The seventh, calm, is the part of the blob nothing has stirred.

| Emotion | Face and colour in the scene |
|---|---|
| `calm` | flat, grey |
| `joy` | smile, gold |
| `trust` | sleepy, green |
| `surprise` | o, orange |
| `fear` | worried, purple |
| `sadness` | frown, blue |
| `anger` | angry, red |

- Every blob starts at calm 100 ([#starting-scores](#starting-scores)).
- Emotions change no score. Perception, interest, `heard`, credibility and drift never read `F` *(design)*.
- Emotions do change one draw: anger makes a blob more likely to act that round ([#feelings-change-behaviour](#feelings-change-behaviour)). This replaces the earlier rule that emotions changed no event or draw. Through extra hearings, anger reaches scores indirectly; that is intended.
- A blob wears the face and colour of its biggest share. Calm wins ties, so a blob only changes colour once a feeling outweighs its calm *(design)*. That rule lives in the client (`moodForEmotions` in `web/src/scene/blobMood.ts`), since the sim only logs the mix.
- The log records each blob's mix after every round, each share rounded to a whole percent (`Round.emotions`), and the starting mix on `Blob.emotions`.

### Constants

All names are Go constants in `internal/sim`. Values are *(design)* unless a source is given.

| Constant | Value | Unit | Meaning | Source |
|---|---|---|---|---|
| `FeelRate` | 0.60 | fraction | base blend rate of one hearing | *(design)* |
| `FeelCap` | 0.90 | fraction | most one hearing can move `F` | *(design)* |
| `ShipFeelRate` | 0.009 | per point of gap | blend rate at a ship | *(design)* |
| `ShipFeelCap` | 0.80 | fraction | most one ship can move `F` | *(design)* |
| `AngerHalfGap` | 20 | claim points | effective let-down at which a ship's feeling is half anger | *(design)* |
| `GrudgeStep` | 0.05 | per broken promise | how much each earlier broken promise sharpens the next let-down | *(design)*, [43], [44] |
| `GrudgeCap` | 1.2 | multiplier | most the grudge can sharpen a let-down | *(design)* |
| `AngerActBoost` | 0.20 | probability at anger 100 | extra chance to act in a round | *(design)*, [39], [45] |
| `CalmRate` | 0.10 | per round | fade toward calm, every feeling but anger | *(design)* |
| `AngerCalmRate` | 0.04 | per round | fade toward calm, anger | *(design)*, [46] |
| `SourWeight` | 0.50 | fraction | how much of the company's lost credibility a retelling carries as anger | *(design)* |

| Credulity tag | `ire(b)` | Source |
|---|---|---|
| `skeptic` | 1.5 | *(design)*, [43] |
| none | 1.0 | |
| `gullible` | 0.6 | *(design)* |

- `ire` is how hard a blob takes a let-down. Skeptics hold the company to what it said; gullible blobs make excuses for it *(design)*. Shape plays no part.
- `ire` scales anger, and how much perception a let-down costs ([#shipping](#shipping)). It never makes a blob believe more or less; that is `cred` ([#influence](#influence)).
- Expectation-disconfirmation drives dissatisfaction [29]; a sense of betrayal turns it into anger and a desire for revenge [43]. No source gives a per-trait multiplier, so 1.5 and 0.6 are *(design)*.

### What a hearing carries

Every hearing carries an emotion mix `M`, the same way it carries a claim and a tone *(design)*:

```
news(c)  = (1 − c/100) × honest + (c/100) × bold
honest   = trust 60, joy 20, calm 20
bold     = surprise 50, joy 30, fear 20
sour     = SourWeight × (1 − credibility)                  // 0 until a promise is broken
told(c)  = (1 − sour) × news(c) + sour × (anger 100)

company announcement:  M = news(claimed)
retelling by s:        M[e]    = s.F[e] + s.F[calm]/100 × told(c_told)[e]    for e ≠ calm
                       M[calm] = s.F[calm]/100 × told(c_told)[calm]
post readers and scrollers get the poster's M as it was when posted
```

- Bold, novel claims stir surprise and fear; honest ones trust and joy. False news online inspires fear and surprise, true news trust and joy [25].
- A teller passes on what they feel. Whatever share of them is calm, the story speaks for itself *(design)*. A version that drift has blown up ([#drift](#drift)) is more startling.
- Once the company has broken a promise, people retell its news with an edge *(design)*. `sour` uses the current town `credibility` ([#shipping](#shipping)): 0 at 1.00, 0.10 at 0.80, 0.18 at 0.64, 0.35 at the floor 0.30. The company's own announcement is never sour.
- `M` adds up to 100 whenever `s.F` does.

### Spreading

```
k_feel     = cred(l) × pers(s) × trust(l, s) × channel × repeat(l, s)    // k from #influence, without credibility
arousal(M) = Σ w[e] × M[e] / 100
a          = min(FeelCap, FeelRate × k_feel × arousal(M) × ire(l)^(M[anger]/100))
l.F        = l.F + a × (M − l.F)
```

| Emotion | Arousal weight `w` | Source |
|---|---|---|
| `calm`, `joy`, `trust` | 1.0 | *(design)* |
| `surprise`, `fear` | 1.5 | *(design)*, [39] |
| `sadness` | 0.5 | *(design)*, [39] |
| `anger` | 2.0 | *(design)*, [40], [41] |

- Feelings pass from person to person [37], online as well as face to face [38].
- High-arousal feelings (awe, anger, anxiety) get shared more and sadness less [39]. Anger spreads further than joy [40], and moral outrage further still [41]. So a hearing of pure rage moves feelings 2× as far as a calm one and pure sadness 0.5× *(design values)*.
- `ire(l)^(M[anger]/100)` makes skeptics catch angry retellings faster and gullible ones slower, in proportion to how angry the hearing is *(design)*. A hearing with no anger is unaffected. Range: 0.6 (gullible, pure rage) to 1.5 (skeptic, pure rage).
- Chatty and charismatic blobs spread anger further through rules that already exist: `pers(s)` sets how far each hearing moves, and `soc(b)` how often they act ([#actions](#actions)). No extra factor *(design)*.
- Typical `a` (average blobs, trust 1, a calm hearing): 0.60. Cap 0.90 *(design)*, high enough that anger still spreads faster than calm news.
- A blend never overshoots: nobody catches more of a feeling than the hearing carries. Rage spreads but never snowballs by itself *(design)*. An earlier draft weighted each emotion separately and rescaled; anger then grew without limit, and honest runs ended all red.
- Credibility is left out of `k_feel`: a broken promise makes blobs doubt the company, not each other *(design)*.
- Computed in the same `hear` as [#influence](#influence), with `repeat` taken before `s` joins `l.sources`.

### Shipping feelings

At each ship, after the scores move ([#shipping](#shipping)), with the same `h`, `w` and `gap = delivered − h`. `broken` here is the count **before** this ship adds to it:

```
grudge = min(GrudgeCap, 1 + GrudgeStep × broken)

if gap >= 0:
    M    = joy 70, trust 30
    rate = w × min(ShipFeelCap, ShipFeelRate × gap)
else:
    d    = −gap × ire(b) × grudge                   // effective let-down
    M    = anger 100 × d/(d + AngerHalfGap), sadness the rest
    rate = w × min(ShipFeelCap, ShipFeelRate × d)
b.F += rate × (M − b.F)
```

- Small let-downs disappoint, big ones enrage *(design)*. For an average blob with no earlier broken promise: gap −10 is 33% anger, −20 is 50%, −45 is 69%.
- Anger lands unevenly on purpose. Three things set it per blob: how far drift pushed what it heard (`h`), its credulity (`ire`), and whether it heard at all (`w`). Real outrage sits in a minority, not the whole town [13], [41] *(design)*.
- Each broken promise sharpens the next let-down by 5%, up to 1.2× after 4 *(design)*. Anger left over from the last ship does most of the building up. Betrayal by someone trusted produces lasting anger and a wish to retaliate [43]; anger that gets an audience is expressed more next time [44].
- Getting more than you heard brings joy and trust *(design)*. `ire` and `grudge` do not scale good surprises.
- Rate 0.009 per point, cap 0.80 *(design)*. Blobs who never heard react at half weight, as with perception.

Worked values, gap −50, prior mix calm 50 / surprise 50, `broken` 0, `w` 1:

| Blob | `d` | Anger in `M` | `rate` | `F` after | Shows |
|---|---|---|---|---|---|
| `gullible` | 30 | 60% | 0.27 | calm 36, surprise 36, anger 16, sadness 11 | grey or orange |
| average | 50 | 71% | 0.45 | calm 28, surprise 28, anger 32, sadness 13 | red, just |
| `skeptic` | 75 | 79% | 0.68 | calm 16, surprise 16, anger 53, sadness 14 | red |

### Feelings change behaviour

In [#actions](#actions), `keen` has an anger term, `AngerActBoost × b.F[anger]/100`:

- Strong emotion makes people talk about it: most emotional episodes are shared with others [45]. High-arousal content, anger included, is shared more [39].
- 0.20 extra at anger 100, 0.10 at anger 50 *(design)*. The 0.90 cap still holds, and like all talk it fades as the news gets old ([#novelty](#novelty)).
- Read `F` at the moment `act(b)` runs, so anger caught earlier in the round counts *(design)*.
- A blob with `heard == none` still cannot talk or post. Anger raises how often it acts, not whether it can.
- Only anger counts *(design)*. Surprise and fear are also high-arousal [39], but leaving them out keeps hype from feeding itself before a ship.

### Calming down

Every round, after all actions:

```
for e ≠ calm:  r = AngerCalmRate if e == anger else CalmRate
               F[e] −= r × F[e]
F[calm] = 100 − Σ F[e≠calm]
```

- Other feelings fade with a half-life of about 6.6 rounds; anger with about 17 *(design)*.
- Emotions that are ruminated on, about events that matter, last longest [46]. A betrayal is that kind of event. [46] does not give anger its own rate, so 0.04 is *(design)*.
- The mix always adds up to 100, and with nothing new every feeling decays to calm.

### Never snowballs

- Every change to `F` is a blend toward a mix that adds up to 100, at a rate below 1. No share can pass 100 or go below 0.
- `grudge` is capped at 1.2 and `pActive` at 0.90.
- Anger can rise only from a let-down at a ship or from hearing someone angry. With no new let-downs, anger in the town falls every round once the angry blobs' hearings run out, because each hearing blends toward the teller's own anger and the teller is fading.
- `sour` is at most 0.35, so a retelling by a calm teller is at most 35% anger.

### Check

Mean of seeds 1–10, stub brain, measured by `TestBrokenPromisesSpreadRage`, which fails if any but the last row stops holding:

| Strategy (all 5 stories) | Check | Target | Measured |
|---|---|---|---|
| Bold | blobs showing red, mean of rounds 9–14 (after the first ship) | 15–30 of 100 | 18 |
| Bold | blobs showing red for 5+ rounds in a row after round 8 | ≥ 10 of 100 | 68 |
| Bold | top blob anger ÷ town average anger, round 10 | ≥ 2.0 | 2.7 |
| Bold | top blob anger, round 10 | ≥ 50% | 50.1% |
| Bold | town average anger at round 19 > at round 9 | true (grudge) | 38 > 28 |
| Bold | skeptics' average anger ÷ gullible blobs' average anger, round 10 | ≥ 2.0 | 2.5 |
| Honest | blobs showing red, any round | ≤ 5 of 100 | 1 |
| Any | every share in 0–100, mix adds up to 100 (±0.01), every round | always | yes |
| Bold | average `keen` of blobs with anger ≥ 40 minus town average, rounds 9–14 | ≥ 0.10 | −0.03, not met |

- The last row is not met because the angriest blobs are the skeptics, whom the hype interested least. Anger makes a blob talk more than it would calm, not more than the rest of the town.
- Red peaks at about 45 of 100 right at the first ship and fades to under 10 by round 14. Later ships peak at 60–80 for the two rounds until the next story.

## Claim scale

Each announcement has two numbers, set in content data (issue #13):

| Value | Meaning |
|---|---|
| 0–20 | Minor fix, routine update |
| 21–40 | Modest improvement |
| 41–60 | Solid new feature |
| 61–80 | Major feature, big promise |
| 81–100 | Revolutionary, "changes everything" |

- `claimed` is what the company says. `delivered` is what actually ships *(design)*.
- Content should offer each round at least one honest option (`claimed ≈ delivered`) and one bold option (`claimed − delivered ≥ 20`) *(design)*.
- Content should keep `delivered ≤ 85` *(design)*, so a perfect score is not reachable by one honest story.

## Shipping

Each story ships 8 rounds after it is announced: rounds 8, 18, 28, 38, 48 *(design)*. This gives 2 rounds of reaction before the next story.

```
for b in blobs:
    h, w = (b.heard, 1.0) if b.heard != none else (claimed, 0.5)
    gap  = delivered - h
    loss = 2.0 × ire(b) if gap < 0 else 1.0
    kept = 0.05 × delivered if claimed - delivered <= 15 else 0      // KeptPromise
    b.perception = clamp(b.perception + w × (0.13 × loss × gap + kept), 0, 100)
    b.heard, b.sources = delivered, {company}      // from now on the story is the product
    b.newsAt, b.spark  = now, ...                  // #novelty
empty the feed                                     // #scrolling
if claimed - delivered > 15: broken += 1
credibility = max(0.30, 0.80 ^ broken)
```

- Perception moves by the gap between what the blob **heard** and what shipped [29].
- 0.13 perception points per point of gap *(design)*. Range of one ship: −39 to +18 points before clamping. In bold runs the first broken promise costs the town about 11 points.
- Losses count 2× gains [31]. The factor 2.0 is *(design)*; [31] supports an asymmetry, not this exact value.
- Skeptics lose 1.5× as much and gullible blobs 0.6× (`ire`, [#constants](#constants)): skeptics hold the company to its word, gullible blobs make excuses for it *(design)*.
- Blobs who never heard the story see the product anyway, at half weight, judged against the company's own claim *(design)*.
- Keeping a promise earns a little trust by itself, more for a better product: 0.05 perception points per point of `delivered` *(design)*. That is 2.0–3.5 points a story with this game's content. A broken promise earns none.
- A ship does not move interest itself. It is news to talk about ([#novelty](#novelty)), and the talk does *(design)*.
- Once it ships, everyone talks about the real product, not the old claim *(design)*.
- A broken promise is `claimed − delivered > 15` *(design)*.
- Each broken promise multiplies `credibility` by 0.80, floor 0.30 [33], [34]. `credibility` scales **every** hearing in [#influence](#influence), so later claims land worse. It never recovers in a run [32].
- Range of `credibility`: 1.00 (no broken promises) to 0.33 (5 broken).

## Targets

How a run should look, and how it does. `go run ./cmd/simlab -targets -seeds 100` prints every line. One round is one day inside a story. "Talk" is conversations plus posts. Rounds are counted from 0 within a story's 10.

T1–T6a were measured for this project from Google Trends Canada, on 21 real product launches. Trends shows how much attention people pay, so it is compared with how much the town talks, not with the interest score. The rest are *(design)* or from the sections above.

| | What | Range | Honest | Bold |
|---|---|---|---|---|
| T1 | round when talk peaks | 0–2 | 0 | 0 |
| T2 | rounds for talk to halve after its peak | 2–4 | 3.7 | 3.8 |
| T3 | talk just before the ship, % of the peak | 12–40 | 27 | 26 |
| T4 | % of talk in rounds 0–4, leaving the ship out | 60–75 | 73 | 74 |
| T5 | ship peak ÷ announcement peak | 0.3–1.6 | 0.6 | 0.8 |
| T6a | talk just before the next story, % of the peak, worst story | ≤ 60 | 44 | 54 |
| T6a | talk in the busiest story over the first, % more | ≤ 25 | 12 | 21 |
| T7 | bold ÷ honest talk and interest, rounds 0–3 | > 1 | | 1.21 and 1.21 |
| T7 | the same, rounds 6–7 | 0.8–1.2 | | 1.17 and 1.19 |
| T8 | % of posts by the top 25 blobs | 75–97 | 94 | 90 |
| T8 | posts in a run by the median blob | 0–2 | 0 | 0 |
| T9 | readers of the median post, and of 1 in 20 (both strategies) | 2–4, 20–40 | 2, 22 | 2, 22 |
| T10 | conversations, % of talk | 70–90 | 89 | 90 |
| T10 | % of blobs that read a post in a story | 35–65 | 59 | 63 |
| T11 | mean change to the claim per retelling, points | ±2 | 1.5 | −1.2 |
| T12 | perception lost to the first broken promise | 5–15 | | 11.6 |
| T12 | half-life of one broken promise, rounds | 25–40 | | 29 |
| T13 | spread of final perception (standard deviation) | ≥ 10 | 12 | 15 |
| T14 | change in the listener when the teller is below 40 | < 0 | −1.9 | −0.8 |
| T14 | % of hearings that lower perception | 20–60 | 36 | 45 |
| T15 | % showing red: honest in any round, bold over rounds 9–14 | ≤ 5, 15–30 | 0 | 20 |
| T16 | final perception, honest minus bold | ≥ 10 | 32 | |
| X1 | % of conversations within 10 years of age | 40–60 | 52 | |
| X2 | % of conversations between housemates | 12–32 | 17 | |

- Measured on seeds 1–100, on which the constants were tuned, walking the harbour map (walking changes no score).
- T4 leaves the ship out by letting rounds 8–9 carry on fading at the rate of rounds 4–7.
- T2 and T3 describe talk in the town, not the novelty rule's own numbers: many blobs hear the story late, which stretches the curve.
- `TestRunsBehaveLikeTowns` guards the shape with wide margins on every `go test`.

### Design goals

These make a good game. No data sets them: nothing we found measures how high a company's interest or liking should be, only how attention rises and falls. All *(design)*.

| | What | Range | Measured |
|---|---|---|---|
| T6b | interest falls back within a story: extra interest left at its end, % of its peak, worst story | ≤ 85 | 83 honest, 80 bold |
| T6b | interest never saturates: highest town average | ≤ 75 | 51 honest, 60 bold |
| T6b | interest builds up: end of the last story minus end of the first | > 0 | 9 honest, 8 bold |
| G1 | honest play builds interest: end minus start | ≥ 10 | 23 |
| G2 | bold news gets more interest: bold minus honest, at the end and on average | ≥ 4 | 5.7 and 8.7 |
| G3 | honest play earns trust: final perception | 56–65 | 59 |
| G3 | under-promising earns no less: modest minus honest | ≥ 0 | 1.9 |
| G3 | hype costs trust: honest minus bold | ≥ 15 | 32 |
| G3 | mending your ways pays: bold once, or twice, then honest | between bold and honest | 54 and 49 |

## Sanity check

The Go engine, seeds 1–100, stub brain, walking the harbour map (walking changes no score). Town average perception / interest, mean over seeds:

| Strategy (all 5 stories) | Start | Round 1 | Round 8 | Round 10 | Round 50 |
|---|---|---|---|---|---|
| Honest: claims what it ships | 48 / 21 | 49 / 32 | 49 / 35 | 50 / 34 | 59 / 43 |
| Bold: the biggest claim on offer | 48 / 21 | 50 / 38 | 51 / 42 | 39 / 40 | 26 / 49 |
| Modest: the smallest claim on offer | 48 / 21 | 49 / 32 | 49 / 35 | 50 / 34 | 60 / 43 |
| Bold once, then honest | 48 / 21 | 50 / 38 | 51 / 42 | 39 / 40 | 54 / 43 |
| Bold twice, then honest | 48 / 21 | 50 / 38 | 51 / 42 | 39 / 40 | 49 / 43 |

- Rounds are counted from 1 here, so round 8 is the last before the first ship and round 10 the last before the second story.
- Bold gets more talk and interest in every story, then loses perception at each ship. Honest and modest win trust slowly and keep it.
- So the player trades one score for the other: hype ends a little higher on interest and far lower on perception.
- These are checks on the model, not predictions about a real company.

## Worked example

Round 3. Speaker Ada: adult of 40, average socialness and credulity, `charismatic`, perception 60, interest 40, calm, heard 90 from a bold story in round 1. Listener Bo: Square, `gullible`, perception 50, interest 20, same shape as Ada, heard 88 from 1 other blob in round 2. `credibility = 1.0`.

1. Ada's `keen = 0.35 + 0.50 × 0.40 + 0.20 × 10/50 = 0.59`. The news is 2 rounds old: `novelty = 0.08 + 0.92 × e^(−2/1.9) = 0.40`. `pActive = 0.237`. Roll 0.21, acts. `pPost = 0.28 × 0.20 = 0.056`. Roll 0.70, so she talks.
2. Drift: no credulity tag, so `c_told = 90 + 0.10 × 10 = 91`.
3. Tone: `opinion = 60 + 0.20 × 10 = 62`. `T = 62 + 0.50 × 1.0 × 0.60 × (95.5 − 62) = 72.05`.
4. `k = 1.5 (gullible) × 1.5 (charismatic) × 1.8 (Square, same shape) × 1.0 × 1.0 (repeat, 1 earlier source) × 1.0 = 4.05`. `alpha = min(0.50, 0.10 × 4.05) = 0.405`.
5. Bo's perception: `50 + 0.405 × 22.05 = 58.9`. Heard: `(88 × 1 + 91) / 2 = 89.5`.
6. Bo's interest: his news is 1 round old, `novelty = 0.62`, and `min(0.50, 5 × 0.405 × 0.62) = 0.50`. The claim sounds like `50 + 91/2 = 95.5`, so `20 + 0.50 × 75.5 = 57.75`.
7. Suppose the product ships next, with `delivered = 50`. Bo: `gap = 50 − 89.5 = −39.5`, loss `2.0 × 0.6 = 1.2`, perception `58.9 − 0.13 × 1.2 × 39.5 = 52.7`. His interest stays at 57.75 (before decay). No promise was kept, so nothing is added. From now on Bo talks about a product worth 50.
8. `90 − 50 = 40 > 15`: `broken = 1`, `credibility = 0.80` for the rest of the run.

Bo, who makes excuses, gives back 6 of the 9 points the hype won. A skeptic in his place would lose 15 and end up thinking less of the company than before. So would an average blob, who would lose 10.
