import { sparkPath, type PulseDomain } from "../timeline.ts";
import ChartFrame, { CHART_H, CHART_W, type ChartRow } from "./ChartFrame.tsx";
import { bandPath } from "./paths.ts";

/** A spread drawn behind a line: the 10th to 90th percentile, say. */
export type Band = { id: string; low: readonly number[]; high: readonly number[]; color: string };

/**
 * Lines over rounds, with optional shaded bands (a spread such as p10–p90) behind them. A muted series (a cohort too small
 * to trust) is drawn dashed and faint, and says so in the legend and tooltip.
 */
export default function LineChart({
  caption,
  series,
  bands = [],
  done,
  total,
  domain = [0, 100],
  yStep = 25,
  unit,
  legend,
  markers,
  ships,
}: {
  caption: string;
  series: readonly ChartRow[];
  bands?: readonly Band[];
  done: number;
  total: number;
  domain?: PulseDomain;
  yStep?: number;
  unit?: string;
  /** False when the panel already names the lines. */
  legend?: boolean;
  markers?: readonly number[];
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
      markers={markers}
      ships={ships}
    >
      {bands.map((band) => (
        <path
          key={band.id}
          className="chart-band"
          style={{ fill: band.color }}
          d={bandPath(band.low, band.high, done, total, CHART_W, CHART_H, domain)}
        />
      ))}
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
