import type { ReactNode } from "react";
import { BrandMark } from "../hud/icons.tsx";
import "../hud/hud.css";
import "./start.css";

/**
 * The newspaper page the cover, the setup and the loading screen are all printed on: a masthead
 * with the SIMULATED label, the page itself, and a band across the bottom for whatever comes next.
 * The band is also the ground the blobs stand on.
 */
export default function FrontPage({
  screen,
  children,
  band,
}: {
  screen: "cover" | "setup" | "loading";
  children: ReactNode;
  band: ReactNode;
}) {
  const brand = (
    <>
      <BrandMark />
      <span className="brand-title display">
        Talk <em>of the</em> Town
      </span>
    </>
  );
  return (
    <div className="front" data-screen={screen}>
      <header className="front-masthead">
        {screen === "cover" ? (
          <span className="front-brand">{brand}</span>
        ) : (
          <a className="front-brand" href="#/" aria-label="Talk of the Town. Back to the start">
            {brand}
          </a>
        )}
        <p className="front-label">Simulated · Fictional people, companies and events</p>
      </header>
      <div className="front-body">{children}</div>
      <div className="front-band">{band}</div>
    </div>
  );
}
