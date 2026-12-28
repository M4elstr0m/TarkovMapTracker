import { memo } from "react";
import { useViewportCulling } from "@/hooks/useViewportCulling";
import {
  COUNTER_MAP_ROTATION,
  POI_BASE_SIZE,
  scaleVar,
} from "@/utils/markerScale";
import { DIMMED_OPACITY, getPoiLayer } from "@/utils/poiAppearance";

const locationNameStyle = {
  position: "absolute",
  top: "50%",
  left: "50%",
  transform: "translate(-50%, -50%)",
  fontSize: `${POI_BASE_SIZE * 0.3}px`,
  fontWeight: "bold",
  color: "#FFFFFF",
  WebkitTextStroke: "0.2em black",
  strokeLinejoin: "round",
  paintOrder: "stroke fill",
  whiteSpace: "nowrap",
  pointerEvents: "none",
};

function LocationName({ poi, isDimmed }) {
  const containerRef = useViewportCulling();
  const style = {
    position: "absolute",
    left: `${poi.coordinates.x}px`,
    top: `${poi.coordinates.y}px`,
    width: `${POI_BASE_SIZE}px`,
    height: `${POI_BASE_SIZE}px`,
    transform: `translate(-50%, -50%) ${COUNTER_MAP_ROTATION} scale(${scaleVar("location", "scale")})`,
    zIndex: isDimmed ? 0 : getPoiLayer("locationName"),
    opacity: isDimmed ? DIMMED_OPACITY : 1,
    pointerEvents: "none",
  };

  return (
    <span ref={containerRef} style={style}>
      <span style={locationNameStyle} className="uppercase">
        {poi.name}
      </span>
    </span>
  );
}

export default memo(LocationName);
