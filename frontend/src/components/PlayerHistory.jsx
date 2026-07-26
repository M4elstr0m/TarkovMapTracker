import PlayerIcon from "@assets/icons/player.png";
import FriendlyPlayerIcon from "@assets/icons/friendly_player.png";
import { useMemo } from "react";

function PlayerHistory({ playerData, config, zoomPercent }) {
  const minSize = playerData.is_self ? 2 : 1;
  const maxSize = playerData.is_self ? 14 : 12;
  const minGap = 0.5;
  const maxGap = 3;
  const minDropShadow = 0.3;
  const maxDropShadow = 2.5;
  const minStrokeWidth = 0.3;
  const maxStrokeWidth = 2;

  const { size, gap, dropShadow, pathStrokeWidth } = useMemo(() => {
    return {
      size: maxSize - zoomPercent * (maxSize - minSize),
      gap: maxGap - zoomPercent * (maxGap - minGap),
      dropShadow: maxDropShadow - zoomPercent * (maxDropShadow - minDropShadow),
      pathStrokeWidth:
        maxStrokeWidth - zoomPercent * (maxStrokeWidth - minStrokeWidth),
    };
  }, [zoomPercent]);

  if (!playerData.valid) {
    return <></>;
  }

  // Curve logic
  const pathData = useMemo(() => {
    const pts = [{ x: playerData.x, y: playerData.y }, ...playerData.history];
    if (pts.length < 2) return "";

    // Fonction pour calculer les points de contrôle (Tension de la courbe)
    const getControlPoints = (p0, p1, p2, t = 0.2) => {
      const d12 = Math.sqrt(
        Math.pow(p2.x - p1.x, 2) + Math.pow(p2.y - p1.y, 2),
      );
      const d01 = Math.sqrt(
        Math.pow(p1.x - p0.x, 2) + Math.pow(p1.y - p0.y, 2),
      );
      const fa = (t * d01) / (d01 + d12);
      const fb = (t * d12) / (d01 + d12);
      return {
        cp1: { x: p1.x + fa * (p0.x - p2.x), y: p1.y + fa * (p0.y - p2.y) },
        cp2: { x: p1.x - fb * (p0.x - p2.x), y: p1.y - fb * (p0.y - p2.y) },
      };
    };

    let d = `M ${pts[0].x} ${pts[0].y}`;

    for (let i = 0; i < pts.length - 1; i++) {
      const p0 = pts[i - 1] || pts[i];
      const p1 = pts[i];
      const p2 = pts[i + 1];
      const p3 = pts[i + 2] || p2;

      const cp1 = getControlPoints(p0, p1, p2).cp2;
      const cp2 = getControlPoints(p1, p2, p3).cp1;

      // C cp1x cp1y, cp2x cp2y, destX destY
      d += ` C ${cp1.x} ${cp1.y}, ${cp2.x} ${cp2.y}, ${p2.x} ${p2.y}`;
    }
    return d;
  }, [playerData.x, playerData.y, playerData.history]);

  // RANGE OVER HISTORY SITES & PUT LINKS BETWEEN THEM
  const playerHistoryContent = playerData.history.map((historyLocation, i) => {
    console.log(historyLocation.r);

    const iconStyle = {
      width: "100%",
      height: "100%",
      display: "block",
      transform: `rotate(calc(${historyLocation.r}deg))`,
      // filter: `drop-shadow(0px 0px ${dropShadow}px ${playerData.is_self ? '#FF0000FF' : '#0000FFFF'})`,
    };

    const containerStyle = {
      position: "absolute",
      left: `${historyLocation.x}px`,
      top: `${historyLocation.y}px`,
      width: `${size}px`,
      height: `${size}px`,

      transform: "translate(-50%, -50%)",
      display: "block",
      transition: "all 0.05s linear",
      zIndex: 7,
      opacity: 0.6, // Optionnel : rend l'historique un peu plus discret
    };

    return (
      <span key={`history-${playerData.username}-${i}`} style={containerStyle}>
        <img
          src={playerData.is_self ? PlayerIcon : FriendlyPlayerIcon}
          style={iconStyle}
          alt={`${playerData.username} old location ${i} (Player History)`}
        />
      </span>
    );
  });

  return (
    <>
      {/* Le tracé qui relie les points */}
      <svg
        style={{
          position: "absolute",
          top: 0,
          left: 0,
          width: "100%",
          height: "100%",
          pointerEvents: "none",
          zIndex: 6,
        }}
      >
        <path
          d={pathData}
          fill="none"
          stroke={playerData.is_self ? "#D22D2D" : "#4969B6"}
          strokeWidth={pathStrokeWidth}
          strokeOpacity="0.5"
          strokeDasharray={pathStrokeWidth * 3.5} // Optionnel : rend la ligne pointillée
          strokeLinejoin="round" // Crée l'effet de "courbe" aux angles
          strokeLinecap="round"
        />
      </svg>
      {playerHistoryContent}
    </>
  );
}

export default PlayerHistory;
