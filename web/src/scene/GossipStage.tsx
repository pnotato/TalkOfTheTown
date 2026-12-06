import { Canvas, type RootState, useFrame, useThree } from "@react-three/fiber";
import {
  type RefObject,
  useCallback,
  useEffect,
  useLayoutEffect,
  useMemo,
  useRef,
  useState,
  useSyncExternalStore,
} from "react";
import {
  CanvasTexture,
  type Group,
  MathUtils,
  type Mesh,
  MeshBasicMaterial,
  PerspectiveCamera,
  PlaneGeometry,
  Vector3,
} from "three";
import Blob, { type BlobDrive } from "./Blob.tsx";
import { ADULT_HEIGHT } from "./blobGeometry.ts";
import { useReducedMotion } from "./blobMedia.ts";
import type { Mood } from "./blobMood.ts";
import { ease, type Pose } from "./blobMotion.ts";
import { blobScale } from "./blobSize.ts";
import {
  CAST,
  CAST_WIDTH,
  castOf,
  type GossipBeat,
  gossipBeats,
  type GossipLayout,
  SHADOW_SPREAD,
  staging,
  stillBeat,
} from "./gossip.ts";
import { RenderResolution } from "./RenderResolution.tsx";

export type { GossipLayout } from "./gossip.ts";

// A long lens, so a row four times as wide as it is tall isn't stretched at its ends.
const FOV = 4;
// Looking a little down, so the shadows show and the blobs stand on the page.
const PITCH = MathUtils.degToRad(9);
// World units between the front of the shadows and the bottom edge.
const FOOT_ROOM = 0.02;

const WALK_RATE = 3;
const VIEW_RATE = 4;

// The pointer: how far a blob turns to it at most, and how long it stays interesting.
const LOOK_YAW = 0.7;
const LOOK_SECONDS = 2.5;

// A jump of surprise, then a squash on landing.
const JUMP_SECONDS = 0.45;
const LAND_SECONDS = 0.22;
const POP_FACE_MS = 1400;
// How far apart neighbours jump when the whole row reacts.
const WAVE_SECONDS = 0.06;

// How far the bubble keeps from the canvas's edges and the speaker's head, in CSS pixels.
const BUBBLE_MARGIN = 8;
const BUBBLE_GAP = 24;

const HEAD = CAST.map(({ shape, age }) => ADULT_HEIGHT[shape] * blobScale(age)[1]);
// Seen from above, the back of a flat head is its highest edge.
const HEAD_BACK = 0.4;
// The tall ones have less room above them to jump into.
const JUMP_HEIGHT = HEAD.map((height) => MathUtils.clamp(1.28 - height, 0.14, 0.34));

// A soft round shadow, dark in the middle.
function shadowTexture() {
  const canvas = document.createElement("canvas");
  canvas.width = canvas.height = 128;
  const context = canvas.getContext("2d")!;
  const gradient = context.createRadialGradient(64, 64, 0, 64, 64, 64);
  gradient.addColorStop(0, "rgba(0, 0, 0, 0.6)");
  gradient.addColorStop(0.55, "rgba(0, 0, 0, 0.4)");
  gradient.addColorStop(1, "rgba(0, 0, 0, 0)");
  context.fillStyle = gradient;
  context.fillRect(0, 0, 128, 128);
  return new CanvasTexture(canvas);
}

const SHADOW = new PlaneGeometry(1, 1).rotateX(-Math.PI / 2);
const SHADOW_MATERIAL = new MeshBasicMaterial({
  map: shadowTexture(),
  transparent: true,
  depthWrite: false,
});

function subscribeToVisibility(onChange: () => void) {
  document.addEventListener("visibilitychange", onChange);
  return () => document.removeEventListener("visibilitychange", onChange);
}
const isVisible = () => document.visibilityState === "visible";

/** A stage the whole page can click through listens on the body, so it has to find itself there. */
function listenFromBody(state: RootState) {
  state.setEvents({
    compute(event, { size, pointer, raycaster, camera }) {
      pointer.set(
        ((event.clientX - size.left) / size.width) * 2 - 1,
        1 - ((event.clientY - size.top) / size.height) * 2,
      );
      raycaster.setFromCamera(pointer, camera);
    },
  });
}

