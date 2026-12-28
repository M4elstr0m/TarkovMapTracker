import { Sun, Moon } from "lucide-react";
import { useTranslation } from "react-i18next";

const DAY_START_HOUR = 6;
const DAY_END_HOUR = 20;

function TimeDisplay({ time }) {
  const { t } = useTranslation();

  if (!time) return null;

  const hour = parseInt(time.split(":")[0], 10);
  const Icon = hour >= DAY_START_HOUR && hour < DAY_END_HOUR ? Sun : Moon;

  return (
    <div data-hud className={S.wrapper}>
      <div className={S.box}>
        <div className={S.header}>
          <Icon size={12} className={S.icon} />
          <div className={S.label}>{t("map.localTime")}</div>
        </div>
        <p className={S.value}>{time}</p>
      </div>
    </div>
  );
}

export default TimeDisplay;

const S = {
  wrapper:
    "fixed top-8 left-1/2 -translate-x-1/2 w-min z-50 pointer-events-none select-none",
  box: "flex flex-col items-center justify-center bg-black/68 border border-emerald-900/60 px-6 py-1 pointer-events-auto min-w-[120px] select-none",
  header: "flex items-center gap-2 animate-pulse select-none",
  label: "text-[8px] text-emerald-600 tracking-tighter uppercase font-bold",
  icon: "text-emerald-500/40",
  value: "text-emerald-400 font-mono text-sm tracking-widest",
};
