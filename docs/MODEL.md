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
| `heard` | float or none | 0–100 | none | none at each announcement and ship; then what shipped, for a blob that tries it |
| `sources` | set of speaker ids | 0–100 ids | empty | empty at each announcement and ship; then just the company, for a blob that tries it |
| `expected` | float or none | 0–100 | none | none at each announcement; `heard` at each ship, until the blob learns how the product turned out ([#shipping](#shipping)) |
| `newsAt`, `spark` | round, float | 0–49, 0–1 | | when its latest news came and how fresh it was ([#novelty](#novelty)) |
| `F` | emotion mix, 7 floats | each 0–100, adding up to 100 | calm 100 | never ([#emotions](#emotions)) |

- `heard` is the claim strength this blob currently believes, or after a ship how good it thinks the product is. None means it has not heard the current story.
- The company itself is source id `-1`.

Town-wide *(design)*:

| Field | Type | Range | Start |
|---|---|---|---|
| `broken` | int | 0–5 | 0 |
| `credibility` | float | 0.59–1.00 | 1.00 |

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
- Talk reads where blobs stand ([#partner-choice](#partner-choice)), but walking never reads talk, scores or the player's choices *(design)*.

## Movement

Between conversations the blobs walk the map on its walk graph, without ever bumping into each other. They mostly go between home and a couple of regular spots ([#habits](#habits)).

| Constant | Value | Meaning | Source |
|---|---|---|---|
| `TicksPerRound` | 10 | movement ticks per round; each tick a blob moves at most one edge or stays put | *(design)* |
| `WanderMinHops` | 3 | fewest hops to a new goal when wandering | *(design)* |
| `WanderMaxHops` | 20 | most hops to a new goal when wandering | *(design)* |
| `DwellMinTicks` | 2 | shortest stop on a wander ([#habits](#habits) has the longer stays) | *(design)* |
| `DwellMaxTicks` | 12 | longest stop on a wander (before any extra ticks, below) | *(design)* |
| `StuckTicks` | 10 | a walker that has not moved for this many ticks in a row picks a new goal (a rare backstop; see "Why step 4") | *(design)* |
| `MinSep` | 1.2 | closest two blobs ever get, standing or moving: 2 × the blob radius 0.6 | *(design)*, `nav.DefaultParams()` |

- The walk graph is the city's standing spots plus extra nodes on crosswalks and round corners ([engine/NAV_GRAPH.md](./engine/NAV_GRAPH.md)). An edge is at most 1.95 units long.
- Goals and spawn points are only nodes that `Graph.GoalOK` accepts: standing spots in the graph's 2-core that are not pocket corners or pinched spur mouths *(design)*. Other goals can wedge blobs for good ([engine/PIBT.md](./engine/PIBT.md#liveness-blobs-keep-reaching-their-goals)).

### Movement RNG

Movement draws from its own source, `NewMoveRNG(seed)` = PCG(seed, `0x6d6f7665`), the second word being `"move"` in ASCII *(design)*. It is the one exception to "all randomness comes from the run's one seeded RNG":

- Movement takes no draws from the social sim. Where blobs stand changes whom they talk to; picking a partner still takes one social draw.
- Movement depends on the seed only (the town it moves is drawn from the seed too), never on the player's choices. A run with fewer choices is still an exact prefix of the full run, paths included.

### Spawn

Before round 0, in this order *(design)*:

1. Habits: every home's place and every blob's regular spots ([#habits](#habits)).
2. Positions: in id order, each blob takes a free goal node within `PlaceHops` of home, uniform. If there is none it looks within twice that, and so on.
3. Tiebreaks: a random permutation of `0..n-1`, one value per blob, fixed for the run.
4. Each blob's spawn node is its goal, so on the first tick every blob arrives and stops for a wander's `DwellMinTicks..DwellMaxTicks`. Everyone has set off from home within about a round, staggered.

### Habits

People spend most of their time in a few places and keep going back to them. Blobs do the same *(design)*:

| Constant | Value | Meaning | Source |
|---|---|---|---|
| `PlaceHops` | 3 | a blob at a place stands within this many hops of it | *(design)* |
| `StayNeighbours` | 3 | a blob only settles on a goal node with at least this many neighbours (a *stay node*) | *(design)* |
| `StayMinTicks` | 20 | shortest stay at home or a regular spot | *(design)* |
| `StayMaxTicks` | 60 | longest stay at home or a regular spot | *(design)* |
| `HangoutCount` | 8 | most gathering spots on a map | *(design)* |
| `HangoutRoom` | 19 | stay nodes a gathering spot needs within `PlaceHops` | *(design)* |
| `NearHangouts` | 3 | a household's regular spot is one of this many nearest its home | *(design)* |
| `FollowAge` | 13 | under this age a blob stays with a parent | *(design)* |

| Next goal | Home | A regular spot | Wander |
|---|---|---|---|
| Recluse | 90% (`RecluseHomePct`) | 0% (`RecluseSpotPct`) | 10% |
| Other elder | 60% (`ElderHomePct`) | 35% (`ElderSpotPct`) | 5% |
| Everyone else | 40% (`HomePct`) | 45% (`SpotPct`) | 15% |

- **Neighbourhoods.** The map's goal nodes are split into as many equal patches as there are neighbourhoods, from the edges in: each patch is the free node furthest from the main gathering place and the free nodes nearest it, in hops. Patches depend on the map only.
- **Homes.** Each home is a stay node of its own, drawn uniformly from its neighbourhood's patch. It is not one of the houses the scene draws: most of those are on one-lane streets or off the walkable ground.
- **Gathering spots.** Stay nodes with room round them: the first in the main gathering place, then each time the one furthest from those picked, so long as it is more than `2 × PlaceHops` hops from all of them. They depend on the map only.
- **Regular spots.** A household shares one, drawn from the `NearHangouts` gathering spots nearest home. Each blob has a second, drawn from all of them. Going to a regular spot picks either, evenly.
- **Going home or to a regular spot** means a free stay node within `PlaceHops` of it, uniform. If there is none, the blob wanders instead.
- **Children** under `FollowAge` always go to a free goal node within `PlaceHops` of a parent's current goal, and stop there as on a wander. Siblings are dealt to their parents in turn.
- **Why stay nodes.** Most sidewalks are one lane wide, so a blob settled on one is pushed along by everyone who passes. Homes put at the drawn doors had blobs 6 or more hops from where they meant to be for 11% of their stay on the city, against under 1% on stay nodes.

### Each tick

Blobs update in id order *(design)*:

1. A dwelling blob counts down by 1, even if it was pushed off its node.
2. When its count reaches 0, it picks a new goal by its habits ([#habits](#habits)). To wander is to pick uniformly from the goal nodes `WanderMinHops..WanderMaxHops` hops from where it stands. Every other blob's goal is always left out. If none qualifies, it dwells 1 more tick and tries again.
3. A walking blob standing on its goal starts dwelling: for `StayMinTicks..StayMaxTicks` ticks at home or a regular spot, else `DwellMinTicks..DwellMaxTicks`, uniform. It dwells on that tick and the next ones, and picks a new goal on the tick its count reaches 0.
4. A walking blob that has not moved for `StuckTicks` ticks in a row picks a new goal the same way as in step 2, if one qualifies, and its `ticksSinceGoal` starts again from 0. If none qualifies, it keeps its goal.

Then every blob moves at once, in one PIBT planner step ([engine/PIBT.md](./engine/PIBT.md)):

- A dweller's goal is the node it is dwelling at, so it steps back if pushed off. Goals are therefore always distinct.
- Priority: `ticksSinceGoal × 2^16 + tiebreak` for walkers, `tiebreak` for dwellers. Higher plans first and wins. A walker gains priority every tick until it arrives, which is what keeps every blob reaching its goals.
- Guarantees each tick: no two blobs on one node, no two blobs swapping nodes, and no two blobs closer than `MinSep` at any moment of the tick.
- Why step 4: a walker that outranks a blob it can never push would wait behind it for ever, and so would everyone queued behind it. A new goal drops its priority to the bottom, so the blob in front can move off on its own *(design)*. On the city it is a rare backstop. The walk graph has no node where a blob stepping in from one side clashes with every way out (a *trap entry*, ruled out by `CheckGraph` rule 4; see [engine/PIBT.md](./engine/PIBT.md#liveness-blobs-keep-reaching-their-goals)). Over seeds 2001–2200 step 4 fired once in all on the city, 292 times on the town and never on the harbour, and every blob reached at least 4 goals in a 50-round run (mean 11.8–13.9). When blobs only wandered and trap entries were not yet ruled out, 72 city nodes had one and step 4 fired about 14 times per run; without it, 29 of 40 seeds had a blob reach fewer than 2 goals.

## Announcements

- 5 stories per run, at rounds 0, 10, 20, 30, 40 ([GAME LOOP.md](./GAME%20LOOP.md)).
- Each story has `claimed` (0–100) and `delivered` (0–100). See [#claim-scale](#claim-scale).
- On announce, every blob's `heard` and `sources` reset *(design)*. Old stories live on only in perception, interest and `credibility`.
- The company reaches directly: all 6 leaders, plus each other blob with probability 0.30 *(design)*. Leaders "share news from outlets" ([BLOBS.md](./BLOBS.md#special-traits)), [18]. Expect about 34 of 100 blobs.
- A direct hearing is `hear(b, c = claimed, T = 50 + claimed/2)` from the company. See [#influence](#influence).
- The log lists who the company reached (`moments[].reached`).
- Content lives in `internal/sim/content/announcements.json`, loaded by `content.LoadAnnouncements()`. Company: Outrage AI Company (fictional).
- The file has `"label": "SIMULATED"`. The UI must show this label wherever content appears.
- An option counts as honest when `|claimed − delivered| ≤ 5` *(design)*.

## Actions

A blob with `heard == none` cannot pass the story on, so it does not talk or post. It may still scroll social media *(design)*.
Otherwise, per round:

```
keen    = min(0.90, soc(b) + 0.42 * b.interest/100 + 0.20 * |b.perception - 50|/50 + 0.25 * b.F[anger]/100)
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

- Chance to share rises with interest, not perception [1], [2]. Weight 0.42 per 100 points of interest *(design)*.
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
| `ShipSpark` | 0.58 | how fresh a ship is, next to an announcement's 1 | *(design)*, tuned to [#targets](#targets) |

- A blob's latest news is when it first heard the story, or the first it knew of the product after the ship, by trying it or by word of mouth (`spark = ShipSpark`).
- First hearing a story has `spark = (1 + credibility) / 2`: a company that cries wolf gets less attention *(design)*, [33], [34].
- Newer news only counts if it is fresher than what the blob already has, so a ship never makes a blob that has just heard less likely to talk.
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
| `chatty` | 1.80 | *(design)*, [13], [14] |

- Posting is heavy-tailed: a few blobs write most posts and most blobs write none. In runs, the top 25 blobs write over 90% of posts.

| Constant | Value | Meaning | Source |
|---|---|---|---|
| `ScrollChance` | 0.01 | chance per round that a blob who did not act scrolls social media | *(design)*, [#scrolling](#scrolling) |

## Partner choice

A talking blob `a` picks one partner `b` from all blobs except itself and recluses, with weight *(design)*:

```
w(a, b) = home(a,b) × hood(a,b) × shape(a,b) × age(a,b) × near(a,b)
```

| Factor | Same | Different | Source |
|---|---|---|---|
| `home` (same home, incl. family) | 3.0 | 1.0 | *(design)*, [4] |
| `hood` (same neighbourhood) | 2.0 | 1.0 | *(design)*, [20] |
| `shape` (same shape) | 1.5 | 1.0 | *(design)*, [20] |
| `age` (within 10 years) | 3.0 | 1.0 | *(design)*, [50] |

- Range of `home × hood × shape × age`: 1.0–27.0.
- People mostly meet people near their own age [50]. With 3.0, about half of talks are between blobs within 10 years of each other.
- `near(a,b) = 2^(-h)`, where `h` is the hops between them on the walk graph, averaged over where the round's walk began and ended *(design)*. So a housemate (who is a neighbour too, 6× in all) counts as two to three hops nearer, and any other neighbour as one.
- Nobody is out of reach: a blob with no one close by still talks to whoever is nearest. The scene shows a pair too far apart to meet as a phone call.
- Most talks are with someone in sight: on seeds 8001–8024, 79–80% are within 8 units at the end of the round, against 9–11% for a blob picked at random. About 30% are with a housemate.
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
k     = cred(l) × pers(s) × trust(l, s) × repeat(l, s) × (0.5 for a post) × (credibility if s is the company)
alpha = min(0.50, 0.125 × k)
l.perception += alpha × (T - l.perception)
if l.expected != none: l learns how the product turned out, at weight min(1, k)      // #shipping
l.heard  = c                                   if l.heard == none
         = (l.heard × n + c) / (n + 1)         else, n = len(l.sources)
l.interest += min(0.50, InterestRate × 0.125 × k' × novelty(l)) × ((50 + c/2) - l.interest)
              where k' = k, × credibility if s is a blob
l.sources.add(s)
```

- Scores move a fraction toward a target, so they never overshoot 0 or 100 *(design)*.
- Interest moves toward how exciting the story sounds, `50 + c/2`: a bolder claim pulls it higher [25], and any news pulls it above 50 *(design)*.
- Interest moves faster than perception (`InterestRate` = 5.0), but only while the story is new to the listener ([#novelty](#novelty)). Hearing old news again stirs little *(design)*.
- Lost `credibility` dulls interest in everything about the company, whoever says it: after enough broken promises people stop getting excited [33], [34]. It dulls belief only in what the company itself says: a broken promise makes blobs doubt the company, not each other *(design)*.
- `alpha` range: 0 to 0.50. Typical (all average, trust 1): 0.125.
- Cap 0.50: no single hearing moves a blob more than halfway *(design)*.

Perception moves toward the tone `T`: what the teller thinks of the company, put more strongly than they think it.

```
T = clamp(p + ToneBend × (p − 50), 0, 100)        // p = s.perception
```

- `ToneBend` = 0.40: talking about something makes people put it more strongly *(design)*, [27].
- So gossip cuts both ways. A teller at 80 gives 92, at 50 gives 50 and at 20 gives 8. Someone who likes the company talks it up, and someone who dislikes it talks it down.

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

- A post counts half as much as hearing it from someone (`ChannelPostW` = 0.5) *(design)*.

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
c_told = clamp(s.heard + lean(s), 0, 100)
```

| Teller | `lean` (points per retelling) | Source |
|---|---|---|
| `gullible` | +17.0 | *(design)*, [10], [27] |
| none | 0 | *(design)* |
| `skeptic` | −17.0 | *(design)*, [10], [27] |

- Gullible blobs blow the story up and skeptics play it down by as much (`DriftLean`). The rest pass on what they heard.
- So on average a retelling barely changes the story. It is which people it passes through that decides whether it grows or shrinks, and by the ship different corners of the town expect quite different products.
- A claim near 100 has little room to grow, so drift mostly shrinks a bold story and makes its let-down a little softer. It is honest stories that drift turns into let-downs, for the blobs who heard a wild version ([#what-gossip-does](#what-gossip-does)).
- After a ship, what is retold is the product: the blobs that tried it start again from `delivered` ([#shipping](#shipping)), and how good it is drifts too.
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
- Each reader gets `hear(reader, c_told, T, k)` as from a post.
- Posts reach across shapes and neighbourhoods; in-person talk mostly does not [28].

## Scrolling

A blob who did not talk or post may still scroll social media *(design)*:

- Chance: `ScrollChance = 0.01` per round *(design)*. With posts' own readers, about 6 in 10 blobs read a post in each story. A recluse also scrolls whenever it would otherwise have talked.
- A scroller reads one post drawn uniformly from the feed, by a blob other than itself. It then gets `hear(reader, c_told, T, k)` as from a post, exactly as a post's readers do.
- Scrolling is how under-13s and recluses read: both may scroll. Scrolling is not posting.
- A blob that has heard nothing may still scroll, so social media can be its first contact with a story.
- The feed holds every post since the latest announcement or ship, oldest first. Old stories live on only in perception, interest and credibility ([#announcements](#announcements)), and once a product ships nobody reads the old hype.
- Drawn from the run's RNG with every other action, so the same seed and choices give the same scrolls.

## Decay

Every round, after all actions, each blob drifts back toward where it started:

```
interest   += 0.11 × (starting interest − interest)
perception += 0.034 × (starting perception − perception)
```

- Interest has a half-life of about 6 rounds without new hearings *(design)*. So it falls back part of the way in each story and the rest adds up over a run. Talk fades much faster, through [#novelty](#novelty).
- Perception comes back slowly: half-life about 20 rounds *(design)*. Over a run, one broken promise takes about 30 rounds to fade by half, because people keep talking the company down and its credibility stays lost ([#shipping](#shipping)). A debunked claim never fully wears off in a run [32].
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
| `FeelRate` | 0.70 | fraction | base blend rate of one hearing | *(design)* |
| `FeelCap` | 0.90 | fraction | most one hearing can move `F` | *(design)* |
| `ShipFeelRate` | 0.009 | per point | blend rate on learning how the product turned out | *(design)* |
| `ShipFeelCap` | 0.80 | fraction | most that can move `F` | *(design)* |
| `AngerHalfGap` | 20 | claim points | effective let-down at which a ship's feeling is half anger | *(design)* |
| `AngerActBoost` | 0.25 | probability at anger 100 | extra chance to act in a round | *(design)*, [39], [45] |
| `CalmRate` | 0.07 | per round | fade toward calm, every feeling but anger | *(design)*, [46] |
| `AngerCalmRate` | 0.06 | per round | fade toward calm, anger | *(design)*, [46] |

| Credulity tag | `ire(b)` | Source |
|---|---|---|
| `skeptic` | 2.0 | *(design)*, [43] |
| none | 1.0 | |
| `gullible` | 0.5 | *(design)* |

- `ire` is how hard a blob takes a let-down. Skeptics hold the company to what it said; gullible blobs make excuses for it *(design)*. Shape plays no part.
- `ire` scales anger, and how much perception a let-down costs ([#shipping](#shipping)). It never makes a blob believe more or less; that is `cred` ([#influence](#influence)).
- Expectation-disconfirmation drives dissatisfaction [29]; a sense of betrayal turns it into anger and a desire for revenge [43]. No source gives a per-trait multiplier, so 2.0 and 0.5 are *(design)*.

### What a hearing carries

Every hearing carries an emotion mix `M`, the same way it carries a claim and a tone *(design)*:

```
news(c)  = (1 − c/100) × honest + (c/100) × bold
honest   = trust 70, joy 30
bold     = surprise 50, joy 30, fear 20

company announcement:  M = news(claimed)
retelling by s:        M = s.F, with the calm part of it replaced by news(c_told)
post readers and scrollers get the poster's M as it was when posted
```

- Bold, novel claims stir surprise and fear; honest ones trust and joy. False news online inspires fear and surprise, true news trust and joy [25].
- A teller passes on what they feel. Whatever share of them is calm, the story speaks for itself *(design)*. A version that drift has blown up ([#drift](#drift)) is more startling.
- `M` adds up to 100 whenever `s.F` does.

### Spreading

```
arousal(M) = Σ w[e] × M[e] / 100
a          = min(FeelCap, FeelRate × k × arousal(M) × ire(l)^(M[anger]/100))        // k from #influence
a          = a × (1 − l.F[anger]/100)                   if M is less angry than l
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
- `ire(l)^(M[anger]/100)` makes skeptics catch angry retellings faster and gullible ones slower, in proportion to how angry the hearing is *(design)*. A hearing with no anger is unaffected. Range: 0.5 (gullible, pure rage) to 2.0 (skeptic, pure rage).
- The angrier a blob is, the less anything calmer gets through *(design)*. So the next exciting announcement does not cheer a furious town up at once; anger lasts [43], [46].
- Chatty and charismatic blobs spread anger further through rules that already exist: `pers(s)` sets how far each hearing moves, and `soc(b)` how often they act ([#actions](#actions)). No extra factor *(design)*.
- Typical `a` (average blobs, trust 1, a calm hearing): 0.70. Cap 0.90 *(design)*, high enough that anger still spreads faster than calm news.
- A blend never overshoots: nobody catches more of a feeling than the hearing carries. Rage spreads but never snowballs by itself *(design)*. An earlier draft weighted each emotion separately and rescaled; anger then grew without limit, and honest runs ended all red.
- Computed in the same `hear` as [#influence](#influence), with `repeat` taken before `s` joins `l.sources`.

### Shipping feelings

When a blob learns how the product turned out, by trying it (`w` = 1) or by word of mouth (`w` = min(1, `k`)), after its scores move ([#shipping](#shipping)). `got` is what it learned the product is worth, and `gap = got − expected`:

```
if gap >= −15:                                   // the promise was kept
    M    = joy 70, trust 30
    rate = w × min(ShipFeelCap, ShipFeelRate × got / LossWeight)
else:
    d    = −gap × ire(b)                         // effective let-down
    M    = anger 100 × d/(d + AngerHalfGap), sadness the rest
    rate = w × min(ShipFeelCap, ShipFeelRate × d)
b.F += rate × (M − b.F)
```

- A product that does what it said pleases people, more the better it is *(design)*. So honest play has a colour too.
- A let-down stirs feelings `LossWeight` (2.0) times as much as a kept promise of the same size: losses count 2× gains [31], in feelings as in perception ([#shipping](#shipping)). Until the second calibration pass ([#second-calibration-pass](#second-calibration-pass)) the two were weighed alike, and the joy of a kept promise outlasted the next announcement: honest towns showed more colour just after a story broke than at any other time.
- Small let-downs disappoint, big ones enrage *(design)*. For an average blob, gap −20 is 50% anger and −45 is 69%.
- Anger lands unevenly on purpose. Three things set it per blob: the version it heard (`expected`), its credulity (`ire`), and whether it learned how the product turned out at all. Real outrage sits in a minority, not the whole town [13], [41] *(design)*.
- Anger left over from the last ship is what makes anger build up. Betrayal by someone trusted produces lasting anger [43]; anger that gets an audience is expressed more next time [44].

Worked values, trying it, gap −50, prior mix calm 50 / surprise 50:

| Blob | `d` | Anger in `M` | `rate` | `F` after | Shows |
|---|---|---|---|---|---|
| `gullible` | 25 | 56% | 0.22 | calm 39, surprise 39, anger 12, sadness 10 | grey or orange |
| average | 50 | 71% | 0.45 | calm 28, surprise 28, anger 32, sadness 13 | red |
| `skeptic` | 100 | 83% | 0.80 | calm 10, surprise 10, anger 67, sadness 13 | red |

### Feelings change behaviour

In [#actions](#actions), `keen` has an anger term, `AngerActBoost × b.F[anger]/100`:

- Strong emotion makes people talk about it: most emotional episodes are shared with others [45]. High-arousal content, anger included, is shared more [39].
- 0.25 extra at anger 100, 0.125 at anger 50 *(design)*. The 0.90 cap still holds, and like all talk it fades as the news gets old ([#novelty](#novelty)).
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

- Other feelings fade with a half-life of about 9.5 rounds; anger with about 11 *(design)*. `CalmRate` was 0.08 (half-life 8) until the second calibration pass ([#second-calibration-pass](#second-calibration-pass)): a blob that heard an honest story once showed it for only about 2 rounds, so by the ship the town looked calm about a story it was still talking about (F5 in [#design-goals](#design-goals)).
- Emotions about events that matter, and that people keep going over, last longest [46]. [46] does not give anger its own rate, so 0.06 is *(design)*. Anger also outlives the rest because an angry blob shuts calmer news out ([#spreading](#spreading)) and its angry neighbours keep it going.
- The mix always adds up to 100, and with nothing new every feeling decays to calm.

### Never snowballs

- Every change to `F` is a blend toward a mix that adds up to 100, at a rate below 1. No share can pass 100 or go below 0.
- `keen` is capped at 0.90.
- Anger can rise only from a let-down or from hearing someone angry. With no new let-downs, anger in the town falls every round once the angry blobs' hearings run out, because each hearing blends toward the teller's own anger and the teller is fading.

### Check

Mean of seeds 1–10, stub brain, measured by `TestBrokenPromisesSpreadRage`, which fails if any but the last row stops holding:

| Strategy (all 5 stories) | Check | Target | Measured |
|---|---|---|---|
| Bold | blobs showing red, mean of rounds 9–14 (after the first ship) | 15–30 of 100 | 19 |
| Bold | blobs showing red for 5+ rounds in a row after round 8 | ≥ 10 of 100 | 38 |
| Bold | top blob anger ÷ town average anger, round 10 | ≥ 2.0 | 4.2 |
| Bold | top blob anger, round 10 | ≥ 50% | 55.6% |
| Bold | town average anger at round 19 > at round 9 | true (it builds up) | 22 > 17 |
| Bold | skeptics' average anger ÷ gullible blobs' average anger, round 10 | ≥ 2.0 | 2.5 |
| Honest | blobs showing red, any round | ≤ 5 of 100 | 4 |
| Any | every share in 0–100, mix adds up to 100 (±0.01), every round | always | yes |
| Bold | average `keen` of blobs with anger ≥ 40 minus town average, rounds 9–14 | ≥ 0.10 | 0.09, not met |

- The last row is not met because most of the angriest blobs are skeptics, whom the hype interested least. Anger makes a blob talk more than it would calm, and only a little more than the rest of the town.
- The other F4 and F5 rows in [#design-goals](#design-goals) set how red the town gets and for how long.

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
for b in blobs that have heard:
    b.expected = b.heard
    b.heard, b.sources = none, {}
    if rng() < b.interest/100:                     // it tries the product
        learn(b, delivered, 1)
        b.heard, b.sources = delivered, {company}
        b.newsAt, b.spark  = now, ShipSpark        // #novelty
empty the feed                                     // #scrolling
if claimed - delivered > 15: broken += 1
credibility = 0.90 ^ broken

learn(b, got, w):
    gap  = got - b.expected
    loss = 2.0 × ire(b) if gap < 0 else 1.0
    kept = 0.15 × got if gap >= -15 else 0         // KeptPromise
    b.perception = clamp(b.perception + w × (0.22 × loss × gap + kept), 0, 100)
    b.expected = none
```

- Only some blobs meet the product: those who had heard of it, and the more interested the likelier *(design)*. Everyone else learns how it turned out from whoever tells them first, and takes it as far as they believe the teller: `learn(l, c_told, min(1, k))`, inside the hearing ([#influence](#influence)). So word of mouth decides how a ship lands.
- A blob that heard the story but never hears how it turned out makes up its mind about nothing. One that never heard the story has nothing to be let down about; it can still hear about the product.
- Each blob judges a story once.
- Perception moves by the gap between what the blob **expected** and what it learned [29].
- 0.22 perception points per point of gap *(design)*.
- Losses count 2× gains [31]. The factor 2.0 is *(design)*; [31] supports an asymmetry, not this exact value.
- Skeptics lose 2.0× as much and gullible blobs 0.5× (`ire`, [#constants](#constants)): skeptics hold the company to its word, gullible blobs make excuses for it *(design)*.
- Keeping a promise earns trust by itself, more for a better product: 0.15 perception points per point *(design)*. The blob decides whether it was kept, from the version it heard.
- A ship does not move interest itself. It is news to talk about ([#novelty](#novelty)), and the talk does *(design)*.
- Once it ships, everyone talks about the real product, not the old claim *(design)*.
- A broken promise is `claimed − delivered > 15` *(design)*.
- Each broken promise multiplies `credibility` by 0.90 [33], [34]. Later claims are believed less, and stir less interest and less talk ([#influence](#influence), [#novelty](#novelty)). It never recovers in a run [32].
- Range of `credibility`: 1.00 (no broken promises) to 0.59 (5 broken).
- The log lists who tried it (`moments[].tried`).

## Targets

How a run should look, and how it does. `go run ./cmd/simlab -targets -seeds 100` prints every line. One round is one day inside a story. "Talk" is conversations plus posts. Rounds are counted from 0 within a story's 10.

T1–T6a were measured for this project from Google Trends Canada, on 21 real product launches. Trends shows how much attention people pay, so it is compared with how much the town talks, not with the interest score. The rest are *(design)* or from the sections above.

| | What | Range | Honest | Bold |
|---|---|---|---|---|
| T1 | round when talk peaks | 0–2 | 0 | 0 |
| T2 | rounds for talk to halve after its peak | 2–4 | 3.7 | 3.8 |
| T3 | talk just before the ship, % of the peak | 12–40 | 26 | 26 |
| T4 | % of talk in rounds 0–4, leaving the ship out | 60–75 | 73 | 73 |
| T5 | ship peak ÷ announcement peak | 0.3–1.6 | 0.5 | 0.7 |
| T6a | talk just before the next story, % of the peak, worst story | ≤ 60 | 48 | 59 |
| T6a | talk in the busiest story over the first, % more | ≤ 25 | 20 | 8 |
| T7 | bold ÷ honest talk and interest, rounds 0–3 | > 1 | | 1.03 and 1.11 |
| T7 | bold ÷ honest talk, rounds 6–7 | 0.8–1.2 | | 1.04 |
| T8 | % of posts by the top 25 blobs | 75–97 | 96 | 95 |
| T8 | posts in a run by the median blob | 0–2 | 0 | 0 |
| T9 | readers of the median post, and of 1 in 20 (both strategies) | 2–4, 20–40 | 2, 23 | 2, 23 |
| T10 | conversations, % of talk | 70–90 | 87 | 88 |
| T10 | % of blobs that read a post in a story | 35–65 | 59 | 58 |
| T11 | mean change to the claim per retelling, points | ±2 | 0.3 | −1.9 |
| T12 | perception lost to the first broken promise | 5–15 | | 9.8 |
| T12 | half-life of one broken promise, rounds | 25–40 | | 30 |
| T13 | spread of final perception (standard deviation) | ≥ 10 | 15 | 15 |
| T14 | change in the listener when the teller is below 40 | < 0 | −3.5 | −3.6 |
| T14 | % of hearings that lower perception | 20–60 | 42 | 59 |
| T15 | % showing red: honest in any round, bold over rounds 9–14 | ≤ 5, 15–30 | 1 | 17 |
| T15 | % showing calm just before the ship | 40–85 | 80 | 78 |
| T16 | final perception, honest minus bold | ≥ 10 | 30 | |
| X1 | % of conversations within 10 years of age | 40–60 | 48 | |
| X2 | % of conversations between housemates | 12–32 | 29 | |

- Measured on seeds 1–100, walking the city. The constants were tuned on these seeds, over about 250 settings, so every line passes here by construction and some only just. See [#held-out-seeds](#held-out-seeds) for seeds they were not tuned on, and [#second-calibration-pass](#second-calibration-pass) for how much each line moves between sets of seeds.
- `cmd/simlab` checks T7 as ≥ 1.02, a little stricter than the > 1 in the table.
- T4 leaves the ship out by letting rounds 8–9 carry on fading at the rate of rounds 4–7.
- T2 and T3 describe talk in the town, not the novelty rule's own numbers: many blobs hear the story late, which stretches the curve.
- `TestRunsBehaveLikeTowns` guards the shape with wide margins on every `go test`.

### Design goals

These make a good game. No data sets them: nothing we found measures how high a company's interest or liking should be, only how attention rises and falls. All *(design)*.

| | What | Range | Measured |
|---|---|---|---|
| T6b | interest falls back within a story: extra interest left at its end, % of its peak, worst story | ≤ 85 | 77 honest, 75 bold |
| T6b | interest never saturates: highest town average | ≤ 75 | 49 honest, 51 bold |
| T6b | interest builds up: end of the last story minus end of the first | > 0 | 7.9 honest, 0.5 bold |
| G1 | honest play builds interest: end minus start | ≥ 10 | 20 |
| G2 | bold news gets more interest: bold minus honest, over the first two stories and over the run | ≥ 2 | 6.8 and 3.9 |
| G2 | and the two end close: bold minus honest at the end | ±6 | −2.3 |
| G3 | honest play earns trust: final perception | 56–65 | 60 |
| G3 | under-promising earns no less: modest minus honest | ≥ 0 | 2.5 |
| G3 | hype costs trust: honest minus bold | ≥ 15 | 30 |
| G3 | mending your ways pays: bold once, or twice, then honest | between bold and honest | 56 and 50 |
| F1 | gossip matters: the most it changes final perception | ≥ 8 | 8.9 |
| F1 | people expect different things: spread (standard deviation) of what blobs heard, just before the ship | ≥ 8 | 11 honest, 8 bold |
| F2 | crying wolf gets old: the same bold claim five times, talk in the last story, % of the first | ≤ 100 | 98 |
| F3 | hype still has fans: blobs at 56 or more at the end | ≥ 5 | 5.3 bold |
| F4 | anger outlasts the next announcement: % of red blobs that stop showing red as it breaks, worst story | ≤ 35 | 32 bold |
| F4 | most % showing red: first ship, later ships | 20–45, ≤ 60 | 27, 37 bold |
| F5 | honest play has a colour: blobs not calm, story rounds 0–2 and round 7, worst story | 25–60, ≥ 15 | 34–56, 19 honest |

## Sanity check

The Go engine, seeds 1–100, stub brain, walking the city. Town average perception / interest, mean over seeds:

| Strategy (all 5 stories) | Start | Round 1 | Round 8 | Round 10 | Round 50 |
|---|---|---|---|---|---|
| Honest: claims what it ships | 48 / 21 | 49 / 32 | 49 / 32 | 50 / 32 | 60 / 40 |
| Bold: the biggest claim on offer | 48 / 21 | 50 / 38 | 50 / 38 | 40 / 37 | 31 / 38 |
| Modest: the smallest claim on offer | 48 / 21 | 49 / 32 | 49 / 32 | 50 / 32 | 62 / 40 |
| Bold once, then honest | 48 / 21 | 50 / 38 | 50 / 38 | 40 / 37 | 56 / 39 |
| Bold twice, then honest | 48 / 21 | 50 / 38 | 50 / 38 | 40 / 37 | 50 / 37 |

- Rounds are counted from 1 here, so round 8 is the last before the first ship and round 10 the last before the second story.
- Bold gets more talk and interest at first, and loses perception at each ship. Honest and modest win trust slowly and keep it.
- Hype wins interest early. By the end the town has stopped believing the company, its interest has come back to the level of the honest one, and its perception is far lower.
- These are checks on the model, not predictions about a real company.

### Held-out seeds

The constants were tuned on seeds 1–100, over about 250 settings. Seeds 7001–7100 were then run once, walking the city, and nothing was changed afterwards. Every line passes but two, both by a little:

- T11: a bold story shrinks by 2.07 points a retelling, against a limit of 2.
- F5: in the worst story, 13.6 honest blobs show a feeling just before the ship, against at least 15.

On seeds 1–100, walking the town or the harbour instead, the same F5 line misses (13.8 and 14.4), and so does T7: in a story's first four rounds bold gets just under 1.02 times the honest talk on the town and 1.00 times on the harbour, against at least 1.02. Bold still wins on interest there (1.11 and 1.10 times). Every other line passes on both maps.

A few lines sit near their limits on every set of seeds: T7, T11, T14 and F1b–F5. Expect them to flip either way when anything changes.

Drift shrinks bold stories. A bold claim sits near 100, so a gullible teller has little room to blow it up while a skeptic can cut it a lot. So, for now, drift makes hype look a little better than it should: without drift, bold would end near 25 instead of 31, and honest near 64 instead of 60 ([#what-gossip-does](#what-gossip-does)).

### Second calibration pass

The held-out run above used the constants before this pass. After it, the misses were measured on many more seeds before anything was changed: 13 blocks of 100 seeds (1–100, 1001–1100, …, 12001–12100) on each of the 3 maps, 39 blocks in all. Seeds from 13000 up were not run; they are kept for a final held-out check. The tuning set was the 3 maps × seeds 1–100, 7001–7100 and 9001–9100, and the other 30 blocks show whether a change holds up.

**Noise.** Each line is a mean over 100 seeds, so it moves from one block of seeds to the next. "SD" is that spread, the standard deviation between blocks of 100 seeds on one map, pooled over the 3 maps. It is the standard error of a line measured on 100 seeds. "Margin" is how far the mean over all 39 blocks sits inside the band, in SDs, on the worst map. Only lines that missed somewhere, or sit within 2.5 SD of an edge, are listed.

| Line | Band | SD | Before: mean, misses of 39 | After: mean, misses of 39 | Margin after | What it is |
|---|---|---|---|---|---|---|
| F5 honest, blobs not calm at story round 7, worst story | ≥ 15 | 0.7 | 14.7, 26 | 18.0, 0 | 4.2 | was a bias, fixed |
| F5 honest, most blobs not calm in story rounds 0–2 | ≤ 60 | 0.8 | 59.5, 8 | 56.0, 0 | 4.9 | was at the edge, fixed |
| T11 bold, mean change to the claim per retelling | −2 to 2 | 0.09 | −2.06, 27 | −2.06, 27 | −0.6 | bias, see below |
| T7 bold ÷ honest acts, rounds 0–3 | ≥ 1.02 | 0.014 | 1.030, 6 | 1.030, 7 | 0.7 | noise at the edge |
| F1b bold, spread of what blobs heard | ≥ 8 | 0.10 | 8.09, 6 | 8.08, 7 | 0.9 | noise at the edge, tied to T11 |
| F4 bold, red lost as the next story breaks | ≤ 35 | 1.8 | 33.7, 7 | 33.7, 9 | 0.8 | noise at the edge |
| T6a bold, talk before the next story, % of peak | ≤ 60 | 1.6 | 58.3, 5 | 58.3, 6 | 1.1 | noise at the edge |
| F3 bold, fans at the end | ≥ 5 | 0.27 | 5.34, 6 | 5.35, 4 | 1.3 | noise at the edge |
| T6b bold, interest builds up | > 0 | 0.28 | 0.40, 4 | 0.41, 3 | 1.4 | noise at the edge |
| T14 bold, % of hearings that lower perception | 20–60 | 0.47 | 59.3, 2 | 59.3, 2 | 1.6 | noise at the edge |
| F2, the same bold claim five times | ≤ 100 | 1.8 | 97.2, 0 | 97.3, 0 | 1.5 | passes |
| T15 bold, % red over rounds 9–14 | 15–30 | 0.7 | 16.7, 1 | 17.6, 0 | 3.8 | passes |
| T12, half-life of one broken promise | 25–40 | 2.7 | 31.6, 0 | 31.3, 1 | 2.2 | passes |

Seeds 1–100 on the city were a lucky block: every line passed there, and on each of the other 38 blocks at least one line missed.

**What changed, and why.** Only F5 was a bias that a reason could fix. Two changes, both to how feelings fade, none to any score:

| | Before | After | Why |
|---|---|---|---|
| A kept promise's feeling, `rate` in [#shipping-feelings](#shipping-feelings) | `ShipFeelRate × got` | `ShipFeelRate × got / LossWeight` | Losses count 2× gains [31]. Perception already weighs a let-down `LossWeight` times a gain ([#shipping](#shipping)); feelings did not. Weighed alike, the joy of a kept promise was still on most faces when the next story broke, which pushed F5's rounds 0–2 to its limit. Let-downs, and so anger, are unchanged. |
| `CalmRate` | 0.08 | 0.07 | Half-life about 8 → 9.5 rounds. A blob that heard an honest story once showed it for only about 2 rounds, because news of a middling claim splits into trust, joy and surprise and no one share beats calm for long ([#what-a-hearing-carries](#what-a-hearing-carries)). Feelings about an event that matters, and that people keep going over, last longer [46]. Anger keeps its own, slower rate. |

Neither change alone works. A slower fade alone pushes rounds 0–2 over 60 (64 at 0.07), and a weaker kept promise alone leaves round 7 under 15 (14.0). Together they put both F5 lines more than 4 SD inside their bands, on every map.

**Final grid.** Lines missed per block, before → after (`*` the tuning blocks):

| Map | 1* | 1001 | 2001 | 3001 | 4001 | 5001 | 6001 | 7001* | 8001 | 9001* | 10001 | 11001 | 12001 |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| city | 0 → 0 | 1 → 1 | 4 → 2 | 2 → 2 | 3 → 2 | 3 → 3 | 5 → 3 | 2 → 1 | 3 → 3 | 4 → 4 | 3 → 2 | 3 → 1 | 4 → 1 |
| town | 1 → 1 | 2 → 1 | 3 → 2 | 3 → 2 | 2 → 1 | 2 → 3 | 2 → 2 | 2 → 0 | 2 → 2 | 3 → 2 | 4 → 3 | 2 → 2 | 5 → 3 |
| harbour | 2 → 1 | 2 → 1 | 2 → 1 | 2 → 1 | 3 → 1 | 1 → 0 | 2 → 2 | 1 → 0 | 2 → 1 | 2 → 1 | 4 → 3 | 1 → 1 | 4 → 4 |

In all, 98 misses → 66 over the 39 blocks, and 17 → 10 on the tuning set. Every miss left is one of the lines in the noise table marked bias or noise at the edge. The headline end scores, all 39 blocks, perception / interest: honest 60 / 40, bold 30 / 38, modest 62 / 40, random 48 / 40, before and after. Bold still ends worst on perception, and honest ends above bold on every seed. The gossip and drift switches ([#what-gossip-does](#what-gossip-does)) give the same numbers as before, to within 0.1.

**What is left.**

- T11 (bold) is a bias, not noise. It misses on 27 blocks of 39, on every map, by about 0.06. A bold claim sits near 100, so before the ship a gullible teller adds only 8.6 on average, against a skeptic's 17 off. As many gullible blobs retell it as skeptics, and after the ship drift averages 0. This is the ceiling that [#drift](#drift) describes. `DriftLean` cannot fix it: one point less moves T11 2 SD the right way and F1b (bold) 4.4 SD the wrong way, and F1b is already at its edge for the same reason. Fixing it means changing the drift rule, the bold content, or T11's band for bold. That is for the owners to decide; nothing was changed here.
- The other bold lines (T7, T6a, T6b, F1b, F3, F4, T14) sit 0.7–1.6 SD inside their bands and miss on some blocks by chance. They pull against each other. A sweep of 16 constants, one at a time and in combinations of up to 3, found no setting that put all of them 1 SD inside their bands: each gain on one cost another. The best such settings would also have changed constants for no reason but the numbers, so none was taken.
- On new seeds, expect each of these lines to miss on about 1 block of 100 seeds in 4 (T7, F4, F1b) to 1 in 20 (T14), and T11 (bold) on most.

**Held-out check.** After commit 032a064, seeds 13001–13100 were run once on each map. Nothing was changed afterwards. Each map has 98 lines, and the misses were city 4, town 2 and harbour 4. The tuning blocks averaged 1.7 misses each, so this block is worse than average and close to 12001 (1, 3, 4). Every miss is a line the noise table puts at an edge:

| Line | city | town | harbour | Band |
|---|---|---|---|---|
| F5 honest, round 7 / rounds 0–2 | pass | pass | pass | ≥ 15 / ≤ 60 |
| T11 bold | −2.14 | pass | −2.11 | −2 to 2 |
| T6a bold | 60.5 | 60.2 | pass | ≤ 60 |
| F2, the same bold claim five times | 102.1 | 100.1 | 100.0 | ≤ 100 |
| T7 | 1.02 (at the edge) | pass | pass | ≥ 1.02 |
| F1b bold | pass | pass | 7.98 | ≥ 8 |
| F4 bold | pass | pass | 35.3 | ≤ 35 |

F2 never missed on the 39 tuning blocks, but here it misses on all three maps. That is one miss, not three: `NewTown` deals the town from the seed alone, so the three maps share the same blobs and differ only in where they walk. 102.1 is 2.6 SD above F2's mean. The F5 fix holds on new seeds. The rest behaves as the noise table predicts. To remove what is left, the model needs a rule change (T11) or wider bands, not other constants.

### What gossip does

The same runs with one part switched off (`MuteGossip` and a brain that never bends the story, in `cmd/simlab`):

| | Honest | Bold |
|---|---|---|
| Final perception | 60 | 31 |
| Final perception, if what blobs tell each other moved no perception | 56 | 39 |
| Final perception, if the story never drifted | 64 | 25 |
| Blobs let down by a ship (expecting over 15 more than it delivers), % | 10 | 81 |
| The same, if the story never drifted | 0 | 86 |

- Gossip punishes the company that lied and helps the one that did not: those who tried the product tell everyone else.
- Drift is what lets honest play disappoint anyone. A few blobs heard a version nobody promised, and blame the company for it.

## Worked example

Round 3. Speaker Ada: adult of 40, average socialness and credulity, `charismatic`, perception 60, interest 40, calm, heard 90 from a bold story in round 1. Listener Bo: Square, `gullible`, perception 50, interest 20, same shape as Ada, heard 88 from 1 other blob in round 2. `credibility = 1.0`.

1. Ada's `keen = 0.35 + 0.42 × 0.40 + 0.20 × 10/50 = 0.558`. The news is 2 rounds old: `novelty = 0.08 + 0.92 × e^(−2/1.9) = 0.4`. `pActive = 0.224`. Roll 0.21, acts. `pPost = 0.28 × 0.20 = 0.056`. Roll 0.70, so she talks.
2. Drift: no credulity tag, so `c_told = 90`.
3. Tone: `T = 60 + 0.40 × 10 = 64`.
4. `k = 1.5 (gullible) × 1.5 (charismatic) × 1.8 (Square, same shape) × 1.0 (repeat, 1 earlier source) = 4.05`. `alpha = min(0.50, 0.125 × 4.05) = 0.5`.
5. Bo's perception: `50 + 0.5 × 14 = 57`. Heard: `(88 × 1 + 90) / 2 = 89`.
6. Bo's interest: his news is 1 round old, `novelty = 0.62`, and `min(0.50, 5.0 × 0.506 × 0.62) = 0.50`. The claim sounds like `50 + 90/2 = 95`, so `20 + 0.50 × 75 = 57.5`.
7. Suppose the product ships next, with `delivered = 50`. Bo has a 58% chance to try it, and does. `gap = 50 − 89 = −39`, loss `2.0 × 0.5 = 1`, perception `57 − 0.22 × 1 × 39 = 48.4`. No promise was kept, so nothing is added. `90 − 50 = 40 > 15`: `broken = 1`, `credibility = 0.90` for the rest of the run.
8. Cy, a `skeptic` at perception 50 who expected 90, did not try it. Bo tells him. Bo blows things up, so Cy hears the product is worth `50 + 17.0 = 67`, from someone he half believes: `k = 0.6`. Bo's tone moves Cy to `50 + 0.075 × (47.8 − 50) = 49.8`. Then `gap = 67 − 90 = −23`, and Cy loses `0.6 × 0.22 × 2.0 × 2.0 × 23 = 12.1`: he ends at 37.7.

Bo, who makes excuses, ends up 1.6 points below where he started. Cy never touched the product and ends up 12.3 below: word of mouth did that.