const head = new Vector3();

function direct(drive: BlobDrive, x: number, z: number, yaw: number, talking: boolean, pose: Pose) {
  drive.x = x;
  drive.z = z;
  drive.yaw = yaw;
  drive.talking = talking;
  drive.pose = pose;
}

type CastProps = {
  layout: GossipLayout;
  beat: GossipBeat;
  reaction: Mood | null;
  /** The bubble's element while someone has a line. */
  bubbleRef: RefObject<HTMLDivElement | null>;
  /** Called with how many blobs there is room for. */
  onCount: (count: number) => void;
};

/** Everyone on stage, the camera, and the bubble over the speaker. One frame callback runs it all. */
function Cast({ layout, beat, reaction, bubbleRef, onCount }: CastProps) {
  const reduceMotion = useReducedMotion();
  const size = useThree((s) => s.size);
  const canvas = useThree((s) => s.gl.domElement);
  const { on, spots, viewHeight, turn, front } = useMemo(
    () => staging(layout, size.width, size.height),
    [layout, size.width, size.height],
  );
  const [popped, setPopped] = useState<number | null>(null);

  // One drive per blob, handed to it once; frames mutate it.
  const drives = useMemo(
    () => CAST.map((): BlobDrive => ({ x: 0, z: 0, yaw: 0, talking: false, pose: "idle" })),
    [],
  );
  // Where each blob's walk is heading, eased; null until the first frame puts everyone in place.
  const goals = useRef<{ x: number; z: number }[]>(null);
  // Seconds since each blob jumped, negative while it is about to. They all jump as they appear.
  const jumps = useRef(CAST.map((_, i) => -0.1 - WAVE_SECONDS * i));
  const roots = useRef<(Group | null)[]>([]);
  const shadows = useRef<(Mesh | null)[]>([]);
  const view = useRef({ height: viewHeight, front });
  const pointer = useRef({ x: 0, age: Infinity, weight: 0 });
  const placedAt = useRef<{
    element: HTMLElement | null;
    left: number;
    top: number;
    tail: number;
  }>({ element: null, left: 0, top: 0, tail: 0 });

  useLayoutEffect(() => onCount(on.length), [on.length, onCount]);

  // Look at the pointer wherever it is on the page, not only over the stage.
  useEffect(() => {
    const follow = (event: PointerEvent) => {
      pointer.current.x = event.clientX;
      pointer.current.age = 0;
    };
    window.addEventListener("pointermove", follow, { passive: true });
    return () => window.removeEventListener("pointermove", follow);
  }, []);

  // A new reaction runs along the row as a wave of jumps; a line landing makes one blob jump.
  useEffect(() => {
    for (let i = 0; i < CAST.length; i++) {
      const wait = reaction ? WAVE_SECONDS * i : beat.parts[i].jump;
      if (wait !== null) jumps.current[i] = -wait;
    }
  }, [reaction, beat]);

  // The canvas takes the pointer only while it is over a blob, so the hand cursor shows there and the
  // page gets the rest. On every move rather than on enter: blobs overlap, and leaving one for the
  // blob behind it is a leave with no enter.
  const catchPointer = useCallback(
    () => canvas.style.setProperty("pointer-events", "auto"),
    [canvas],
  );
  const releasePointer = useCallback(() => canvas.style.removeProperty("pointer-events"), [canvas]);
  const pop = useCallback((id: number) => {
    jumps.current[id] = 0;
    setPopped(id);
  }, []);
  useEffect(() => {
    if (popped === null) return;
    const timer = setTimeout(() => setPopped(null), POP_FACE_MS);
    return () => clearTimeout(timer);
  }, [popped]);

  // Before the blobs' own frames, so they move on this frame's targets.
  useFrame(({ camera, size }, delta) => {
    const v = view.current;
    v.height = ease(v.height, viewHeight, VIEW_RATE, delta, reduceMotion);
    v.front = ease(v.front, front, VIEW_RATE, delta, reduceMotion);
    if (camera instanceof PerspectiveCamera) {
      const aimY = (v.height / 2 - FOOT_ROOM - v.front * Math.sin(PITCH)) / Math.cos(PITCH);
      const distance = v.height / 2 / Math.tan(MathUtils.degToRad(FOV / 2));
      camera.position.set(0, aimY + distance * Math.sin(PITCH), distance * Math.cos(PITCH));
      camera.lookAt(0, aimY, 0);
    }

    const look = pointer.current;
    look.age += delta;
    const interested = !reduceMotion && look.age < LOOK_SECONDS ? 1 : 0;
    look.weight = ease(look.weight, interested, 3, delta, reduceMotion);
    const unitPx = size.height / v.height;

    const arriving = goals.current === null;
    const aims = (goals.current ??= spots.map(([x, z]) => ({ x, z })));
    for (let i = 0; i < drives.length; i++) {
      const drive = drives[i];
      const goal = aims[i];
      const part = beat.parts[i];
      const step = reaction ? 0 : part.step;
      goal.x = ease(goal.x, spots[i][0] + step, WALK_RATE, delta, reduceMotion);
      goal.z = ease(goal.z, spots[i][1], WALK_RATE, delta, reduceMotion);
      const curiosity = !reaction && part.engaged ? 0 : look.weight;
      const aside = (look.x - size.left - size.width / 2) / unitPx - drive.x;
      const yaw = reaction ? 0 : part.yaw * turn;
      direct(
        drive,
        ease(drive.x, goal.x, WALK_RATE, delta, reduceMotion || arriving),
        ease(drive.z, goal.z, WALK_RATE, delta, reduceMotion || arriving),
        yaw + curiosity * (LOOK_YAW * MathUtils.clamp(aside / 2, -1, 1) - yaw),
        !reaction && part.talking,
        reaction ? "idle" : part.pose,
      );

      const t = (jumps.current[i] += delta);
      const air = t > 0 && t < JUMP_SECONDS ? Math.sin((t / JUMP_SECONDS) * Math.PI) : 0;
      const landed = (t - JUMP_SECONDS) / LAND_SECONDS;
      const squash = landed > 0 && landed < 1 ? Math.sin(landed * Math.PI) : 0;
      const root = roots.current[i];
      if (root && !reduceMotion) {
        root.position.y = JUMP_HEIGHT[i] * air;
        root.scale.y = 1 + 0.06 * air - 0.16 * squash;
      }
      const shadow = shadows.current[i];
      if (shadow) {
        const across = CAST_WIDTH[i] * SHADOW_SPREAD * (reduceMotion ? 1 : 1 - 0.35 * air);
        shadow.position.set(drive.x, 0, drive.z);
        shadow.scale.set(across, 1, across);
      }
    }

    // Over the speaker's head, but never off the stage; the tail says where the head really is.
    const element = bubbleRef.current;
    const { speaker } = beat;
    if (!element || speaker === null) return;
    camera.updateMatrixWorld();
    head.set(drives[speaker].x, HEAD[speaker], drives[speaker].z - HEAD_BACK).project(camera);
    const headX = ((head.x + 1) / 2) * size.width;
    let highest = head.y;
    // In a huddle the faces behind a short speaker are right where its bubble would go.
    if (layout === "huddle") {
      for (let i = 0; i < drives.length; i++) {
        head.set(drives[i].x, HEAD[i], drives[i].z - HEAD_BACK).project(camera);
        highest = Math.max(highest, head.y);
      }
    }
    const headY = ((1 - highest) / 2) * size.height;
    const furthest = Math.max(BUBBLE_MARGIN, size.width - element.offsetWidth - BUBBLE_MARGIN);
    const left = Math.round(
      MathUtils.clamp(headX - element.offsetWidth / 2, BUBBLE_MARGIN, furthest),
    );
    const top = Math.round(Math.max(BUBBLE_MARGIN, headY - BUBBLE_GAP - element.offsetHeight));
    const tail = Math.round(headX - left);
    const placed = placedAt.current;
    if (
      placed.element !== element ||
      placed.left !== left ||
      placed.top !== top ||
      placed.tail !== tail
    ) {
      element.style.transform = `translate(${left}px, ${top}px)`;
      element.style.setProperty("--tail-x", `${tail}px`);
      placed.element = element;
      placed.left = left;
      placed.top = top;
      placed.tail = tail;
    }
  }, -1);

  return CAST.map((member, i) => (
    <group key={i}>
      <mesh
        ref={(mesh) => {
          shadows.current[i] = mesh;
        }}
        geometry={SHADOW}
        material={SHADOW_MATERIAL}
      />
      <group
        ref={(group) => {
          roots.current[i] = group;
        }}
        onPointerMove={catchPointer}
        onPointerOut={releasePointer}
      >
        <Blob
          id={i}
          shape={member.shape}
          age={member.age}
          mood={popped === i ? "o" : (reaction ?? beat.parts[i].mood)}
          idle
          position={[spots[i][0], 0, spots[i][1]]}
          drive={drives[i]}
          onSelect={pop}
        />
      </group>
    </group>
  ));
}

