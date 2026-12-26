import { memo } from "react";
import GlowIcon from "@components/common/GlowIcon";
import { getPlayerAppearance } from "@/utils/playerAppearance";
import { COUNTER_MAP_ROTATION, scaleVar } from "@/utils/markerScale";

function Player({ playerData }) {
  playerData.is_self = true;

  const { variant, icon, color } = getPlayerAppearance(playerData.is_self);
  const size = scaleVar(variant, "size");

  // The container now has the exact size of the icon
  const containerStyle = {
    position: "absolute",
    left: `${playerData.x}px`,
    top: `${playerData.y}px`,
    width: size,
    height: size,
    // This centers the entire "player box" on the coordinates
    transform: "translate(-50%, -50%)",
    display: playerData.valid ? "block" : "none",
    transition: "all 0.05s linear",
    zIndex: playerData.is_self ? 10 : 9,
  };

  // The caption sits strictly above the container
  const captionStyle = {
    position: "absolute",
    bottom: "60%", // Position it exactly above the top of the container
    left: "50%",
    // Cancel out the map's own rotation so the caption stays screen-upright
    // (the icon itself is left alone - its heading should rotate with the map)
    transform: `translateX(-50%) ${COUNTER_MAP_ROTATION}`,
    marginBottom: scaleVar(variant, "gap"), // Gap between name and icon

    fontSize: `calc(${size} * 0.2 + 0.7px)`,
    fontWeight: "bold",
    WebkitTextStroke: "0.03px black",
    color,
    textShadow: "1px 1px 2px black",
    whiteSpace: "nowrap",

    pointerEvents: "none",

    display: playerData.is_self ? "none" : "block",
  };

  return (
    <span
      id={playerData.is_self ? "player-self" : undefined}
      style={containerStyle}
    >
      {/* Username */}
      <span style={captionStyle} className="uppercase">
        {playerData.username}
      </span>

      {/* Player Icon */}
      <GlowIcon
        src={icon}
        alt={`${playerData.username} (Player)`}
        color={color}
        radius={scaleVar(variant, "dropShadow")}
        rotation={`${playerData.r}deg`}
      />
    </span>
  );
}

export default memo(Player);
