import { type PointerEvent, type ReactNode, useState } from "react";
import type { PulseDomain } from "../timeline.ts";
import ChartTable, { type TableColumn } from "./ChartTable.tsx";
import { roundAt, ticks } from "./paths.ts";

/** The SVG's drawing units. It stretches to its box; strokes keep their width (non-scaling). */
export const CHART_W = 600;
export const CHART_H = 200;

/** One thing the chart lists for a round: in the tooltip, the legend and the hidden table. */
export type ChartRow = TableColumn & { color: string; muted?: boolean };

/**
 * What every dashboard chart shares: a y axis in HTML (so its labels don't stretch), the plot,
 * where each announcement so far landed, a crosshair and tooltip under the pointer, the x axis,
 * a legend for two or more series, and a visually hidden table of the same numbers.
 *
 * x is rounds done: 0 is the start, k is after k rounds. The axis always spans the whole run, and
 * nothing past `done` is drawn or listed, so the chart never gives the story away.
 */
export default function ChartFrame({
  caption,
  rows,
  done,
  total,
  domain,
  yStep,
  unit = "",
  markers = [],
  ships = [],
  legend = rows.length > 1,
  children,
}: {
  caption: string;
  rows: readonly ChartRow[];
  done: number;
  total: number;
  domain: PulseDomain;
  yStep: number;
  unit?: string;
  /** Rounds done when each announcement so far was made. */
  markers?: readonly number[];
  /** Rounds done when each feature shipped. */
  ships?: readonly number[];
  legend?: boolean;
  /** The SVG's marks, drawn in CHART_W × CHART_H units. */
  children: ReactNode;
}) {
  const [hover, setHover] = useState<number | null>(null);
  const [low, high] = domain;
  const share = (v: number) => (high <= low ? 0 : ((v - low) / (high - low)) * 100);
  const format = (v: number) => `${Math.round(v)}${unit}`;
  const xLabels = ticks([0, total], total >= 40 ? 10 : 5).filter((k) => k <= total);
  const at = hover === null ? null : Math.min(hover, done);

  function onPointerMove(event: PointerEvent<HTMLDivElement>) {
    const box = event.currentTarget.getBoundingClientRect();
    if (box.width <= 0 || done < 0) return;
    setHover(roundAt((event.clientX - box.left) / box.width, total, done));
  }

  return (
    <figure className="chart">
      <div className="chart-body">
        <div className="chart-y" aria-hidden>
          {ticks(domain, yStep).map((v) => (
            <span key={v} style={{ bottom: `${share(v)}%` }}>
              {format(v)}
            </span>
          ))}
        </div>
        <div
          className="chart-plot"
          onPointerMove={onPointerMove}
          onPointerLeave={() => setHover(null)}
          aria-hidden
        >
          {ticks(domain, yStep).map((v) => (
            <span key={v} className="chart-grid" style={{ bottom: `${share(v)}%` }} />
          ))}
          <svg viewBox={`0 0 ${CHART_W} ${CHART_H}`} preserveAspectRatio="none">
            {children}
          </svg>
          {markers
            .filter((k) => k <= done)
            .map((k) => (
              <span
                key={k}
                className="chart-marker"
                style={{ left: `${(k / Math.max(total, 1)) * 100}%` }}
              />
            ))}
          {ships
            .filter((k) => k < done)
            .map((k) => (
              <span
                key={k}
                className="chart-marker chart-marker-ship"
                style={{ left: `${(k / Math.max(total, 1)) * 100}%` }}
              />
            ))}
          {at !== null && (
            <>
              <span className="chart-cross" style={{ left: `${(at / total) * 100}%` }} />
              <div
                className="chart-tip"
                data-side={at / total > 0.6 ? "left" : "right"}
                style={{ left: `${(at / total) * 100}%` }}
              >
                <strong>{at === 0 ? "Start" : `After round ${at}`}</strong>
                {rows.map((row) => {
                  const v = row.values[at];
                  return (
                    <span key={row.id} className="chart-tip-row" data-muted={row.muted}>
                      <span className="chart-key" style={{ background: row.color }} />
                      {row.label}
                      <b>{v === undefined ? "–" : format(v)}</b>
                    </span>
                  );
                })}
              </div>
            </>
          )}
        </div>
        <div className="chart-x" aria-hidden>
          {xLabels.map((k) => (
            <span key={k} style={{ left: `${(k / Math.max(total, 1)) * 100}%` }}>
              {k === 0 ? "Start" : k}
            </span>
          ))}
        </div>
      </div>
      {legend && (
        <ul className="chart-legend" aria-hidden>
          {rows.map((row) => (
            <li key={row.id} data-muted={row.muted}>
              <span className="chart-key" style={{ background: row.color }} />
              {row.label}
            </li>
          ))}
        </ul>
      )}
      <ChartTable caption={caption} columns={rows} done={done} format={format} />
    </figure>
  );
}
