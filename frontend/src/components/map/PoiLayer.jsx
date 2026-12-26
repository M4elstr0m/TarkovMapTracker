import { memo } from "react";
import MapPOI from "@components/MapPOI";
import { poiFilterKey } from "@/utils/poi";

function PoiLayer({ mapPOIs, config, onSelectCustomPOI }) {
  return Object.entries(mapPOIs)
    .filter(([poiType]) => config[poiFilterKey(poiType)])
    .flatMap(([poiType, poiList]) =>
      poiList.map((poi, j) => (
        <MapPOI
          key={`${poiType}-${j}-object`}
          poi={poi}
          mapName={config.current_map}
          onSelectCustomPOI={onSelectCustomPOI}
        />
      )),
    );
}

export default memo(PoiLayer);
