import ChartFrame, { CHART_H, CHART_W, type ChartRow } from "./ChartFrame.tsx";
import { bandPath, stackLayers } from "./paths.ts";

/**
 * Shares piled up to 100%, round by round, from the first layer on the floor upwards. A thin gap
 * in the surface colour separates neighbouring layers. The legend and tooltip list layers top
 * first, the way the eye meets them.
 */
export default function StackedArea({
  caption,
  layers,
  done,
  total,
  markers,
  ships,
}: {
  caption: string;
  /** Bottom first. */
  layers: readonly ChartRow[];
  done: number;
  total: number;
  markers?: readonly number[];
  ships?: readonly number[];
}) {
  const stack = stackLayers(layers.map((l) => l.values));
  return (
    <ChartFrame
      caption={caption}
      rows={[...layers].reverse()}
      done={done}
      total={total}
      domain={[0, 100]}
      yStep={25}
      unit="%"
      markers={markers}
      ships={ships}
    >
      {stack.map(({ lower, upper }, i) => (
        <path
          key={layers[i].id}
          className="chart-layer"
          style={{ fill: layers[i].color }}
          d={bandPath(lower, upper, done, total, CHART_W, CHART_H)}
        />
      ))}
    </ChartFrame>
  );
}
