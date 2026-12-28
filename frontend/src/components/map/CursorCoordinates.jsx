import { useEffect, useState } from "react";
import { useTranslation } from "react-i18next";
import { screenToGame } from "@/utils/coordinates";

// long enough for a wheel zoom to settle under a still pointer
const ZOOM_SETTLE_MS = 250;

function CursorCoordinates({ mapRef, mapData, rotation, isPlacing }) {
  const { t } = useTranslation();
  const [pointer, setPointer] = useState(null);
  const [coordinates, setCoordinates] = useState(null);

  useEffect(() => {
    let last = null;
    let timer;

    const read = () => {
      if (!last) return;
      setPointer(last);
      setCoordinates(
        screenToGame(mapRef.current, last.x, last.y, mapData, rotation),
      );
    };
    const move = (e) => {
      last = { x: e.clientX, y: e.clientY };
      read();
    };
    const zoom = (e) => {
      move(e);
      clearTimeout(timer);
      timer = setTimeout(read, ZOOM_SETTLE_MS);
    };

    window.addEventListener("mousemove", move);
    window.addEventListener("wheel", zoom);

    return () => {
      clearTimeout(timer);
      window.removeEventListener("mousemove", move);
      window.removeEventListener("wheel", zoom);
    };
  }, [mapRef, mapData, rotation]);

  const [x, z] = coordinates ?? ["--", "--"];

  return (
    <>
      {isPlacing && pointer && (
        <>
          <span className={S.vertical} style={{ left: pointer.x }} />
          <span className={S.horizontal} style={{ top: pointer.y }} />
          <span
            className={S.reticle}
            style={{ left: pointer.x, top: pointer.y }}
          />
        </>
      )}

      <div data-hud className={S.box}>
        {isPlacing && <span className={S.hint}>{t("map.placeHint")}</span>}
        <span>
          <span className={S.axis}>X</span> {x}
          <span className={S.axis}> Z</span> {z}
        </span>
      </div>
    </>
  );
}

export default CursorCoordinates;

const S = {
  box: "fixed bottom-6 left-10 z-40 flex min-w-44 flex-col gap-1 px-4 py-2 bg-black/68 border border-emerald-900/60 font-mono text-[11px] font-bold tracking-[0.1em] text-emerald-400 tabular-nums pointer-events-none select-none",
  axis: "text-emerald-700",
  hint: "text-[9px] tracking-normal text-emerald-500/60",
  vertical: "pointer-events-none fixed inset-y-0 z-30 w-px bg-emerald-500/40",
  horizontal: "pointer-events-none fixed inset-x-0 z-30 h-px bg-emerald-500/40",
  reticle:
    "pointer-events-none fixed z-30 size-5 -translate-x-1/2 -translate-y-1/2 rounded-full border border-emerald-400",
};
