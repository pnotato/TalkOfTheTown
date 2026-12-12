/** A column of the table: a series, by round. */
export type TableColumn = { id: string; label: string; values: readonly number[] };

/**
 * A chart's numbers as a table, visually hidden: screen readers and keyboard users get every value
 * the picture shows, round by round, up to the round played and no further.
 */
export default function ChartTable({
  caption,
  columns,
  done,
  format,
}: {
  caption: string;
  columns: readonly TableColumn[];
  done: number;
  format: (value: number) => string;
}) {
  const last = Math.min(done, Math.max(-1, ...columns.map((c) => c.values.length - 1)));
  const rounds = Array.from({ length: last + 1 }, (_, k) => k);
  return (
    <table className="visually-hidden">
      <caption>{caption}</caption>
      <thead>
        <tr>
          <th scope="col">Round</th>
          {columns.map((c) => (
            <th key={c.id} scope="col">
              {c.label}
            </th>
          ))}
        </tr>
      </thead>
      <tbody>
        {rounds.length === 0 ? (
          <tr>
            <td colSpan={columns.length + 1}>No rounds played yet</td>
          </tr>
        ) : (
          rounds.map((k) => (
            <tr key={k}>
              <th scope="row">{k === 0 ? "Start" : `After round ${k}`}</th>
              {columns.map((c) => (
                <td key={c.id}>{c.values[k] === undefined ? "–" : format(c.values[k])}</td>
              ))}
            </tr>
          ))
        )}
      </tbody>
    </table>
  );
}
