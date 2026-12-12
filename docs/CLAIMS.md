# Claims

Every claim the company can make in a run, and the real-world AI story each one mirrors.

The company (Outrage AI Company) and its assistant (Wick) are fictional. Each headline is
written to echo the *kind* of claim real AI companies have made. It doesn't quote any of them,
and no real company is named in the game. The source of truth is
`internal/sim/content/announcements.json`. Keep this file in step with it.

## How to read this

- **Claimed** is how much the headline promises and **Delivered** is how good the shipped
  feature is, on the 0–100 scale in [MODEL.md](MODEL.md#claim-scale). The town judges the
  feature against what it *heard*, so a gap of +20 or more is a broken promise.
- **Tone** is the last part of the option id. The setup screen's tones pick from these:
  *Honest* takes the option with the smallest gap, *Hyped* the boldest, and *Upbeat* the one
  in between.

| Tone   | Gap (claimed − delivered) | Pattern in the real world                                                |
| ------ | ------------------------- | ------------------------------------------------------------------------ |
| modest | negative                  | Undersells: says less than the feature does                              |
| honest | 0                         | Says what ships, with its limits (the "can make mistakes" disclaimer)    |
| upbeat | +10 to +15                | Vague marketing: true-ish, leaves out the limits                         |
| bold   | +30 to +45                | The hype that backfired: "never wrong", "beats doctors", "no humans"     |

A run has 5 announcements, one every 10 rounds. With 3 or 4 options each, there are
3 × 3 × 3 × 4 × 3 = **324** possible runs.

## Round 0 · `m0-assistant`: a chat assistant

The feature: a chat assistant for everyday questions. **Delivered 40.**

| Option      | Claimed | Headline                                                       | Mirrors                                                                                                                                                                                                                                                                                                       |
| ----------- | ------- | -------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `m0-honest` | 40      | Outrage AI Company launches Wick, a chat assistant in beta     | The "can make mistakes, check important info" line that ChatGPT, Claude and Gemini all show under the chat box. Launching as a beta or "research preview" (ChatGPT, Nov 2022).                                                                                                                               |
| `m0-upbeat` | 55      | Meet Wick: answers you can count on                            | Customer-service bots presented as reliable. **Moffatt v. Air Canada** (BC Civil Resolution Tribunal, Feb 2024): the airline's chatbot invented a bereavement-fare refund policy, and the airline was held responsible for what its bot said.                                                                 |
| `m0-bold`   | 85      | Wick knows everything and never gets it wrong                  | **Google Bard's launch demo** (Feb 2023) wrongly said the James Webb telescope took the first picture of a planet outside our solar system, and Alphabet lost about US$100B in market value that day. Also, the run of "AGI/superintelligence is almost here" claims from AI company leaders.                  |

## Round 10 · `m1-health`: symptom notes

The feature: turns a patient's notes into a summary for their doctor. Not a diagnosis.
**Delivered 45.**

| Option      | Claimed | Headline                                          | Mirrors                                                                                                                                                                                                                                                                                                                                       |
| ----------- | ------- | ------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `m1-modest` | 30      | Wick can now help you write down symptoms         | Patient-side note and visit-prep tools that pitch themselves as a notepad.                                                                                                                                                                                                                                                                    |
| `m1-honest` | 45      | Wick Health Notes: get ready for your appointment | AI medical scribes and note summarisers (e.g. Nuance DAX, Abridge, and the AI scribe pilots run by Canadian provinces), sold as documentation help with a clinician in the loop. They are among the AI health tools that are widely used.                                                                                                         |
| `m1-bold`   | 90      | Wick Health beats doctors on the medical exam     | **Babylon Health** (June 2018) said its AI scored 81% on MRCGP-style questions against a 72% human average. The Royal College of GPs called the comparison "dubious", and Babylon went bankrupt in 2023. Also **IBM Watson for Oncology**: STAT News (2018) reported internal documents citing "unsafe and incorrect" treatment advice, and IBM sold Watson Health in 2022. |

## Round 20 · `m2-school`: a homework helper

The feature: explains maths step by step for grades 5–9. **Delivered 50.**

| Option      | Claimed | Headline                                        | Mirrors                                                                                                                                                                                                                                                                                                                         |
| ----------- | ------- | ----------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `m2-honest` | 50      | Wick explains maths homework step by step       | AI tutors that admit they slip on arithmetic. Khan Academy calls Khanmigo "imperfect" and "still evolving", and added a separate checker for its calculations.                                                                                                                                                                  |
| `m2-upbeat` | 65      | Wick Tutor: a personal tutor for every student  | Sal Khan's 2023 pitch of GPT-4 as a personal tutor for every student. The Wall Street Journal (Feb 2024) then reported that Khanmigo struggled with basic computation.                                                                                                                                                           |
| `m2-bold`   | 95      | Wick guarantees A grades. Teachers are obsolete | **LAUSD's "Ed" chatbot** (2024): a big-ticket AI student assistant built by the startup AllHere. Within months AllHere furloughed its staff and the chatbot was shelved, and the founder was later charged with fraud. Also the recurring "AI will replace teachers" headlines.                                               |

## Round 30 · `m3-privacy`: on-device chats

The feature: short chats stay on the phone, and bigger tasks still use the company's servers.
**Delivered 60.**

| Option      | Claimed | Headline                                              | Mirrors                                                                                                                                                                                                                                                                                                                     |
| ----------- | ------- | ----------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `m3-modest` | 45      | New option keeps some Wick chats on your phone        | Small on-device models such as Gemini Nano on Pixel phones (Dec 2023), introduced for a few specific tasks.                                                                                                                                                                                                                 |
| `m3-honest` | 60      | Wick Local: everyday chats stay on your device        | Apple Intelligence (2024): it says what runs on the device and what goes to its "Private Cloud Compute" servers, and published how those servers work for outside researchers to check.                                                                                                                                      |
| `m3-upbeat` | 75      | Wick is now private by design                         | Vague "your data is yours" lines. **Zoom** (Aug 2023) faced a backlash when its terms appeared to allow training AI on customer content, and rewrote them.                                                                                                                                                                    |
| `m3-bold`   | 95      | Wick remembers everything, and nobody can ever see it | **Microsoft Recall** (May 2024): a feature that screenshots everything you do. Researchers found it stored the data in an unencrypted database, and Microsoft delayed it and made it opt-in. Also **Amazon Alexa**: the FTC's 2023 settlement (US$25M) over keeping children's voice recordings. |

## Round 40 · `m4-agent`: booking and forms

The feature: fills in simple booking forms and asks the user to confirm before sending.
**Delivered 70.**

| Option      | Claimed | Headline                                 | Mirrors                                                                                                                                                                                                                                                                                                                                                                                                              |
| ----------- | ------- | ---------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `m4-honest` | 70      | Wick can now book appointments for you   | Browser agents that pause for confirmation before a purchase or a send (e.g. OpenAI's Operator, Jan 2025).                                                                                                                                                                                                                                                                                                           |
| `m4-upbeat` | 80      | Wick does your errands while you relax   | **Google Duplex** (2018) booked restaurants by phone. In 2019 Google told the New York Times that about 25% of Duplex calls started with a human, and about 15% of the rest needed a person to step in.                                                                                                                                                                                                         |
| `m4-bold`   | 100     | Wick's action model runs your whole life | **Rabbit R1** (2024) and its "Large Action Model", and the **Humane AI Pin** (2024; discontinued in 2025). Both were sold as AI that acts for you, and reviewers found they barely did. "No humans involved" echoes **Builder.ai** (insolvent in 2025, reported to lean heavily on human engineers) and the reports that Amazon's **Just Walk Out** relied on remote human reviewers. |

## What held up and what didn't

The pattern the game teaches, drawn from the cases above:

- **What held up:** narrow tools with their limits stated. Assistants with a "can make
  mistakes" disclaimer, AI scribes with a clinician signing off, on-device features that say
  what leaves the phone, agents that ask before they act.
- **What backfired:** claims of no mistakes, better-than-professionals results from the
  company's own tests, total privacy, and full autonomy. Each was tested in public, and the
  gap between the claim and the product became the story.

## Sources

- Google Duplex: [Engadget, May 2019](https://engadget.com/2019/05/22/google-duplex-is-made-of-people), [Android Police](https://www.androidpolice.com/2019/05/23/25-percent-of-google-duplex-calls-are-actually-conducted-by-humans/) (both report the New York Times' findings)
- Babylon Health: [CNBC, June 2018](https://www.cnbc.com/2018/06/28/babylon-claims-its-ai-can-diagnose-patients-better-than-doctors.html), [MobiHealthNews](https://www.mobihealthnews.com/news/uk-practitioner-organization-twitter-influencers-dispute-babylon-healths-strong-performance)
- Khanmigo: [EdWeek, Sept 2024](https://www.edweek.org/teaching-learning/ai-gets-math-wrong-sometimes-how-teachers-deal-with-its-shortcomings/2024/09), [Khan Academy blog](https://blog.khanacademy.org/khanmigo-math-computation-and-tutoring-updates/)
- Not yet linked (widely reported, worth adding a primary source for): Moffatt v. Air Canada
  (2024 BCCRT 149), Bard's JWST demo, STAT News on Watson for Oncology, LAUSD/AllHere, Zoom's
  terms of service, Microsoft Recall, the FTC's Alexa settlement, Rabbit R1, Humane AI Pin,
  Builder.ai, and Amazon Just Walk Out.
