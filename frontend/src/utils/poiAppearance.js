import { indexByFileName } from "@/utils/assets";
import { formatPoiLabel } from "@/utils/poi";

// This creates an object where keys are file paths and values are the image URLs
const icons = import.meta.glob("@assets/icons/POIs/*.png", {
  eager: true,
  import: "default",
});

export const POI_ASSETS = indexByFileName(icons);

export const SECONDARY_LABEL_TYPES = ["btrStop"];

const EXTRACT_COLORS = {
  extractPmc: "#01E599", // Green
  extractScav: "#E59400", // Yellow
  extractShared: "#01E4E5", // Cyan
  extractTransit: "#E53500", // Red
  custom: "#10B981",
};

const DEFAULT_EXTRACT_COLOR = "#01E599"; // Default Green

export const getPoiColor = (poiType) =>
  EXTRACT_COLORS[poiType] ?? DEFAULT_EXTRACT_COLOR;

// loot and spawn markers carry an internal id as their name
export const getPoiDisplayName = (t, poi, mapName) => {
  if (poi.type === "custom") return poi.name;
  if (hasOwnName(poi.type)) {
    return t(`extracts.${poi.type}.${mapName}.${poi.name}`, {
      defaultValue: poi.name,
    });
  }

  const label = formatPoiLabel(t, poi.type);
  return poi.type.startsWith("spawn")
    ? `${label} (${t("poiCategories.spawn")})`
    : label;
};

const hasOwnName = (poiType) =>
  poiType.startsWith("extract") || SECONDARY_LABEL_TYPES.includes(poiType);

// the others are only named when every name is asked for
export const hasPoiCaption = (poiType, showAllNames) =>
  showAllNames || poiType === "custom" || hasOwnName(poiType);

// the ground and its markers, while another floor is on display
export const DIMMED_OPACITY = 0.35;

// stacking order of the markers, anything unlisted is loot
const POI_LAYERS = {
  custom: 8,
  extractShared: 7,
  extractPmc: 6,
  extractScav: 5,
  extractTransit: 4,
  locationName: 3,
  spawnPmc: 2,
  spawnSniper: 2,
  btrStop: 2,
};

export const getPoiLayer = (poiType) => POI_LAYERS[poiType] ?? 1;
