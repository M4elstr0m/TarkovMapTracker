import { memo, useMemo, useRef, useState } from "react";
import { cn } from "@/utils/cn";
import { gameToMap, mapToGame, screenToMap } from "@/utils/coordinates";
import { snapToLines } from "@/utils/drawing";
import { COUNTER_MAP_ROTATION } from "@/utils/markerScale";

// screen pixels within which the pointer takes hold of the line or a milestone
const REACH = 14;
const BADGE_REACH = 11;
// two milestones closer than this would hide one another
const SPACING = 20;

function Badge({ point, label, scale, layer, className }) {
  return (
    <span
      className={cn(S.badge, className)}
      style={{
        left: `${point.x}px`,
        top: `${point.y}px`,
        zIndex: layer,
        transform: `translate(-50%, -50%) ${COUNTER_MAP_ROTATION} scale(${scale})`,
      }}
    >
      {label}
    </span>
  );
}

function MilestoneLayer({
  milestones,
  strokes,
  done,
  mapData,
  size,
  zoomLevel,
  iconScale,
  rotation,
  isMarking,
  onAdd,
  onRemove,
}) {
  const [hover, setHover] = useState(null);
  const pressedAt = useRef(null);

  const toPixels = useMemo(
    () => (x, z) => {
      const { u, v } = gameToMap(x, z, mapData);
      return { x: u * size.width, y: v * size.height };
    },
    [mapData, size],
  );
  const lines = useMemo(
    () =>
      strokes.map((stroke) =>
        Array.from({ length: stroke.length / 2 }, (_, i) =>
          toPixels(stroke[2 * i], stroke[2 * i + 1]),
        ),
      ),
    [strokes, toPixels],
  );
  const points = useMemo(
    () => milestones.map(([x, z]) => toPixels(x, z)),
    [milestones, toPixels],
  );

  const scale = iconScale / zoomLevel;

  const pointerAt = (e) => {
    const { u, v } = screenToMap(
      e.currentTarget,
      e.clientX,
      e.clientY,
      rotation,
    );
    return { x: u * size.width, y: v * size.height };
  };

  const isWithin = (a, b, pixels) => Math.hypot(a.x - b.x, a.y - b.y) <= pixels;

  // the milestone under the pointer, else the spot of the line it would mark
  const targetAt = (e) => {
    const pointer = pointerAt(e);
    const index = points.findIndex((p) =>
      isWithin(p, pointer, BADGE_REACH * scale),
    );
    if (index >= 0) return { index, point: points[index] };

    const spot = snapToLines(pointer, lines);
    const isFree =
      spot?.distance <= REACH / zoomLevel &&
      !points.some((p) => isWithin(p, spot, SPACING * scale));
    return isFree ? { point: spot } : null;
  };

  const add = (e) => {
    const start = pressedAt.current;
    const hasPanned =
      start && Math.hypot(e.clientX - start.x, e.clientY - start.y) >= 5;
    const target = !hasPanned && targetAt(e);
    if (!target || target.index !== undefined) return;

    setHover(null);
    onAdd(
      mapToGame(
        {
          u: target.point.x / size.width,
          v: target.point.y / size.height,
        },
        mapData,
      ),
    );
  };

  const remove = (e) => {
    e.preventDefault();
    const target = targetAt(e);
    if (target?.index === undefined) return;

    setHover(null);
    onRemove(target.index);
  };

  return (
    <>
      {points.slice(done).map((point, offset) => {
        const i = done + offset;
        return (
          <Badge
            key={i}
            point={point}
            scale={scale}
            // the earlier one stays readable when zooming out makes them meet
            layer={20 + points.length - i}
            label={i + 1}
            className={cn(isMarking && hover?.index === i && S.removing)}
          />
        );
      })}

      {isMarking && hover && hover.index === undefined && (
        <Badge
          point={hover.point}
          scale={scale}
          layer={20}
          label={points.length + 1}
          className="opacity-60"
        />
      )}

      {isMarking && (
        <div
          className={cn(S.surface, hover && "cursor-pointer")}
          onMouseDown={(e) => {
            pressedAt.current = { x: e.clientX, y: e.clientY };
          }}
          onPointerMove={(e) => setHover(targetAt(e))}
          onPointerLeave={() => setHover(null)}
          onClick={add}
          onContextMenu={remove}
        />
      )}
    </>
  );
}

export default memo(MilestoneLayer);

const S = {
  // above every marker, a milestone is meant to be read first
  badge:
    "pointer-events-none absolute flex size-5 items-center justify-center rounded-full border-2 border-black bg-emerald-400 font-mono text-[10px] font-bold text-black shadow-[0_0_0_1px_var(--color-emerald-400)]",
  removing: "bg-red-500 shadow-[0_0_0_1px_var(--color-red-500)]",
  surface: "absolute inset-0 z-[100]",
};
