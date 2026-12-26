const POI_OVERRIDES = {
  custom: "PINS",
  lootMedbagSmu06: "MEDICAL BAG (SMU06)",
  lootPcBlock: "COMPUTER TOWER",
  lootShturmansStash: "SHTURMAN'S STASH",
  lootBuriedBarrelCache: "BURIED BARREL",
};

const autoFormatPoiLabel = (key) => {
  // 1. Check if we have a hand-written name first
  if (POI_OVERRIDES[key]) return POI_OVERRIDES[key].toUpperCase();

  // 2. Fallback to dynamic formatting
  return (
    key
      // Add space before capital letters and numbers
      .replace(/([A-Z0-9])/g, " $1")
      // Strip the category prefix (shown by the category header instead)
      .replace(/^(extract|loot|spawn)/i, "")
      // Clean up
      .toUpperCase()
      .trim()
      // Optional: replace double spaces if they occur from the regex
      .replace(/\s\s+/g, " ")
  );
};

export const formatPoiLabel = (t, key) =>
  t(`poi.${key}`, { defaultValue: autoFormatPoiLabel(key) });

const POI_CATEGORY_ORDER = ["custom", "extract", "loot", "spawn", "other"];

const getPoiCategory = (poiType) => {
  if (poiType === "custom") return "custom";
  if (poiType.startsWith("extract")) return "extract";
  if (poiType.startsWith("loot")) return "loot";
  if (poiType.startsWith("spawn")) return "spawn";
  return "other";
};

const sortPoiTypes = (poiTypes) => {
  const sorted = [...poiTypes].sort();
  const btrStopIndex = sorted.indexOf("btrStop");

  if (btrStopIndex !== -1) {
    sorted.splice(btrStopIndex, 1);
    const spawnPmcIndex = sorted.indexOf("spawnPmc");
    sorted.splice(
      spawnPmcIndex === -1 ? sorted.length : spawnPmcIndex + 1,
      0,
      "btrStop",
    );
  }

  return sorted;
};

export const groupPoiTypesByCategory = (poiTypes) => {
  const sorted = sortPoiTypes(poiTypes);

  return POI_CATEGORY_ORDER.map((category) => ({
    category,
    types: sorted.filter((type) => getPoiCategory(type) === category),
  })).filter((group) => group.types.length > 0);
};

export const poiFilterKey = (poiType) => `mapdisplayfilter_poi_${poiType}`;
