// import IconExtractPmc from '@assets/icons/POIs/extractPmc.png';
// import IconExtractShared from '@assets/icons/POIs/extractShared.png';
// import IconCustom from '@assets/icons/POIs/extractShared.png';

// const POI_ASSETS = {
//     custom: IconCustom,
//     extractPmc: IconExtractPmc,
//     extractShared: IconExtractShared,
// };

import { memo } from "react";
import { useTranslation } from "react-i18next";
import GlowIcon from "@components/common/GlowIcon";
import { useViewportCulling } from "@/hooks/useViewportCulling";
import { indexByFileName } from "@/utils/assets";
import {
  COUNTER_MAP_ROTATION,
  POI_BASE_SIZE,
  scaleVar,
} from "@/utils/markerScale";

// This creates an object where keys are file paths and values are the image URLs
const icons = import.meta.glob("@assets/icons/POIs/*.png", {
  eager: true,
  import: "default",
});

const POI_ASSETS = indexByFileName(icons);

const SECONDARY_LABEL_TYPES = ["btrStop"];

const EXTRACT_COLORS = {
  extractPmc: "#01E599", // Green
  extractScav: "#E59400", // Yellow
  extractShared: "#01E4E5", // Cyan
  extractTransit: "#E53500", // Red
  custom: "#FEFEFE",
};

const DEFAULT_EXTRACT_COLOR = "#01E599"; // Default Green

function MapPOI({ poi, mapName, onSelectCustomPOI }) {
  const { t } = useTranslation();
  const containerRef = useViewportCulling();

  if (!(poi.type in POI_ASSETS)) {
    return null;
  }

  const isExtract = poi.type.startsWith("extract");
  const isCustom = poi.type === "custom";
  const isSecondaryLabel = SECONDARY_LABEL_TYPES.includes(poi.type);
  const hasCaption = isExtract || isCustom || isSecondaryLabel;

  const displayName =
    isExtract || isSecondaryLabel
      ? t(`extracts.${poi.type}.${mapName}.${poi.name}`, {
          defaultValue: poi.name,
        })
      : poi.name;

  const variant =
    (isCustom && "custom") ||
    (isExtract && "extract") ||
    (isSecondaryLabel && "label") ||
    "loot";
  const scale = scaleVar(variant, "scale");
  const unscaled = (length) => `calc(${length} / ${scale})`;
  const color = EXTRACT_COLORS[poi.type] ?? DEFAULT_EXTRACT_COLOR;
  const iconLabel = poi.type + ": " + displayName + " (POI)";

  const containerStyle = {
    position: "absolute",
    left: `${poi.coordinates.x}px`,
    top: `${poi.coordinates.y}px`,
    width: `${POI_BASE_SIZE}px`,
    height: `${POI_BASE_SIZE}px`,
    // This centers the entire "player box" on the coordinates, and cancels
    // out the map's own rotation so the icon+caption stay screen-upright
    transform: `translate(-50%, -50%) ${COUNTER_MAP_ROTATION} scale(${scale})`,
    zIndex: isCustom ? 8 : isExtract ? 7 : 6,
  };

  const captionStyle = {
    position: "absolute",
    bottom: `calc(100% + ${scaleVar(variant, "gap")})`,
    // bottom: '80%', // Position it exactly above the top of the container
    left: "50%",
    transform: "translateX(-50%)", // Center text horizontally relative to icon
    zIndex: 1,
    // marginBottom: `${gap}px`, // Gap between name and icon

    fontSize: `${POI_BASE_SIZE * (isSecondaryLabel ? 0.23 : 0.3)}px`,
    fontWeight: "bold",
    WebkitTextStroke: isExtract
      ? "0.4em white"
      : `${unscaled(isSecondaryLabel ? "0.01px" : "0.05px")} black`,
    strokeLinejoin: "round",
    paintOrder: "stroke fill",
    color: isExtract
      ? `color-mix(in srgb, ${color} 70%, black)`
      : isSecondaryLabel
        ? "#FFFFFF"
        : color,
    textShadow: isExtract
      ? "none"
      : `${unscaled("1px")} ${unscaled("1px")} ${unscaled(isSecondaryLabel ? "1px" : "2px")} black`,
    whiteSpace: "nowrap",

    pointerEvents: "none",
  };

  return (
    <span ref={containerRef} style={containerStyle}>
      {hasCaption && (
        <span style={captionStyle} className="uppercase">
          {displayName}
        </span>
      )}
      <span
        onClick={() => {
          if (isCustom) onSelectCustomPOI(poi.name);
        }}
        className="map-marker relative block size-full"
      >
        {isExtract || isCustom ? (
          <GlowIcon
            src={POI_ASSETS[poi.type]}
            alt={iconLabel}
            color={color}
            radius={scaleVar(variant, "dropShadow")}
            supersampling={1}
          />
        ) : (
          <img
            src={POI_ASSETS[poi.type]} // new icon
            className="size-full"
            alt={iconLabel}
          />
        )}
      </span>
    </span>
  );
}

export default memo(MapPOI);
