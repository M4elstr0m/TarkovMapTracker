import { RotateCcw, Crosshair, MapPinPlus } from "lucide-react";
import { useTranslation } from "react-i18next";
import { cn } from "@/utils/cn";

function ActionButton({ icon: Icon, iconClass, label, onClick }) {
  return (
    <button onClick={onClick} className={S.actionBtn}>
      <Icon size={14} className={cn(S.iconSpacing, iconClass)} />
      <span className={S.btnLabel}>{label}</span>
    </button>
  );
}

function MapControls({
  onResetView,
  onFindPlayer,
  onAddPin,
  rotation,
  onRotationChange,
  children,
}) {
  const { t } = useTranslation();

  return (
    <div className={S.wrapper}>
      <div className={S.buttonGroup}>
        <ActionButton
          icon={RotateCcw}
          iconClass={S.spin}
          label={t("common.resetView")}
          onClick={onResetView}
        />
        <ActionButton
          icon={Crosshair}
          iconClass={S.pulse}
          label={t("common.findPlayer")}
          onClick={onFindPlayer}
        />
        <ActionButton
          icon={MapPinPlus}
          iconClass={S.pulse}
          label={t("common.addPin")}
          onClick={onAddPin}
        />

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
  actionBtn:
    "group flex items-center justify-start gap-3 px-4 py-2 w-44 bg-black/60 border border-emerald-900/60 text-emerald-500 transition-all duration-200 hover:bg-emerald-500 hover:text-black font-mono cursor-pointer active:scale-95",
  sliderBox:
    "flex flex-col gap-1 px-4 py-2 w-44 bg-black/60 border border-emerald-900/60 text-emerald-500 font-mono",
  slider:
    "w-full h-1 accent-emerald-500 cursor-pointer bg-emerald-900/40 appearance-none",
  btnLabel: "text-[11px] font-bold tracking-[0.2em] uppercase",
  sliderValue: "text-[11px] font-bold tracking-[0.1em] text-emerald-400",
  spin: "shrink-0 transition-transform duration-500 ease-in-out group-hover:rotate-[-180deg]",
  pulse:
    "shrink-0 transition-all duration-300 group-hover:scale-125 group-hover:brightness-125",
  iconSpacing: "opacity-80 group-hover:opacity-100",
};
