import { useCallback, useMemo, useState } from "react";
import toast from "react-hot-toast";
import { useTranslation } from "react-i18next";
import { SetRoute } from "@bindings/client/app";
import { useWailsEvent } from "@/hooks/useWailsEvent";

const isSameLeg = (a, b, c, d) => (a === c && b === d) || (a === d && b === c);

// a route may come back to a stop, but never walks a leg a second time
function addStop(stops, key) {
  const last = stops.at(-1);
  if (key === last) return stops.slice(0, -1);

  const isWalked = stops.some(
    (stop, i) => i > 0 && isSameLeg(stops[i - 1], stop, last, key),
  );

  return isWalked ? null : [...stops, key];
}

export function useRoute(config, setConfig, mapPOIs) {
  const { t } = useTranslation();
  // the stops being picked, null when no route is being created
  const [draft, setDraft] = useState(null);

  const route = config.routes?.[config.current_map];

  const poisByKey = useMemo(
    () =>
      new Map(
        Object.values(mapPOIs ?? {})
          .flatMap((poiList) => poiList ?? [])
          .map((poi) => [poi.key, poi]),
      ),
    [mapPOIs],
  );

  const stopPOIs = useMemo(
    () => (draft ?? route?.stops ?? []).map((key) => poisByKey.get(key)),
    [draft, route?.stops, poisByKey],
  );

  const storeRoute = useCallback(
    (mapName, next) =>
      setConfig((prevConfig) => ({
        ...prevConfig,
        routes: { ...prevConfig.routes, [mapName]: next },
      })),
    [setConfig],
  );

  const saveRoute = (stops, reached, planned = []) => {
    const next = { stops, reached, planned };
    storeRoute(config.current_map, next);
    SetRoute(config.current_map, next);
  };

  useWailsEvent("tmt:map:route-change", ({ data }) => {
    storeRoute(data.map, data.route);
    if (data.recalculated) toast.success(t("route.recalculated"));
  });

  const togglePick = useCallback(
    (key) => {
      const next = addStop(draft ?? [], key);
      if (next) setDraft(next);
      else toast.error(t("route.legUsed"));
    },
    [draft, t],
  );

  const total = route?.stops?.length ?? 0;
  const reached = route?.reached ?? 0;

  return {
    draft,
    isCreating: draft !== null,
    stopPOIs,
    total,
    reached,
    currentStop: draft === null ? stopPOIs[reached] : undefined,
    togglePick,
    start: () => setDraft([]),
    cancel: useCallback(() => setDraft(null), []),
    undo: () => setDraft((stops) => stops.slice(0, -1)),
    finish: () => {
      saveRoute(draft, 0);
      setDraft(null);
    },
    skip: () => saveRoute(route.stops, reached + 1, route.planned),
    restart: () =>
      saveRoute(route.planned?.length ? route.planned : route.stops, 0),
    clear: () => saveRoute([], 0),
  };
}
