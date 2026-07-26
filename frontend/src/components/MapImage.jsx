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
export const MAP_ASSETS = Object.entries(mapModules).reduce(
  (acc, [path, url]) => {
    const fileName = path.split("/").pop().replace(".svg", "").toLowerCase();
    acc[fileName] = url;
    return acc;
  },
  {},
);

function MapImage({ mapName }) {
  const mapAsset = MAP_ASSETS[mapName] || MAP_ASSETS.customs;

  if (!(mapName in MAP_ASSETS)) {
    mapName = "customs";
    console.log("Loaded default map: " + mapName);
  }

  return (
    <img
      src={mapAsset}
      alt={"Map of " + mapName}
      className="map-image w-full h-full object-contain"
    />
  );
}

export default MapImage;
