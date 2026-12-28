import { distanceTo } from "@/utils/coordinates";
import { useEffect, useRef } from "react";
import { useTranslation } from "react-i18next";
import {
  getPoiColor,
  getPoiDisplayName,
  hasPoiCaption,
  POI_ASSETS,
} from "@/utils/poiAppearance";

const EDGE_MARGIN = 24;
const SPACING = 36;

const centerOf = (element) => {
  const rect = element?.getBoundingClientRect();
  if (!rect?.width) return null;

  return { x: rect.left + rect.width / 2, y: rect.top + rect.height / 2 };
};

const isOnScreen = ({ x, y }) =>
  x >= EDGE_MARGIN &&
  x <= window.innerWidth - EDGE_MARGIN &&
  y >= EDGE_MARGIN &&
  y <= window.innerHeight - EDGE_MARGIN;

// where the ray from origin to an off-screen target leaves the window
function projectToEdge(origin, target) {
  const dx = target.x - origin.x;
  const dy = target.y - origin.y;

  const edgeX = dx > 0 ? window.innerWidth - EDGE_MARGIN : EDGE_MARGIN;
  const edgeY = dy > 0 ? window.innerHeight - EDGE_MARGIN : EDGE_MARGIN;
  const ratioX = dx ? (edgeX - origin.x) / dx : Infinity;
  const ratioY = dy ? (edgeY - origin.y) / dy : Infinity;
  const ratio = Math.min(ratioX, ratioY);

  const isSide = ratioX < ratioY;
  const edge = isSide ? (dx > 0 ? "right" : "left") : dy > 0 ? "bottom" : "top";

  return {
    x: origin.x + dx * ratio,
    y: origin.y + dy * ratio,
    angle: Math.atan2(dy, dx),
    edge,
  };
}

function findHudAt({ x, y }) {
  const pad = SPACING / 2;

  return Array.from(document.querySelectorAll("[data-hud]"))
    .map((element) => element.getBoundingClientRect())
    .find(
      (rect) =>
        x > rect.left - pad &&
        x < rect.right + pad &&
        y > rect.top - pad &&
        y < rect.bottom + pad,
    );
}

function avoidHud(position) {
  const rect = findHudAt(position);
  if (!rect) return;

  const isLower = rect.top > window.innerHeight / 2;
  position.y = isLower ? rect.top - SPACING / 2 : rect.bottom + SPACING / 2;
}

// slides along the edge to the nearest spot free of other markers and the HUD
function avoidOthers(position, placed) {
  const isSide = position.edge === "left" || position.edge === "right";
  const axis = isSide ? "y" : "x";
  const limit = (isSide ? window.innerHeight : window.innerWidth) - EDGE_MARGIN;
  const overlaps = (spot) =>
    placed.some(
      (other) =>
        Math.abs(other.x - spot.x) < SPACING &&
        Math.abs(other.y - spot.y) < SPACING,
    );

  if (!overlaps(position)) return;

  for (let i = 1; i <= 2 * placed.length + 4; i++) {
    const offset = Math.ceil(i / 2) * SPACING * (i % 2 ? 1 : -1);
    const spot = { ...position, [axis]: position[axis] + offset };
    const isInside = spot[axis] >= EDGE_MARGIN && spot[axis] <= limit;

    if (isInside && !overlaps(spot) && !findHudAt(spot)) {
      position[axis] = spot[axis];
      return;
    }
  }
}

