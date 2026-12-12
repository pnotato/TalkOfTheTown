---
created: 2026-12-11T20:42
updated: 2026-12-11T21:10
---
# Talk of the Town

![Talk of the Town title screen](docs/screenshots/readme-hero.png)

Talk of the Town is an agent-based simulation of how hype and misinformation spread. You run communications for Outrage AI Company, a fictional tech company, and every few rounds you announce a new feature. A town of 100 blobs hears about it, chats about it in person, posts about it online, and slowly bends the story as it moves from one blob to the next.

AI hype is everywhere right now, and a claim can travel across social media far faster than anyone can check it. The game lets you feel that. A bold headline gets the town talking right away, but when the shipped feature falls short of what people heard, trust drops and stays down. An honest headline is slower to catch on but holds up. There is no winning or losing. The goal is to finish with both perception and interest high.

## Gameplay

A run lasts 50 rounds. Every 10 rounds you pick how loud the next announcement is, and the town reacts.

| Tone | What it does |
| --- | --- |
| Honest | Says what actually ships. Slow, but it lasts. |
| Upbeat | A little shine, leaves out the limits. |
| Hyped | Huge interest, until the product ships and doesn't match. |

Each round, some blobs talk one on one, some post to social media, some scroll the feed, and the rest do nothing. Every blob keeps two scores (**perception** of the company and **interest** in it) plus a mood that sets its colour and face.

**Personalities.** Most blobs have two traits.

| Trait | Low | High |
| --- | --- | --- |
| Credulity | `skeptic` | `gullible` |
| Socialness | `quiet` | `chatty` |
| Persuasiveness | `unconvincing` | `charismatic` |
| Special | `recluse` stays home and only uses social media | `leader` is the voice of their shape |

**Shapes** stand in for culture and decide who a blob trusts most.

| Shape | Trusts most |
| --- | --- |
| Square | Other squares |
| Circle | Everyone equally |
| Triangle | Blobs their own age |
| Star | Their shape's leader |
| Tear | Neighbours |
| Capsule | Family |

**How the story spreads**

- Gullible blobs blow the story up when they retell it, skeptics play it down.
- Hearing a claim from several people makes it stick harder than hearing it twice from one.
- Surprising and alarming versions spread further. Anger spreads fastest of all.
- When a feature ships, each blob compares it to what it *heard*, not what was announced.
- Broken promises add up. Each one makes the next announcement land worse.

The population is built to be somewhat representative of a Canadian population in 2026. Ages roughly follow Statistics Canada estimates (about 20% children, 60% adults, 20% elders), starting opinions follow a Canadian poll on AI, and the rules for trust, sharing and emotion each come from published research. Read more about each statistic in [docs/BLOBS.md](docs/BLOBS.md) and [docs/MODEL.md](docs/MODEL.md). Claims are based off of real AI Hype, read more in [docs/CLAIMS.md](docs/CLAIMS.md).

## Screenshots

| | |
| --- | --- |
| ![Setup screen](docs/screenshots/readme-setup.png) | ![The harbour map](docs/screenshots/readme-harbour.png) |
| Pick a tone and a map | The harbour, mid-rumour |
| ![The town square](docs/screenshots/readme-town.png) | ![Blob inspector](docs/screenshots/readme-inspector.png) |
| Moods spreading through the town | What one blob heard and thinks |

![Analytics](docs/screenshots/readme-analytics.png)

## Tech stack

- **Go** runs the simulation. It is deterministic and uses only the standard library.
- **React + TypeScript** with **Three.js** (React Three Fiber) replays the run in 3D.
- **Claude Haiku 5.5** (optional) writes what each blob says and thinks. Without it the game uses prewritten lines and costs nothing. The scores never depend on the model.

## AI usage

AI was used heavily to build the UI and partially to build the blob interactions. Research was done by a human with AI assistance.

Made for IAT 111: Artificial Intelligence Today and Tomorrow: Systems, Applications and Ethical Challenges.
