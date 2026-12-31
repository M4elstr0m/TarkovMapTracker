import { memo, useMemo, useRef } from "react";
import { createPortal } from "react-dom";
import { cn } from "@/utils/cn";
import { gameToMap, mapToGame, screenToMap } from "@/utils/coordinates";
import { simplify, strokePath } from "@/utils/drawing";
import { scaleVar } from "@/utils/markerScale";

const COLOR = "#10b981";

// how much each new sample follows the pointer, lower is steadier
const FOLLOW = 0.5;

// screen pixels around the end of the drawing where it can be carried on
const REACH = 16;

// pen tip, in the pixels of the icon below
const TIP = { x: 2.4, y: 25.6 };

const width = scaleVar("history-path", "stroke");

const dot = (point) => (point ? `M ${point.x} ${point.y} h 0` : "");

function Line({ d, color = COLOR, weight = 1, opacity = 1 }) {
  return (
    <path
      d={d}
      fill="none"
      stroke={color}
      strokeOpacity={opacity}
      strokeLinecap="round"
      strokeLinejoin="round"
      style={{ strokeWidth: `calc(${width} * ${weight})` }}
    />
  );
}

// every stroke is baked into a single path, whatever was drawn
const Drawing = memo(function Drawing({ strokes, mapData, size }) {
  const { d, start, end } = useMemo(() => {
    const lines = strokes.map((stroke) => {
      const points = [];
      for (let i = 0; i < stroke.length; i += 2) {
        const { u, v } = gameToMap(stroke[i], stroke[i + 1], mapData);
        points.push({ x: u * size.width, y: v * size.height });
      }
      return points;
    });

    return {
      // one unbroken path, so that the dashes flow through the joints
      d: lines
        .map((line, i) => {
          const from = lines[i - 1]?.at(-1);
          const carriesOn =
            from && Math.hypot(line[0].x - from.x, line[0].y - from.y) < 0.5;
          const path = strokePath(line);
          return carriesOn ? path.replace(/^M \S+ \S+/, "") : path;
        })
        .join(""),
      start: lines[0]?.[0],
      end: lines.at(-1)?.at(-1),
    };
  }, [strokes, mapData, size]);

  return (
    <>
      <Line d={d} color="#000" weight={2.4} opacity={0.6} />
      <Line d={d} weight={1.2} />
      {/* dashes running from the start to the end show the way */}
      <path d={d} className={S.flow} />
      <Line d={dot(start)} color="#000" weight={5} />
      <Line d={dot(start)} weight={3.6} />
      <Line d={dot(start)} color="#000" weight={1.8} />
      <Line d={dot(end)} color="#000" weight={5} />
      <Line d={dot(end)} weight={3.6} />
    </>
  );
});

// drawn by the app: the system cursor does not reliably sit on its hotspot
function Pen({ penRef }) {
  return createPortal(
    <svg ref={penRef} className={S.pen} viewBox="0 0 24 24">
      {["#000", COLOR].map((color, i) => (
        <path
          key={color}
          stroke={color}
          strokeWidth={i ? 1.8 : 4}
          d="M21.2 6.8a1 1 0 0 0-4-4L3.8 16.2a2 2 0 0 0-.5.8L2 21.4a.5.5 0 0 0 .6.6l4.4-1.3a2 2 0 0 0 .8-.5zM15 5l4 4"
        />
      ))}
    </svg>,
    document.body,
  );
}