/**
 * The blobs on the start screen, passing a rumour along the row while it gets worse (gossip.ts).
 * Fills its parent, which must have a size, over whatever is behind it. Decorative: hidden from
 * assistive tech, and the page takes every click that doesn't land on a blob.
 *
 * Each line is in a `.gossip-bubble` with `data-mood` and `data-kind`; its `--tail-x` (inherited)
 * is how far from the bubble's left edge the speaker's head is.
 */
export default function GossipStage({
  layout,
  reaction = null,
}: {
  layout: GossipLayout;
  /** Every blob wears this face instead of passing the rumour on. null: the rumour plays. */
  reaction?: Mood | null;
}) {
  const reduceMotion = useReducedMotion();
  const visible = useSyncExternalStore(subscribeToVisibility, isVisible);
  const [count, setCount] = useState(CAST.length);
  const [index, setIndex] = useState(0);
  const bubbleRef = useRef<HTMLDivElement>(null);

  const beats = useMemo(() => gossipBeats(castOf(count)), [count]);
  const at = reduceMotion ? stillBeat(beats) : index % beats.length;
  const beat = beats[at];
  // After a reaction the rumour starts over.
  if (reaction && index !== 0) setIndex(0);

  const playing = !reaction && !reduceMotion && visible;
  useEffect(() => {
    if (!playing) return;
    const timer = setTimeout(() => setIndex((at + 1) % beats.length), beats[at].seconds * 1000);
    return () => clearTimeout(timer);
  }, [playing, at, beats]);

  const speaker = reaction ? null : beat.speaker;
  return (
    <div
      aria-hidden="true"
      style={{ position: "relative", width: "100%", height: "100%", pointerEvents: "none" }}
    >
      <Canvas
        // Out of the flow: a canvas has a size of its own, and would stop its parent shrinking.
        style={{ position: "absolute", inset: 0 }}
        flat
        camera={{ fov: FOV, near: 1, far: 200 }}
        gl={{ alpha: true, antialias: true, powerPreference: "low-power" }}
        frameloop={reduceMotion ? "demand" : "always"}
        eventSource={document.body}
        onCreated={listenFromBody}
      >
        <RenderResolution />
        {/* Brighter than the portraits' lights, and lower: this camera is level with the faces, where
            the town's looks down on the lit tops, and bright paper bounces light back up. */}
        <hemisphereLight args={["#ffffff", "#f3e6c8", 2.1]} />
        <directionalLight position={[4, 7, 9]} intensity={2.4} />
        <Cast
          layout={layout}
          beat={beat}
          reaction={reaction}
          bubbleRef={bubbleRef}
          onCount={setCount}
        />
      </Canvas>
      {speaker !== null && (
        // Two elements: this one is moved over the speaker's head, and the bubble itself is free to
        // animate in. Keyed, so every speaker gets a fresh one.
        <div
          key={speaker}
          ref={bubbleRef}
          style={{
            position: "absolute",
            top: 0,
            left: 0,
            width: "max-content",
            maxWidth: `calc(100% - ${2 * BUBBLE_MARGIN}px)`,
          }}
        >
          <div
            className="gossip-bubble"
            data-mood={CAST[speaker].mood}
            data-kind={CAST[speaker].tells === "phone" ? "post" : "say"}
          >
            {CAST[speaker].line}
          </div>
        </div>
      )}
    </div>
  );
}
