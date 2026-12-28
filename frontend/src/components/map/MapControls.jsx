import { RotateCcw, Crosshair, MapPinPlus } from "lucide-react";
import { useTranslation } from "react-i18next";
import ActionButton, { actionIconClasses } from "@components/map/ActionButton";

function MapControls({
  onResetView,
  onFindPlayer,
  onAddPin,
  isPlacingPin,
  routeSlot,
  rotation,
  onRotationChange,
  children,
}) {
  const { t } = useTranslation();

  return (
    <div className={S.wrapper}>
      <div data-hud className={S.buttonGroup}>
        <ActionButton
          icon={RotateCcw}
          iconClass={actionIconClasses.spin}
          label={t("common.resetView")}
          onClick={onResetView}
        />
        <ActionButton
          icon={Crosshair}
          iconClass={actionIconClasses.pulse}
          label={t("common.findPlayer")}
          onClick={onFindPlayer}
        />
        <ActionButton
          icon={MapPinPlus}
          iconClass={actionIconClasses.pulse}
          label={t("common.addPin")}
          onClick={onAddPin}
          isActive={isPlacingPin}
        />

        {routeSlot}

        <div className={S.sliderBox}>
          <div className="flex items-center justify-between">
            <span className={S.btnLabel}>{t("common.rotateView")}</span>
            <span className={S.sliderValue}>{rotation}°</span>
          </div>
          <input
            type="range"
            min={0}
            max={360}
            step={1}
            value={rotation}
            onChange={(e) => onRotationChange(Number(e.target.value))}
            onDoubleClick={() => onRotationChange(0)}
            className={S.slider}
          />
        </div>

        {/* Filters is now part of the column at the end */}
        {children}
      </div>
    </div>
  );
}

export default MapControls;

const S = {
  wrapper: "absolute top-4 left-4 z-50 p-6 pointer-events-none select-none",
  buttonGroup: "flex flex-col gap-2 pointer-events-auto select-none",
  sliderBox:
    "flex flex-col gap-1 px-4 py-2 w-44 bg-black/68 border border-emerald-900/60 text-emerald-500 font-mono",
  slider:
    "w-full h-1 accent-emerald-500 cursor-pointer bg-emerald-900/40 appearance-none",
  btnLabel: "text-[11px] font-bold tracking-[0.2em] uppercase",
  sliderValue: "text-[11px] font-bold tracking-[0.1em] text-emerald-400",
};
