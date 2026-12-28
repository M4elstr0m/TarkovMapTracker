// import IconExtractPmc from '@assets/icons/POIs/extractPmc.png';
// import IconExtractShared from '@assets/icons/POIs/extractShared.png';
// import IconCustom from '@assets/icons/POIs/extractShared.png';

// const POI_ASSETS = {
//     custom: IconCustom,
//     extractPmc: IconExtractPmc,
//     extractShared: IconExtractShared,
// };

import { memo, useRef } from "react";
import { useTranslation } from "react-i18next";
import GlowIcon from "@components/common/GlowIcon";
import { cn } from "@/utils/cn";
import { useViewportCulling } from "@/hooks/useViewportCulling";
import {
  COUNTER_MAP_ROTATION,
  POI_BASE_SIZE,
  scaleVar,
} from "@/utils/markerScale";
import {
  getPoiColor,
  getPoiDisplayName,
  getPoiLayer,
  DIMMED_OPACITY,
  hasPoiCaption,
  POI_ASSETS,
  SECONDARY_LABEL_TYPES,
} from "@/utils/poiAppearance";

function MapPOI({
  poi,
  mapName,
  onSelectCustomPOI,
  isTracked,
  onToggleTracked,
  onPickStop,
  stopNumber,
  showAllNames,
  isDimmed,
}) {
  const { t } = useTranslation();
  const containerRef = useViewportCulling();
  const pressedAt = useRef(null);

  if (!(poi.type in POI_ASSETS)) {
    return null;
  }

  const isExtract = poi.type.startsWith("extract");
  const isCustom = poi.type === "custom";
  const isSecondaryLabel = SECONDARY_LABEL_TYPES.includes(poi.type);
  const hasCaption = hasPoiCaption(poi.type, showAllNames);
  const isMinorLabel = !isExtract && !isCustom && !isSecondaryLabel;
  const isEditable = isCustom && !onPickStop;
  const displayName = getPoiDisplayName(t, poi, mapName);

  const variant =
    (isCustom && "custom") ||
    (isExtract && "extract") ||
    (isSecondaryLabel && "label") ||
    "loot";
  const scale = scaleVar(variant, "scale");
  const unscaled = (length) => `calc(${length} / ${scale})`;
  const color = getPoiColor(poi.type);
  // panning starts and ends on the same marker, only a still press is a pick
  const isStillPress = (e) =>
    !pressedAt.current ||
    Math.hypot(
      e.clientX - pressedAt.current.x,
      e.clientY - pressedAt.current.y,
    ) < 5;

  const handleClick = (e) => {
    if (onPickStop) {
      if (isStillPress(e)) onPickStop(poi.key);
    } else if (isCustom) {
      onSelectCustomPOI(poi.name);
    }
  };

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
    // under the floor drawing and as faded as the ground it covers
    zIndex: isDimmed ? 0 : getPoiLayer(poi.type),
    opacity: isDimmed ? DIMMED_OPACITY : 1,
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

  // same look as the location names
  const pinLabelStyle = {
    fontSize: unscaled(
      `${POI_BASE_SIZE * 0.3}px * ${scaleVar("location", "scale")}`,
    ),
    WebkitTextStroke: "0.2em black",
    color: "#FFFFFF",
    textShadow: "none",
  };

  // sized off the location names, the marker itself shrinks far more on zoom
  const minorLabelStyle = {
    fontSize: unscaled(
      `${POI_BASE_SIZE * 0.22}px * ${scaleVar("location", "scale")}`,
    ),
    WebkitTextStroke: "0.15em black",
    color: "#FFFFFF",
    textShadow: "none",
  };

  return (
    <span ref={containerRef} style={containerStyle} data-poi-key={poi.key}>
      {hasCaption && (
        <span
          style={{
            ...captionStyle,
            ...(isMinorLabel && minorLabelStyle),
            ...(isCustom && pinLabelStyle),
          }}
          className="uppercase"
        >
          {displayName}
        </span>
      )}
      <span
        onMouseDown={(e) => {
          pressedAt.current = { x: e.clientX, y: e.clientY };
        }}
        onClick={handleClick}
        onContextMenu={(e) => {
          e.preventDefault();
          onToggleTracked(poi.key);
        }}
        className={cn("map-marker relative block size-full", {
          "cursor-pointer": onPickStop,
          "cursor-edit": isEditable,
        })}
      >
        {isTracked && <span className={S.trackedRing} />}
        {stopNumber && <span className={S.stopNumber}>{stopNumber}</span>}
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

const S = {
  stopNumber:
    "pointer-events-none absolute -right-[35px] -top-[25px] z-10 flex h-[65px] min-w-[65px] whitespace-nowrap px-[12px] items-center justify-center rounded-full border-[6px] border-emerald-500 bg-black font-mono text-[36px] font-bold text-emerald-400",
  trackedRing:
    "pointer-events-none absolute -inset-[22px] rounded-full border-[8px] border-white shadow-[0_0_0_5px_black] animate-pulse",
};
