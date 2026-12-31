import {
  Check,
  MapPin,
  Milestone,
  Pencil,
  Repeat,
  Route,
  SkipForward,
  Trash,
  Undo2,
  X,
} from "lucide-react";
import { useTranslation } from "react-i18next";
import ActionButton, { actionIconClasses } from "@components/map/ActionButton";
import AnimatedHeight from "@components/map/AnimatedHeight";
import { getPoiColor, getPoiDisplayName } from "@/utils/poiAppearance";
import { cn } from "@/utils/cn";
import { drawingLength } from "@/utils/drawing";

const MODES = [
  { mode: "stops", icon: MapPin, label: "route.modeMarkers" },
  { mode: "draw", icon: Pencil, label: "route.modeDraw" },
];

function IconButton({ icon: Icon, label, ...props }) {
  return (
    <button title={label} aria-label={label} className={S.iconBtn} {...props}>
      <Icon size={12} />
    </button>
  );
}

function TextButton({ icon: Icon, label, ...props }) {
  return (
    <button className={S.textBtn} {...props}>
      <Icon size={12} className="shrink-0" /> {label}
    </button>
  );
}

function ModeSwitch({ mode, onChange }) {
  const { t } = useTranslation();

  return (
    <div className="flex">
      {MODES.map(({ icon: Icon, label, ...option }) => (
        <button
          key={option.mode}
          className={cn(S.mode, mode === option.mode && S.activeMode)}
          onClick={() => onChange(option.mode)}
        >
          <Icon size={11} className="shrink-0" /> {t(label)}
        </button>
      ))}
    </div>
  );
}

function CreationContent({ route }) {
  const { t } = useTranslation();
  const { draft, isDrawing, isMarking } = route;
  const list = { stops: draft.stops, draw: draft.strokes }[draft.mode];
  const isEmpty = !(list ?? draft.milestones).length;

  const hint = () => {
    if (isMarking) return t("route.milestoneHint");
    if (!isDrawing) return t("route.hint");
    if (isEmpty) return t("route.drawHint");
    return t("map.distance", { meters: drawingLength(draft.strokes) });
  };

  return (
    <>
      {!draft.isEditing && (
        <ModeSwitch mode={draft.mode} onChange={route.setMode} />
      )}
      <span className={S.hint}>{hint()}</span>
      <div className="flex gap-1">
        <TextButton
          icon={Check}
          label={t("route.done")}
          onClick={route.finish}
          disabled={isEmpty && !isMarking}
        />
        <IconButton
          icon={Undo2}
          label={t("route.undo")}
          onClick={route.undo}
          disabled={isEmpty}
        />
        <IconButton
          icon={X}
          label={t("common.cancel")}
          onClick={route.cancel}
        />
      </div>
    </>
  );
}

function DrawnContent({ route }) {
  const { t } = useTranslation();
  const hasMilestones = route.milestones.length > 0;

  return (
    <>
      <span className={S.stopName}>
        {t("map.distance", { meters: drawingLength(route.aheadStrokes) })}
      </span>
      <div className="flex gap-1">
        <TextButton
          icon={Milestone}
          label={t("route.milestones")}
          onClick={() => route.edit("milestones")}
        />
        {hasMilestones && (
          <IconButton
            icon={SkipForward}
            label={t("route.skip")}
            onClick={route.skip}
          />
        )}
        {route.done > 0 && (
          <IconButton
            icon={Repeat}
            label={t("route.restart")}
            onClick={route.restart}
          />
        )}
      </div>
      <div className="flex gap-1">
        <TextButton
          icon={Pencil}
          label={t("route.modeDraw")}
          onClick={() => route.edit("draw")}
        />
        <IconButton icon={X} label={t("route.clear")} onClick={route.clear} />
      </div>
    </>
  );
}

function FollowingContent({ route, mapName }) {
  const { t } = useTranslation();
  const { currentStop } = route;

  return (
    <>
      <span
        className={S.stopName}
        style={{ color: currentStop && getPoiColor(currentStop.type) }}
      >
        {currentStop ? getPoiDisplayName(t, currentStop, mapName) : "?"}
      </span>
      <div className="flex gap-1">
        <TextButton
          icon={SkipForward}
          label={t("route.skip")}
          onClick={route.skip}
        />
        <IconButton icon={X} label={t("route.clear")} onClick={route.clear} />
      </div>
    </>
  );
}

function CompletedContent({ route }) {
  const { t } = useTranslation();

  return (
    <div className="flex flex-col gap-1">
      <TextButton
        icon={Repeat}
        label={t("route.restart")}
        onClick={route.restart}
      />
      <TextButton
        icon={Trash}
        label={t("common.delete")}
        onClick={route.clear}
      />
    </div>
  );
}

// takes the place of its own button, only one route exists at a time
function RoutePanel({ route, mapName }) {
  const { t } = useTranslation();
  const { draft, isCreating, isDrawn, total, reached } = route;
  const isComplete =
    route.isDrawnComplete || (!isCreating && total > 0 && reached >= total);

  const title = () => {
    if (draft?.mode === "stops") {
      return `${t("route.title")}: ${draft.stops.length}`;
    }
    if (isCreating) return t("route.title");
    if (isComplete) return t("route.complete");
    if (isDrawn) {
      const { done, milestones } = route;
      return done && done < milestones.length
        ? t("route.stop", { number: done + 1, total: milestones.length })
        : t("route.title");
    }
    return t("route.stop", { number: reached + 1, total });
  };

  const content = () => {
    if (isCreating) return <CreationContent route={route} />;
    if (isComplete) return <CompletedContent route={route} />;
    if (isDrawn) return <DrawnContent route={route} />;
    return <FollowingContent route={route} mapName={mapName} />;
  };

  return (
    <AnimatedHeight>
      {!isCreating && !isDrawn && total === 0 ? (
        <ActionButton
          icon={Route}
          iconClass={actionIconClasses.pulse}
          label={t("route.create")}
          onClick={route.start}
        />
      ) : (
        <div className={S.box}>
          <span className={S.title}>
            <Route size={14} className="shrink-0" /> {title()}
          </span>
          {content()}
        </div>
      )}
    </AnimatedHeight>
  );
}

export default RoutePanel;

const S = {
  box: "flex flex-col gap-1 px-4 py-2 w-44 bg-black/68 border border-emerald-900/60 text-emerald-500 font-mono",
  title:
    "flex items-center gap-3 text-[11px] font-bold tracking-[0.2em] uppercase",
  hint: "text-[9px] text-emerald-500/50",
  stopName: "truncate text-[10px] font-bold uppercase",
  mode: "flex flex-1 items-center justify-center gap-1 py-1 border border-emerald-900/60 text-[9px] font-bold uppercase cursor-pointer transition-all duration-200 hover:bg-emerald-900/40",
  activeMode: "bg-emerald-500 text-black hover:bg-emerald-500",
  textBtn:
    "flex flex-1 items-center justify-center gap-1 py-1 border border-emerald-900/60 text-[10px] font-bold tracking-[0.1em] uppercase cursor-pointer transition-all duration-200 hover:bg-emerald-500 hover:text-black disabled:opacity-20 disabled:pointer-events-none",
  iconBtn:
    "flex items-center justify-center bg-emerald-900/20 border border-emerald-900/40 px-2 py-1 cursor-pointer transition-all hover:bg-emerald-900/40 disabled:opacity-20 disabled:pointer-events-none",
};
