import { useCallback, useEffect, useMemo, useState } from "react";
import toast from "react-hot-toast";
import { useTranslation } from "react-i18next";
import { SetDisplayFilter, SetRoute } from "@bindings/client/app";
import { useWailsEvent } from "@/hooks/useWailsEvent";
import { drawnLegs, milestonesOn } from "@/utils/drawing";

const NO_STROKES = [];
const NO_MILESTONES = [];
const UNDOABLE = { stops: "stops", draw: "strokes", milestones: "milestones" };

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
  // the route being picked or drawn, null when none is being created
  const [draft, setDraft] = useState(null);
  const isDrawing = draft?.mode === "draw";
  const isMarking = draft?.mode === "milestones";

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

  const stopPOIs = useMemo(() => {
    const picked = draft?.mode === "stops" ? draft.stops : undefined;
    const stops = draft ? (picked ?? []) : (route?.stops ?? []);

    return stops.map((key) => poisByKey.get(key));
  }, [draft, route?.stops, poisByKey]);

  const strokes = (draft ? draft.strokes : route?.strokes) ?? NO_STROKES;
  const milestones =
    (draft ? draft.milestones : route?.milestones) ?? NO_MILESTONES;
  // hidden, not dropped, until the drawing is saved without their stroke
  const shownMilestones = useMemo(
    () => (isDrawing ? milestonesOn(milestones, strokes) : milestones),
    [isDrawing, milestones, strokes],
  );

  const isDrawn = !!route?.strokes?.length;
  // how far along its milestones a saved drawing was walked, one more once over
  const done = !draft && isDrawn ? (route.reached ?? 0) : 0;
  const isDrawnComplete = done > 0 && done > milestones.length;

  const legs = useMemo(
    () =>
      isDrawnComplete
        ? { walked: [], ahead: NO_STROKES }
        : drawnLegs(strokes, milestones, done),
    [strokes, milestones, done, isDrawnComplete],
  );

  const storeRoute = useCallback(
    (mapName, next) =>
      setConfig((prevConfig) => ({
        ...prevConfig,
        routes: { ...prevConfig.routes, [mapName]: next },
      })),
    [setConfig],
  );

  const saveRoute = (changes) => {
    const next = {
      stops: [],
      reached: 0,
      planned: [],
      strokes: [],
      milestones: [],
      planned_milestones: [],
      ...changes,
    };
    storeRoute(config.current_map, next);
    SetRoute(config.current_map, next);
  };

  useWailsEvent("tmt:map:route-change", ({ data }) => {
    storeRoute(data.map, data.route);
    if (data.recalculated) toast.success(t("route.recalculated"));
  });

  const showPath = () => {
    setConfig((prevConfig) => ({
      ...prevConfig,
      mapdisplayfilter_route_path: true,
    }));
    SetDisplayFilter("mapdisplayfilter_route_path", true);
  };

  const cancel = useCallback(() => setDraft(null), []);
  const undo = useCallback(
    () =>
      setDraft((current) => {
        if (!current) return current;

        const list = UNDOABLE[current.mode];
        return { ...current, [list]: current[list].slice(0, -1) };
      }),
    [],
  );

  const addMilestone = useCallback(
    (milestone) =>
      setDraft(
        (current) =>
          current && {
            ...current,
            milestones: [...current.milestones, milestone],
          },
      ),
    [],
  );
  const removeMilestone = useCallback(
    (index) =>
      setDraft(
        (current) =>
          current && {
            ...current,
            milestones: current.milestones.filter((_, i) => i !== index),
          },
      ),
    [],
  );

  const addStroke = useCallback(
    (stroke) =>
      setDraft(
        (current) =>
          current && { ...current, strokes: [...current.strokes, stroke] },
      ),
    [],
  );

  const isDrafting = draft !== null;
  useEffect(() => {
    if (!isDrafting) return;

    const onKey = (e) => {
      if (e.key === "Escape") cancel();
      if ((e.ctrlKey || e.metaKey) && e.key === "z") undo();
    };
    window.addEventListener("keydown", onKey);

    return () => window.removeEventListener("keydown", onKey);
  }, [isDrafting, cancel, undo]);

  const togglePick = useCallback(
    (key) => {
      const next = addStop(draft?.stops ?? [], key);
      if (next) setDraft((current) => ({ ...current, stops: next }));
      else toast.error(t("route.legUsed"));
    },
    [draft, t],
  );

  const total = route?.stops?.length ?? 0;
  const reached = route?.reached ?? 0;

  return {
    draft,
    isCreating: draft !== null,
    isDrawing,
    isMarking,
    milestones: shownMilestones,
    addMilestone,
    removeMilestone,
    // what to show of a drawing: the one being made, else the saved one
    strokes,
    aheadStrokes: legs.ahead,
    walkedStrokes: legs.walked,
    done,
    isDrawn,
    isDrawnComplete,
    stopPOIs,
    total,
    reached,
    currentStop: draft === null ? stopPOIs[reached] : undefined,
    togglePick,
    addStroke,
    warnDetached: useCallback(
      () => toast.error(t("route.detached"), { id: "route-detached" }),
      [t],
    ),
    start: () =>
      setDraft({ mode: "stops", stops: [], strokes: [], milestones: [] }),
    setMode: (mode) => setDraft((current) => ({ ...current, mode })),
    edit: (mode) =>
      setDraft({
        mode,
        stops: [],
        strokes: route.strokes,
        milestones: route.milestones ?? [],
        isEditing: true,
      }),
    cancel,
    undo,
    finish: () => {
      // leaving an edit without a change keeps the progress
      if (
        draft.isEditing &&
        draft.strokes === route.strokes &&
        draft.milestones === (route.milestones ?? draft.milestones)
      ) {
        setDraft(null);
        return;
      }

      if (draft.mode === "stops") saveRoute({ stops: draft.stops });
      else {
        saveRoute({
          strokes: draft.strokes,
          milestones: milestonesOn(draft.milestones, draft.strokes),
        });
      }
      showPath();
      setDraft(null);
    },
    skip: () => saveRoute({ ...route, reached: reached + 1 }),
    restart: () =>
      saveRoute(
        isDrawn
          ? {
              strokes: route.strokes,
              milestones: route.planned_milestones?.length
                ? route.planned_milestones
                : route.milestones,
            }
          : {
              stops: route.planned?.length ? route.planned : route.stops,
            },
      ),
    clear: () => saveRoute({}),
  };
}