function TrackedIndicators({
  pois,
  mapName,
  stopNumbers,
  showNames,
  showAllNames,
  player,
  nextStopKey,
  onSelect,
  onUntrack,
}) {
  const { t } = useTranslation();
  const indicators = useRef(new Map());
  const targets = useRef(new Map());

  const findTarget = (key) => {
    let element = targets.current.get(key);
    if (!element?.isConnected) {
      element = document.querySelector(`[data-poi-key="${CSS.escape(key)}"]`);
      targets.current.set(key, element);
    }
    return element;
  };

  // followed every frame: panning, zooming, rotating and resizing all move markers
  useEffect(() => {
    let frame;

    const update = () => {
      const player = centerOf(document.getElementById("player-self"));
      const origin =
        player && isOnScreen(player)
          ? player
          : { x: window.innerWidth / 2, y: window.innerHeight / 2 };
      const placed = [];

      for (const poi of pois) {
        const indicator = indicators.current.get(poi.key);
        if (!indicator) continue;

        const target = centerOf(findTarget(poi.key));
        // on screen, the next stop only keeps its distance, under its own marker
        const isUnderMarker =
          target && isOnScreen(target) && poi.key === nextStopKey && player;
        if (isUnderMarker) {
          const { height } = findTarget(poi.key).getBoundingClientRect();
          const below = { x: target.x, y: target.y + height / 2 };

          indicator.style.display = findHudAt(below) ? "none" : "block";
          indicator.style.transform = `translate(${below.x}px, ${below.y}px)`;
          indicator.dataset.edge = "inside";
          continue;
        }

        if (!target || isOnScreen(target)) {
          indicator.style.display = "none";
          continue;
        }

        const position = projectToEdge(origin, target);
        avoidHud(position);
        avoidOthers(position, placed);
        placed.push(position);

        indicator.style.display = "block";
        indicator.style.transform = `translate(${position.x}px, ${position.y}px)`;
        indicator.style.setProperty("--angle", `${position.angle}rad`);
        indicator.dataset.edge = position.edge;
      }

      frame = requestAnimationFrame(update);
    };

    if (pois.length > 0) update();

    return () => cancelAnimationFrame(frame);
  }, [pois, nextStopKey, player]);

  return pois.map((poi) => {
    const name = getPoiDisplayName(t, poi, mapName);
    const color = getPoiColor(poi.type);
    const distance = distanceTo(player, poi);
    const hasName = showNames && hasPoiCaption(poi.type, showAllNames);

    return (
      <div
        key={poi.key}
        ref={(element) => indicators.current.set(poi.key, element)}
        className={S.anchor}
        style={{ display: "none" }}
      >
        <button
          onClick={() => onSelect(findTarget(poi.key))}
          onContextMenu={(e) => {
            e.preventDefault();
            onUntrack(poi.key);
          }}
          title={name}
          className={S.badge}
          style={{ borderColor: color }}
        >
          <img src={POI_ASSETS[poi.type]} alt={name} className="size-5" />
        </button>
        {stopNumbers.has(poi.key) && (
          <span className={S.stopNumber}>{stopNumbers.get(poi.key)}</span>
        )}
        <span className={S.arrow} style={{ borderLeftColor: color }} />
        {(hasName || distance !== null) && (
          <span className={S.caption} style={{ color }}>
            {hasName && <span className={S.name}>{name}</span>}
            {distance !== null && (
              <span className={S.distance}>
                {t("map.distance", { meters: distance })}
              </span>
            )}
          </span>
        )}
      </div>
    );
  });
}

export default TrackedIndicators;

const S = {
  anchor: "group fixed left-0 top-0 z-40 select-none",
  badge:
    "group-data-[edge=inside]:hidden absolute -left-4 -top-4 flex size-8 items-center justify-center rounded-full border-2 bg-black/86 cursor-pointer",
  stopNumber:
    "group-data-[edge=inside]:hidden pointer-events-none absolute left-1.5 -top-6 flex h-4 min-w-4 whitespace-nowrap px-1 items-center justify-center rounded-full border border-emerald-500 bg-black font-mono text-[9px] font-bold text-emerald-400",
  arrow:
    "group-data-[edge=inside]:hidden pointer-events-none absolute -left-[4px] -top-[5px] border-y-[5px] border-y-transparent border-l-[8px] [transform:rotate(var(--angle))_translateX(22px)]",
  caption:
    "pointer-events-none absolute flex flex-col whitespace-nowrap font-mono text-[10px] font-bold uppercase [text-shadow:0_0_3px_black,0_0_3px_black] group-data-[edge=left]:left-7 group-data-[edge=left]:top-0 group-data-[edge=left]:-translate-y-1/2 group-data-[edge=right]:right-7 group-data-[edge=right]:top-0 group-data-[edge=right]:-translate-y-1/2 group-data-[edge=right]:items-end group-data-[edge=top]:top-7 group-data-[edge=top]:-translate-x-1/2 group-data-[edge=top]:items-center group-data-[edge=bottom]:bottom-7 group-data-[edge=bottom]:-translate-x-1/2 group-data-[edge=bottom]:items-center group-data-[edge=inside]:-translate-x-1/2 group-data-[edge=inside]:items-center",
  name: "group-data-[edge=inside]:hidden",
  distance: "text-white normal-case tabular-nums",
};
