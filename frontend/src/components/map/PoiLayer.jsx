import { memo } from "react";
import LocationName from "@components/LocationName";
import MapPOI from "@components/MapPOI";
import { poiFilterKey } from "@/utils/poi";

function PoiLayer({
  mapPOIs,
  config,
  trackedKeys,
  onSelectCustomPOI,
  onToggleTracked,
  onPickStop,
  stopNumbers,
  currentKey,
}) {
  return Object.entries(mapPOIs).flatMap(([poiType, poiList]) => {
    const isTypeShown = config[poiFilterKey(poiType)];

    return (poiList ?? []).map((poi, j) => {
      const isTracked = trackedKeys.includes(poi.key);

      const stopNumber = stopNumbers.get(poi.key);

      // tracked and route markers stay on the map even when filtered out
      if (!isTypeShown && !isTracked && !stopNumber) return null;

      return poiType === "locationName" ? (
        <LocationName key={`${poiType}-${j}-object`} poi={poi} />
      ) : (
        <MapPOI
          key={`${poiType}-${j}-object`}
          poi={poi}
          mapName={config.current_map}
          onSelectCustomPOI={onSelectCustomPOI}
          isTracked={isTracked || poi.key === currentKey}
          onToggleTracked={onToggleTracked}
          onPickStop={onPickStop}
          stopNumber={stopNumber}
          showAllNames={config.show_all_names}
        />
      );
    });
  });
}

export default memo(PoiLayer);
