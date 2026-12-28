import { indexByFileName } from "@/utils/assets";
import { FLOOR_ASSETS } from "@/utils/floors";
import { DIMMED_OPACITY } from "@/utils/poiAppearance";

// import Customs from '@assets/maps/customs.svg';
// import Factory from '@assets/maps/factory.svg';
// import GroundZero from '@assets/maps/groundzero.svg';
// import Interchange from '@assets/maps/interchange.svg';
// import Labs from '@assets/maps/labs.svg';
// import Lighthouse from '@assets/maps/lighthouse.svg';
// import Reserve from '@assets/maps/reserve.svg';
// import Shoreline from '@assets/maps/shoreline.svg';
// import Streets from '@assets/maps/streets.svg';
// // import Terminal from '@assets/maps/terminal.svg'; // to do
// import Woods from '@assets/maps/woods.svg';

// const MAP_ASSETS = {
//     customs: Customs,
//     factory: Factory,
//     groundzero: GroundZero,
//     interchange: Interchange,
//     labs: Labs,
//     lighthouse: Lighthouse,
//     reserve: Reserve,
//     shoreline: Shoreline,
//     streets: Streets,
//     // terminal: Terminal, // to do
//     woods: Woods,
// };

// 1. Grab all SVGs in the maps directory
const mapModules = import.meta.glob("@assets/maps/*.svg", {
  eager: true,
  import: "default",
});

// 2. Format the object keys to be lowercase
const MAP_ASSETS = Object.fromEntries(
  Object.entries(indexByFileName(mapModules)).map(([name, url]) => [
    name.toLowerCase(),
    url,
  ]),
);

const DEFAULT_MAP = "customs";

function MapImage({ mapName, floor }) {
  const resolvedMapName = mapName in MAP_ASSETS ? mapName : DEFAULT_MAP;
  const floorAsset = floor && FLOOR_ASSETS[`${resolvedMapName}_${floor}`];

  return (
    <>
      {/* dimmed with opacity, a filter would blur the map once zoomed in */}
      <img
        src={MAP_ASSETS[resolvedMapName]}
        alt={`Map of ${resolvedMapName}`}
        className="map-image w-full h-full object-contain transition-opacity duration-200"
        style={{ opacity: floorAsset ? DIMMED_OPACITY : 1 }}
      />
      {floorAsset && (
        <img
          src={floorAsset}
          alt=""
          className="pointer-events-none absolute inset-0 z-[1] w-full h-full object-contain"
        />
      )}
    </>
  );
}

export default MapImage;
