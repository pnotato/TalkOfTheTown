import { BLOB_GEOMETRY, type Shape } from "./blobGeometry.ts";
import type { Mood } from "./blobMood.ts";
import type { Pose } from "./blobMotion.ts";
import { blobScale } from "./blobSize.ts";

// The start screen's little play: six blobs in a row pass one rumour left to right, and it gets
// worse with every retelling. Pure data and maths: who says what, how everyone takes it, and where
// they stand. GossipStage.tsx performs it.

/** line: spread across the whole width. huddle: a tight group. */
export type GossipLayout = "line" | "huddle";

export type CastMember = {
  shape: Shape;
  age: number;
  /** How it feels before the rumour reaches it, and how it feels once it has. */
  rest: Mood;
  mood: Mood;
  /** What its body does as it hears the rumour, and as it passes it on. */
  hears: Pose;
  tells: Pose;
  /** Its own version of the rumour. */
  line: string;
};

/** Left to right. TalkBot is the fictional company's chat assistant. */
export const CAST: readonly CastMember[] = [
  {
    shape: "circle",
    age: 34,
    rest: "smile",
    mood: "smile",
    hears: "idle",
    tells: "lean",
    line: "TalkBot drafts short emails.",
  },
  {
    shape: "star",
    age: 9,
    rest: "smile",
    mood: "o",
    hears: "bounce",
    tells: "bounce",
    line: "TalkBot answers all your emails!",
  },
  {
    shape: "tear",
    age: 41,
    rest: "sleepy",
    mood: "frown",
    hears: "recoil",
    tells: "lean",
    line: "TalkBot READS all your emails?",
  },
  {
    shape: "capsule",
    age: 27,
    rest: "flat",
    mood: "worried",
    hears: "tremble",
    tells: "tremble",
    line: "TalkBot emailed my boss?!",
  },
  {
    shape: "square",
    age: 72,
    rest: "sleepy", // dozing until the rumour wakes it
    mood: "angry",
    hears: "recoil",
    tells: "shake",
    line: "TalkBot IS my boss now.",
  },
  {
    shape: "triangle",
    age: 38,
    rest: "smile",
    mood: "angry",
    hears: "shake",
    tells: "phone",
    line: "#TalkBotIsBoss",
  },
];

/** One blob's part in a beat. `yaw` is which way it faces: 0 is the viewer, + is its neighbour on the right. */
export type Part = {
  mood: Mood;
  pose: Pose;
  yaw: number;
  talking: boolean;
  /** Speaking or being spoken to, so it ignores the pointer. */
  engaged: boolean;
  /** How far it has shuffled to its right, in world units. */
  step: number;
  /** Jumps with surprise this many seconds into the beat; null: it doesn't. */
  jump: number | null;
};

export type GossipBeat = {
  seconds: number;
  /** Whose line is in the bubble; null while nobody's is. */
  speaker: number | null;
  /** One per cast member, in CAST order. */
  parts: Part[];
};

// How far two blobs turn to talk: enough to read as face to face, with both faces still in view.
const TALK_YAW = 0.8;
const GLANCE_YAW = 0.5;
// A teller shuffles up to its listener, who backs off when the line lands.
const STEP = 0.14;

// A telling is two beats under one bubble: long enough to read the line, then it lands.
const TELL_SECONDS = 0.8;
const LAND_SECONDS = 1.3;

/** The cast members on stage when there is only room for `count` of them, ends always included. */
export function castOf(count: number): number[] {
  return Array.from({ length: count }, (_, i) => Math.round((i * (CAST.length - 1)) / (count - 1)));
}

const everyone = (part: (member: CastMember, i: number) => Partial<Part>): Part[] =>
  CAST.map((member, i) => ({
    mood: member.rest,
    pose: "idle",
    yaw: 0,
    talking: false,
    engaged: false,
    step: 0,
    jump: null,
    ...part(member, i),
  }));

/**
 * One loop of the rumour, as told by the cast members `on` stage: each tells the next, the last one
 * posts it, the whole row is up in arms, and then it blows over.
 */
