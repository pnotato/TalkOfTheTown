/** One part of a whole: how to name and paint it. `ink` is the text colour that reads on `color`. */
export type MixPart<K extends string> = { id: K; label: string; color: string; ink: string };

/** A bar split into shares of 100%, each labelled when there is room. */
export default function MixBar<K extends string>({
  parts,
  mix,
}: {
  parts: readonly MixPart<K>[];
  mix: Record<K, number> | null;
}) {
  if (!mix) return <span className="mix mix-empty">–</span>;
  return (
    <span className="mix">
      {parts.map(({ id, label, color, ink }) => {
        const value = Math.round(mix[id]);
        return (
          <span
            key={id}
            title={`${label} ${value}%`}
            style={{ flexGrow: mix[id], background: color, color: ink }}
          >
            <span className="visually-hidden">{label} </span>
            <span className={value < 8 ? "visually-hidden" : undefined}>{value}%</span>
          </span>
        );
      })}
    </span>
  );
}
