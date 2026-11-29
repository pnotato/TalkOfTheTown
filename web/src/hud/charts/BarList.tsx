import { isSmall } from "../../analytics/cohorts.ts";

export type BarRow = {
  id: string;
  label: string;
  /** Null when the group is empty. */
  value: number | null;
  n: number;
  color: string;
};

/**
 * A short ranked list of horizontal bars, each with its group size. It is a real table (group,
 * value, n), so assistive tech reads it as one; the bars only draw the value column. Groups under
 * ten blobs are greyed and marked as few, since one blob can swing their average.
 */
export default function BarList({
  caption,
  rows,
  max = 100,
  unit = "",
}: {
  caption: string;
  rows: readonly BarRow[];
  max?: number;
  unit?: string;
}) {
  return (
    <table className="bar-list">
      <caption>{caption}</caption>
      <thead className="visually-hidden">
        <tr>
          <th scope="col">Group</th>
          <th scope="col">Value</th>
          <th scope="col">Blobs</th>
        </tr>
      </thead>
      <tbody>
        {rows.map((row) => {
          const small = isSmall(row.n);
          const width = row.value === null ? 0 : Math.min(Math.max(row.value / max, 0), 1) * 100;
          return (
            <tr key={row.id} data-small={small}>
              <th scope="row">
                <span className="chart-key" style={{ background: row.color }} aria-hidden />
                {row.label}
              </th>
              <td className="bar-cell">
                <span className="bar-cell-in">
                  <span className="bar-track" aria-hidden>
                    <span
                      className="bar-fill"
                      style={{ width: `${width}%`, background: row.color }}
                    />
                  </span>
                  <span className="bar-value">
                    {row.value === null ? "–" : `${Math.round(row.value)}${unit}`}
                  </span>
                </span>
              </td>
              <td className="bar-n">
                n {row.n}
                {small && <span className="bar-few"> · few</span>}
              </td>
            </tr>
          );
        })}
      </tbody>
    </table>
  );
}
