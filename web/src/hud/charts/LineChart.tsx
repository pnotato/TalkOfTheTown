import { sparkPath, type PulseDomain } from "../timeline.ts";
import ChartFrame, { CHART_H, CHART_W, type ChartRow } from "./ChartFrame.tsx";

/**
 * Lines over rounds. A muted series (a cohort too small
 * to trust) is drawn dashed and faint, and says so in the legend and tooltip.
 */
export default function LineChart({
  caption,
  series,
  done,
  total,
  domain = [0, 100],
  yStep = 50,
  unit,
  legend,
  ships,
}: {
  caption: string;
  series: readonly ChartRow[];
  done: number;
  total: number;
  domain?: PulseDomain;
  yStep?: number;
  unit?: string;
  /** False when the panel already names the lines. */
  legend?: boolean;
  ships?: readonly number[];
}) {
  const end = (values: readonly number[]) => Math.min(done, values.length - 1);
  return (
    <ChartFrame
      caption={caption}
      rows={series}
      done={done}
      total={total}
      domain={domain}
      yStep={yStep}
      unit={unit}
      legend={legend}
      ships={ships}
    >
      {series.map((s) => (
        <path
          key={s.id}
          className="chart-line"
          data-muted={s.muted}
          style={{ stroke: s.color }}
          d={sparkPath(s.values, done, total, CHART_W, CHART_H, domain)}
        />
      ))}
      {series.map((s) => {
        const k = end(s.values);
        if (k < 0 || total <= 0) return null;
        const [low, high] = domain;
        const v = Math.min(Math.max(s.values[k], low), high);
        return (
          <line
            key={s.id}
            className="chart-dot"
            data-muted={s.muted}
            style={{ stroke: s.color }}
            x1={(k / total) * CHART_W}
            x2={(k / total) * CHART_W}
            y1={CHART_H - ((v - low) / (high - low)) * CHART_H}
            y2={CHART_H - ((v - low) / (high - low)) * CHART_H}
          />
        );
      })}
    </ChartFrame>
  );
}
