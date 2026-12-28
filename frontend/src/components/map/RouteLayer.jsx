import { memo } from "react";
import { scaleVar } from "@/utils/markerScale";

const COLORS = { route: "#10b981", next: "#E879F9" };

const toPath = (points) =>
  points.map(({ x, y }, i) => `${i ? "L" : "M"} ${x} ${y}`).join(" ");

function Leg({ points, color, opacity = 1 }) {
  if (points.length < 2) return null;

  const strokeWidth = scaleVar("history-path", "stroke");

  return (
    <path
      d={toPath(points)}
      fill="none"
      stroke={color}
      strokeOpacity={opacity}
      strokeLinejoin="round"
      strokeLinecap="round"
      style={{
        strokeWidth,
        strokeDasharray: `calc(${strokeWidth} * 3.5)`,
      }}
    />
  );
}

// straight legs: the ones walked, the ones ahead, and the way to the next stop
function RouteLayer({ walked, ahead, toNext }) {
  return (
    <svg className={S.layer}>
      <Leg points={walked} color={COLORS.route} opacity={0.3} />
      <Leg points={ahead} color={COLORS.route} />
      <Leg points={toNext} color={COLORS.next} />
    </svg>
  );
}

export default memo(RouteLayer);

const S = {
  layer:
    "pointer-events-none absolute left-0 top-0 size-full overflow-visible z-[1]",
};
