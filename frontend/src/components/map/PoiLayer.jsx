import { memo } from "react";
import LocationName from "@components/LocationName";
import MapPOI from "@components/MapPOI";
import { poiFilterKey } from "@/utils/poi";

function PoiLayer({ mapPOIs, config, onSelectCustomPOI }) {
  return Object.entries(mapPOIs)
    .filter(([poiType]) => config[poiFilterKey(poiType)])
    .flatMap(([poiType, poiList]) =>
      poiList.map((poi, j) =>
        poiType === "locationName" ? (
          <LocationName key={`${poiType}-${j}-object`} poi={poi} />
        ) : (
          <MapPOI
            key={`${poiType}-${j}-object`}
            poi={poi}
            mapName={config.current_map}
            onSelectCustomPOI={onSelectCustomPOI}
          />
        ),
      ),
    );
}

export default memo(PoiLayer);
