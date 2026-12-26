import { memo, useMemo } from "react";
import { getPlayerAppearance } from "@/utils/playerAppearance";
import { scaleVar } from "@/utils/markerScale";
import { buildSmoothPath } from "@/utils/path";

function PlayerHistory({ playerData }) {
  // Curve logic
  const pathData = useMemo(() => {
    if (!playerData.valid) return "";

    return buildSmoothPath([
      { x: playerData.x, y: playerData.y },
      ...playerData.history,
    ]);
  }, [playerData.valid, playerData.x, playerData.y, playerData.history]);

  if (!playerData.valid) {
    return null;
  }

  const { variant, icon, color } = getPlayerAppearance(playerData.is_self);
  const size = scaleVar(`${variant}-history`, "size");
  const pathStrokeWidth = scaleVar("history-path", "stroke");

  return (
    <>
      {/* Le tracé qui relie les points */}
      <svg style={S.pathLayer}>
        <path
          d={pathData}
          fill="none"
          stroke={color}
          strokeOpacity="0.5"
          style={{
            strokeWidth: pathStrokeWidth,
            strokeDasharray: `calc(${pathStrokeWidth} * 3.5)`, // Optionnel : rend la ligne pointillée
          }}
          strokeLinejoin="round" // Crée l'effet de "courbe" aux angles
          strokeLinecap="round"
        />
      </svg>
      {/* RANGE OVER HISTORY SITES & PUT LINKS BETWEEN THEM */}
      {playerData.history.map((location, i) => (
        <span
          key={`history-${playerData.username}-${i}`}
          style={{
            ...S.marker,
            left: `${location.x}px`,
            top: `${location.y}px`,
            width: size,
            height: size,
          }}
        >
          <img
            src={icon}
            style={{ ...S.icon, transform: `rotate(calc(${location.r}deg))` }}
            alt={`${playerData.username} old location ${i} (Player History)`}
          />
        </span>
      ))}
    </>
  );
}

export default memo(PlayerHistory);

const S = {
  pathLayer: {
    position: "absolute",
    top: 0,
    left: 0,
    width: "100%",
    height: "100%",
    pointerEvents: "none",
    zIndex: 6,
  },
  marker: {
    position: "absolute",
    transform: "translate(-50%, -50%)",
    display: "block",
    transition: "all 0.05s linear",
    zIndex: 7,
    opacity: 0.6, // Optionnel : rend l'historique un peu plus discret
  },
  icon: {
    width: "100%",
    height: "100%",
    display: "block",
  },
};
