import type { RunLog } from "../generated/types.ts";
import type { MapName } from "../hud/settings.ts";
import { useBlobSelection } from "../inspector/BlobSelection.tsx";
import CityScene from "../scene/CityScene.tsx";
import HarbourScene from "../scene/HarbourScene.tsx";
import TownScene from "../scene/TownScene.tsx";

/**
 * A map replaying the run, inside the selection provider: it rings the selected blob, makes every
 * blob clickable, and reports what they are doing for the inspector. Every map shares it.
 */
export default function MapStage({
  map,
  run,
  playing,
  speed,
  showGrid,
  onRound,
  onEnd,
}: {
  map: MapName;
  run: RunLog | null;
  playing: boolean;
  speed: number;
  showGrid: boolean;
  onRound: (round: number) => void;
  onEnd: () => void;
}) {
  const { selectedId, selectBlob, updateActivities } = useBlobSelection();
  const props = {
    run,
    playing,
    speed,
    showGrid,
    onRound,
    onEnd,
    selectedId,
    onSelect: selectBlob,
    onActivities: updateActivities,
  };
  if (map === "town") return <TownScene {...props} />;
  if (map === "harbour") return <HarbourScene {...props} />;
  return <CityScene {...props} />;
}
