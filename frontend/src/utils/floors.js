import floors from "@/data/floors.json";
import { indexByFileName } from "@/utils/assets";

export const FLOOR_ASSETS = indexByFileName(
  import.meta.glob("@assets/maps/floors/*.{svg,webp}", {
    eager: true,
    import: "default",
  }),
);

// lowest first, null stands for the ground floor
export function getFloors(mapName) {
  const levels = Object.keys(floors[mapName] ?? {});
  if (levels.length === 0) return [];

  return [...levels, null].sort((a, b) => Number(a ?? 1) - Number(b ?? 1));
}

const isWithin = (x, z, [x1, z1, x2, z2]) =>
  x >= Math.min(x1, x2) &&
  x <= Math.max(x1, x2) &&
  z >= Math.min(z1, z2) &&
  z <= Math.max(z1, z2);

// ranges come from tarkov.dev, without areas they apply to the whole map
export function floorAt(mapName, player) {
  const { game_x: x, game_y: height, game_z: z } = player;
  let match = { level: null, bottom: -Infinity };

  for (const [level, extents] of Object.entries(floors[mapName] ?? {})) {
    for (const { height: range, areas } of extents) {
      const [bottom, top] = range;
      const isInside =
        height >= bottom &&
        height < top &&
        (areas.length === 0 || areas.some((area) => isWithin(x, z, area)));

      // overlapping ranges belong to the floor that starts highest
      if (isInside && bottom > match.bottom) match = { level, bottom };
    }
  }

  return match.level;
}

// a marker key ends with its game coordinates, without a height it is taken as
// standing on the ground, except for custom pins which can be anywhere
export function isOnAnotherFloor(mapName, poi, floor) {
  if (poi.type === "custom" || getFloors(mapName).length === 0) return false;
  if (poi.floor) return (poi.floor === "ground" ? null : poi.floor) !== floor;
  if (poi.height === null) return floor !== null;

  const [x, z] = poi.key.slice(poi.key.lastIndexOf(":") + 1).split(",");

  return (
    floorAt(mapName, {
      game_x: Number(x),
      game_y: poi.height,
      game_z: Number(z),
    }) !== floor
  );
}
