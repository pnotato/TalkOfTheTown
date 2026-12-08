import type { Story } from "../../analytics/stories.ts";

function outcome({ heard, shipped }: Story): string {
  if (!shipped) return heard ? "Not shipped yet" : "Nobody has heard it yet";
  const points = Math.round(shipped.gap ?? 0);
  const size = Math.abs(points);
  if (points === 0) return "Matched what they heard";
  return `${size} ${points < 0 ? "below" : "above"} what they heard`;
}

function Shock({ value }: { value: number }) {
  const n = Math.round(value);
  return (
    <span className="story-shock">
      <strong>{n === 0 ? "±0" : n < 0 ? `▼ ${-n}` : `▲ ${n}`}</strong> perception
    </span>
  );
}

/**
 * One row per announcement on a 0–100 scale: a ring where the company pitched it, a dot (with the
 * middle 80% of blobs shaded) for what people heard, and a diamond for what shipped.
 */
export default function StoryRows({ stories }: { stories: readonly Story[] }) {
  return (
    <div className="stories">
      <ul className="story-legend" aria-hidden>
        <li>
          <span className="story-mark story-claimed" /> Claimed
        </li>
        <li>
          <span className="story-mark story-heard" /> Heard
        </li>
        <li>
          <span className="story-mark story-shipped" /> Shipped
        </li>
      </ul>
      <ol className="story-list">
        {stories.map((s) => {
          const median = s.heard?.p50;
          const end = s.shipped?.delivered;
          const text = [
            `Claimed ${s.claimed}`,
            median === undefined ? null : `heard ${Math.round(median)}`,
            end === undefined ? null : `shipped ${end}`,
          ]
            .filter(Boolean)
            .join(", ");
          return (
            <li key={s.id} className="story">
              <span className="story-name">{s.headline}</span>
              {s.shipped && <Shock value={s.shipped.shock} />}
              <span className="visually-hidden">{text}</span>
              <div className="story-track" title={text} aria-hidden>
                {s.heard && (
                  <span
                    className="story-band"
                    style={{ left: `${s.heard.p10}%`, width: `${s.heard.p90 - s.heard.p10}%` }}
                  />
                )}
                {median !== undefined && end !== undefined && (
                  <span
                    className="story-gap"
                    style={{
                      left: `${Math.min(median, end)}%`,
                      width: `${Math.abs(median - end)}%`,
                    }}
                  />
                )}
                {median !== undefined && (
                  <span className="story-mark story-heard" style={{ left: `${median}%` }} />
                )}
                {end !== undefined && (
                  <span className="story-mark story-shipped" style={{ left: `${end}%` }} />
                )}
                <span className="story-mark story-claimed" style={{ left: `${s.claimed}%` }} />
              </div>
              <span className="story-outcome">{outcome(s)}</span>
            </li>
          );
        })}
      </ol>
    </div>
  );
}
