import {
  Check,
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

function CreationContent({ route }) {
  const { t } = useTranslation();
  const isEmpty = route.draft.length === 0;

  return (
    <>
      <span className={S.hint}>{t("route.hint")}</span>
      <div className="flex gap-1">
        <TextButton
          icon={Check}
          label={t("route.done")}
          onClick={route.finish}
          disabled={isEmpty}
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
  const { draft, isCreating, total, reached } = route;
  const isComplete = !isCreating && total > 0 && reached >= total;

  const title = () => {
    if (isCreating) return `${t("route.title")}: ${draft.length}`;
    if (isComplete) return t("route.complete");
    return t("route.stop", { number: reached + 1, total });
  };

  const content = () => {
    if (isCreating) return <CreationContent route={route} />;
    if (isComplete) return <CompletedContent route={route} />;
    return <FollowingContent route={route} mapName={mapName} />;
  };

  return (
    <AnimatedHeight>
      {!isCreating && total === 0 ? (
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
  textBtn:
    "flex flex-1 items-center justify-center gap-1 py-1 border border-emerald-900/60 text-[10px] font-bold tracking-[0.1em] uppercase cursor-pointer transition-all duration-200 hover:bg-emerald-500 hover:text-black disabled:opacity-20 disabled:pointer-events-none",
  iconBtn:
    "flex items-center justify-center bg-emerald-900/20 border border-emerald-900/40 px-2 py-1 cursor-pointer transition-all hover:bg-emerald-900/40 disabled:opacity-20 disabled:pointer-events-none",
};
