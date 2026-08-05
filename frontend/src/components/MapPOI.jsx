// import IconExtractPmc from '@assets/icons/POIs/extractPmc.png';
// import IconExtractShared from '@assets/icons/POIs/extractShared.png';
// import IconCustom from '@assets/icons/POIs/extractShared.png';

// const POI_ASSETS = {
//     custom: IconCustom,
//     extractPmc: IconExtractPmc,
//     extractShared: IconExtractShared,
// };

import { useMemo } from "react";
import { useTranslation } from "react-i18next";

// This creates an object where keys are file paths and values are the image URLs
const icons = import.meta.glob("@assets/icons/POIs/*.png", {
  eager: true,
  import: "default",
});

const POI_ASSETS = Object.entries(icons).reduce((acc, [path, url]) => {
  // Extract the filename without extension (e.g., 'extractPmc')
  const name = path.split("/").pop().replace(".png", "");
  acc[name] = url;
  return acc;
}, {});

const SECONDARY_LABEL_TYPES = ["btrStop"];

function MapPOI({
  poi,
  config,
  zoomPercent,
  mapRotation = 0,
  keyValue,
  setPOIOverlayVisibility,
  setSelectedCustomPOIName,
}) {
  const { t } = useTranslation();
  const isExtract = poi.type.startsWith("extract");
  const isCustom = poi.type === "custom";
  const isSecondaryLabel = SECONDARY_LABEL_TYPES.includes(poi.type);
  const hasCaption = isExtract || isCustom || isSecondaryLabel;

  const displayName =
    isExtract || isSecondaryLabel
      ? t(`extracts.${poi.type}.${config.current_map}.${poi.name}`, {
          defaultValue: poi.name,
        })
      : poi.name;

  const minSize = isExtract || isCustom || isSecondaryLabel ? 3 : 1;
  const maxSize = isExtract || isCustom ? 10 : 8; // export settings to config.go ??
  const minGap = isCustom ? 0.1 : 0.4;
  const maxGap = isCustom ? 0.2 : 0.6;
  const minDropShadow = 0.5;
  const maxDropShadow = 3;

  const { size, gap, dropShadow } = useMemo(() => {
    return {
      size: Math.round(maxSize - zoomPercent * (maxSize - minSize)),
      gap: maxGap - zoomPercent * (maxGap - minGap),
      dropShadow: Math.round(
        maxDropShadow - zoomPercent * (maxDropShadow - minDropShadow),
      ),
    };
  }, [zoomPercent]);

  const containerStyle = {
    position: "absolute",
    left: `${poi.coordinates.x}px`,
    top: `${poi.coordinates.y}px`,
    width: `${size}px`,
    height: `${size}px`,
    // This centers the entire "player box" on the coordinates, and cancels
    // out the map's own rotation so the icon+caption stay screen-upright
    transform: `translate(-50%, -50%) rotate(${-mapRotation}deg)`,
    transition: "all 0.05s linear",
    zIndex: isCustom ? 8 : isExtract ? 7 : 6,
  };

  const getExtractColor = (type) => {
    switch (type) {
      case "extractPmc":
        return "#01E599"; // Green
      case "extractScav":
        return "#E59400"; // Yellow
      case "extractShared":
        return "#01E4E5"; // Cyan
      case "extractTransit":
        return "#E53500"; // Red
      case "custom":
        return "#FEFEFE";
      default:
        return "#01E599"; // Default Green
    }
  };

  const iconStyle = {
    width: "100%",
    height: "100%",

    filter:
      isExtract || isCustom
        ? `drop-shadow(0px 0px ${dropShadow}px ${getExtractColor(poi.type)})`
        : "none",
  };

  const captionStyle = {
    position: "absolute",
    bottom: `calc(100% + ${gap}px)`,
    // bottom: '80%', // Position it exactly above the top of the container
    left: "50%",
    transform: "translateX(-50%)", // Center text horizontally relative to icon
    // marginBottom: `${gap}px`, // Gap between name and icon

    fontSize: `${size * (isSecondaryLabel ? 0.23 : 0.3)}px`,
    fontWeight: "bold",
    WebkitTextStroke: isSecondaryLabel ? "0.01px black" : "0.05px black",
    color: isSecondaryLabel ? "#FFFFFF" : `${getExtractColor(poi.type)}`,
    textShadow: isSecondaryLabel ? "1px 1px 1px black" : "1px 1px 2px black",
    whiteSpace: "nowrap",

    pointerEvents: "none",
  };

  if (!(poi.type in POI_ASSETS)) {
    console.log("Skipping POI with unknown type: " + poi.type);
    return null;
  }

  const poiAsset = POI_ASSETS[poi.type] || POI_ASSETS.custom;

  return (
    <span key={keyValue} style={containerStyle}>
      <span style={captionStyle} className="uppercase">
        {hasCaption ? displayName : null}
      </span>
      <span
        onClick={() => {
          if (isCustom) {
            setSelectedCustomPOIName(poi.name);
            setPOIOverlayVisibility(true);
          }
        }}
        className="block transition-transform duration-200 ease-out hover:scale-110"
      >
        <img
          src={poiAsset} // new icon
          style={iconStyle}
          alt={poi.type + ": " + displayName + " (POI)"}
        />
      </span>
    </span>
  );
}

export default MapPOI;