function DrawingLayer({
  strokes,
  walkedStrokes,
  mapData,
  size,
  zoomLevel,
  rotation,
  isDrawing,
  onStroke,
  onDetached,
}) {
  const liveRef = useRef(null);
  const penRef = useRef(null);
  const stroke = useRef(null);
  const frame = useRef(0);

  const toPixels = (x, z) => {
    const { u, v } = gameToMap(x, z, mapData);
    return { x: u * size.width, y: v * size.height };
  };
  const lastStroke = strokes.at(-1);
  // a drawing is one line, carried on from where it stops
  const end = lastStroke && toPixels(...lastStroke.slice(-2));

  const toPoint = (surface, e) => {
    const { u, v } = screenToMap(surface, e.clientX, e.clientY, rotation);
    const clamp = (value) => Math.max(0, Math.min(1, value));

    return { x: clamp(u) * size.width, y: clamp(v) * size.height };
  };

  const isAtEnd = (point) =>
    !end || Math.hypot(point.x - end.x, point.y - end.y) <= REACH / zoomLevel;

  const movePen = (e, point) => {
    const pen = penRef.current;
    if (!pen) return;

    pen.style.display = "block";
    pen.style.transform = `translate(${e.clientX - TIP.x}px, ${e.clientY - TIP.y}px)`;
    pen.style.opacity = stroke.current || isAtEnd(point) ? 1 : 0.4;
  };

  const redraw = () => {
    frame.current = 0;
    const current = stroke.current;
    // the line always reaches the tip, only what trails it is smoothed
    liveRef.current?.setAttribute(
      "d",
      current ? strokePath([...current.points, current.pointer]) : "",
    );
  };

  const start = (e) => {
    if (e.button !== 0) return;

    const point = toPoint(e.currentTarget, e);
    if (!isAtEnd(point)) return onDetached();

    e.currentTarget.setPointerCapture(e.pointerId);
    stroke.current = { points: [end ?? point], pointer: point };
    redraw();
  };

  const extend = (e) => {
    const point = toPoint(e.currentTarget, e);
    movePen(e, point);

    const current = stroke.current;
    if (!current) return;

    current.pointer = point;
    // drawn straight into the path, a render per pointer move would lag
    frame.current ||= requestAnimationFrame(redraw);

    const last = current.points.at(-1);
    const next = {
      x: last.x + (point.x - last.x) * FOLLOW,
      y: last.y + (point.y - last.y) * FOLLOW,
    };
    if (Math.hypot(next.x - last.x, next.y - last.y) >= 1 / zoomLevel) {
      current.points.push(next);
    }
  };

  const finish = () => {
    const current = stroke.current;
    if (!current) return;

    stroke.current = null;
    cancelAnimationFrame(frame.current);
    redraw();

    const points = simplify(
      [...current.points, current.pointer],
      1.2 / zoomLevel,
    );
    const length = points.reduce(
      (total, p, i) =>
        i
          ? total + Math.hypot(p.x - points[i - 1].x, p.y - points[i - 1].y)
          : 0,
      0,
    );
    // a plain click is not a stroke
    if (length < 4 / zoomLevel) return;

    onStroke(
      points.flatMap(({ x, y }) =>
        mapToGame({ u: x / size.width, v: y / size.height }, mapData),
      ),
    );
  };

  return (
    <>
      {/* over the markers while drawing, so the line is seen reaching the pen */}
      <svg className={cn(S.layer, isDrawing ? "z-[15]" : "z-[1]")}>
        {walkedStrokes.length > 0 && (
          <g className="opacity-30">
            <Drawing strokes={walkedStrokes} mapData={mapData} size={size} />
          </g>
        )}
        <Drawing strokes={strokes} mapData={mapData} size={size} />
        {isDrawing && end && (
          <circle
            cx={end.x}
            cy={end.y}
            r={REACH / zoomLevel}
            className={S.grip}
            style={{ strokeWidth: 1.5 / zoomLevel }}
          />
        )}
        <path
          ref={liveRef}
          fill="none"
          stroke={COLOR}
          strokeLinecap="round"
          strokeLinejoin="round"
          style={{ strokeWidth: `calc(${width} * 1.2)` }}
        />
      </svg>

      {isDrawing && (
        <>
          <div
            className={S.surface}
            onPointerDown={start}
            onPointerMove={extend}
            onPointerUp={finish}
            onPointerCancel={finish}
            onPointerLeave={() => {
              if (penRef.current) penRef.current.style.display = "none";
            }}
            onContextMenu={(e) => e.preventDefault()}
          />
          <Pen penRef={penRef} />
        </>
      )}
    </>
  );
}

export default memo(DrawingLayer);

const S = {
  layer: "pointer-events-none absolute left-0 top-0 size-full overflow-visible",
  // above every marker, so that drawing over one does not click it
  surface: "absolute inset-0 z-[100] touch-none cursor-none",
  pen: "pointer-events-none fixed left-0 top-0 z-[60] hidden size-7 fill-emerald-900 [stroke-linecap:round] [stroke-linejoin:round]",
  flow: "route-flow",
  grip: "animate-pulse fill-none stroke-white",
};