export function gossipBeats(on: readonly number[]): GossipBeat[] {
  const last = on[on.length - 1];
  const beats: GossipBeat[] = [{ seconds: 1.2, speaker: null, parts: everyone(() => ({})) }];

  for (let turn = 0; turn < on.length - 1; turn++) {
    const [speaker, listener] = [on[turn], on[turn + 1]];
    const telling = (landed: boolean) =>
      everyone(({ rest, mood, hears, tells }, i) => {
        if (i === speaker) {
          return {
            mood,
            pose: tells,
            yaw: TALK_YAW,
            talking: true,
            engaged: true,
            step: STEP,
          };
        }
        if (i === listener) {
          return {
            mood: landed ? mood : rest,
            pose: landed ? hears : "idle",
            yaw: -TALK_YAW,
            engaged: true,
            step: landed ? STEP / 2 : 0,
            jump: landed ? 0 : null,
          };
        }
        // Those who know exchange looks, with one neighbour and then the other.
        if (i < speaker) return { mood, yaw: (i + turn) % 2 ? GLANCE_YAW : -GLANCE_YAW };
        return {};
      });
    beats.push(
      { seconds: TELL_SECONDS, speaker, parts: telling(false) },
      { seconds: LAND_SECONDS, speaker, parts: telling(true) },
    );
  }

  beats.push(
    {
      seconds: 2.4,
      speaker: last,
      parts: everyone(({ mood, tells }, i) =>
        i === last ? { mood, pose: tells, engaged: true } : { mood, yaw: GLANCE_YAW },
      ),
    },
    {
      seconds: 2.4,
      speaker: null,
      // The post goes back down the row like a wave.
      parts: everyone((_, i) => ({
        mood: "angry",
        pose: "shake",
        talking: true,
        engaged: true,
        jump: 0.08 * (CAST.length - 1 - i),
      })),
    },
    { seconds: 1.2, speaker: null, parts: everyone(() => ({ mood: "frown", pose: "slump" })) },
    { seconds: 0.8, speaker: null, parts: everyone(() => ({})) },
  );
  return beats;
}

/** The beat held still for reduced motion: the rumour has just turned ugly, and every mood shows. */
export function stillBeat(beats: readonly GossipBeat[]): number {
  return beats.findLastIndex((b) => b.speaker !== null && CAST[b.speaker].mood === "worried");
}

/** How wide each cast member stands, in world units. */
export const CAST_WIDTH: readonly number[] = CAST.map(
  ({ shape, age }) => 2 * BLOB_GEOMETRY[shape].boundingBox!.max.x * blobScale(age)[0],
);

// World units the view shows top to bottom: the tallest blob and a speech bubble over its head.
const VIEW_HEIGHT = 1.76;
// Below this many CSS pixels each, a line shows fewer blobs rather than smaller ones.
const MIN_BLOB_PX = 165;
const MIN_GAP = 0.24;

// A huddle's spots: still left to right in CAST order, so the rumour still runs left to right, and
// overlapping as far as they can without one hiding another's face.
const HUDDLE: readonly Spot[] = [
  [-1.78, -0.1],
  [-1.3, 0.5],
  [-0.64, -0.4],
  [0.22, 0.35],
  [0.96, -0.35],
  [1.62, 0.15],
];
const HUDDLE_WIDTH = 4.7;

/** Across the stage (0 is its middle) and towards the viewer, in world units. */
export type Spot = readonly [x: number, z: number];

/** A blob's shadow is this much wider than the blob. */
export const SHADOW_SPREAD = 1.2;

export type Staging = {
  /** The cast members on stage, left to right. */
  on: number[];
  /** Where each cast member stands; the ones not on stage wait in the wings. */
  spots: readonly Spot[];
  /** World units the view must show from top to bottom. */
  viewHeight: number;
  /** How much of a part's yaw to turn: in a huddle, a full turn would hide a face behind a neighbour. */
  turn: number;
  /** How far the nearest shadow comes towards the viewer: the ground the view has to show. */
  front: number;
};

const frontOf = (spots: readonly Spot[]) =>
  Math.max(...spots.map(([, z], i) => z + (CAST_WIDTH[i] * SHADOW_SPREAD) / 2));

/** Where everyone stands on a canvas of the given size in CSS pixels. */
export function staging(layout: GossipLayout, width: number, height: number): Staging {
  const aspect = width / height;
  if (layout === "huddle") {
    return {
      on: castOf(CAST.length),
      spots: HUDDLE,
      viewHeight: Math.max(VIEW_HEIGHT, HUDDLE_WIDTH / aspect),
      turn: 0.45,
      front: frontOf(HUDDLE),
    };
  }

  const count = Math.min(Math.max(Math.floor(width / MIN_BLOB_PX), 3), CAST.length);
  const on = castOf(count);
  const bodies = on.reduce((sum, i) => sum + CAST_WIDTH[i], 0);
  const viewHeight = Math.max(VIEW_HEIGHT, (bodies + count * MIN_GAP) / aspect);
  const viewWidth = viewHeight * aspect;
  // Equal gaps between bodies of unequal widths, and half a gap at each end.
  const gap = (viewWidth - bodies) / count;
  const wing = viewWidth / 2 + 1;
  const spots = CAST.map((_, i): Spot => [i < CAST.length / 2 ? -wing : wing, 0]);
  let x = -viewWidth / 2;
  for (const i of on) {
    spots[i] = [x + (gap + CAST_WIDTH[i]) / 2, 0];
    x += gap + CAST_WIDTH[i];
  }
  return { on, spots, viewHeight, turn: 1, front: frontOf(spots) };
}
