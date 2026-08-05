import PlayerIcon from "@assets/icons/player.png";
import FriendlyPlayerIcon from "@assets/icons/friendly_player.png";
import { useMemo } from "react";

function Player({ playerData, config, zoomPercent, mapRotation = 0, key }) {
  playerData.is_self = true;

  const minSize = playerData.is_self ? 3 : 2;
  const maxSize = playerData.is_self ? 28 : 20; // export settings to config.go ??
  const minGap = 0.2;
  const maxGap = 2.5;
  const minDropShadow = 0.3;
  const maxDropShadow = 2.5;

  const { size, gap, dropShadow } = useMemo(() => {
    return {
      size: maxSize - zoomPercent * (maxSize - minSize),
      gap: maxGap - zoomPercent * (maxGap - minGap),
      dropShadow: maxDropShadow - zoomPercent * (maxDropShadow - minDropShadow),
    };
  }, [zoomPercent]);

  // The container now has the exact size of the icon
  const containerStyle = {
    position: "absolute",
    left: `${playerData.x}px`,
    top: `${playerData.y}px`,
    width: `${size}px`,
    height: `${size}px`,
    // This centers the entire "player box" on the coordinates
    transform: "translate(-50%, -50%)",
    display: playerData.valid ? "block" : "none",
    transition: "all 0.05s linear",
    zIndex: playerData.is_self ? 10 : 9,
  };

  // The icon fills the container and only handles rotation
  const iconStyle = {
    width: "100%",
    height: "100%",
    transform: `rotate(calc(${playerData.r}deg))`,
    display: "block",

    filter: `drop-shadow(0px 0px ${dropShadow}px ${playerData.is_self ? "#D22D2D" : "#4969B6"})`,
  };

  // The caption sits strictly above the container
  const captionStyle = {
    position: "absolute",
    bottom: "60%", // Position it exactly above the top of the container
    left: "50%",
    // Cancel out the map's own rotation so the caption stays screen-upright
    // (the icon itself is left alone - its heading should rotate with the map)
    transform: `translateX(-50%) rotate(${-mapRotation}deg)`,
    marginBottom: `${gap}px`, // Gap between name and icon

    fontSize: `${size * 0.2 + 0.7}px`,
    fontWeight: "bold",
    WebkitTextStroke: "0.03px black",
    color: playerData.is_self ? "#D22D2D" : "#4969B6",
    textShadow: "1px 1px 2px black",
    whiteSpace: "nowrap",

    pointerEvents: "none",

    display: playerData.is_self ? "none" : "block",
  };

  return (
    <span
      key={key}
      id={playerData.is_self ? "player-self" : `player-friendly-${key}`}
      style={containerStyle}
    >
      {/* Username */}
      <span style={captionStyle} className="uppercase">
        {playerData.username}
      </span>

      {/* Player Icon */}
      <img
        src={playerData.is_self ? PlayerIcon : FriendlyPlayerIcon}
        style={iconStyle}
        alt={`${playerData.username} (Player)`}
      />
    </span>
  );
}

export default Player;
