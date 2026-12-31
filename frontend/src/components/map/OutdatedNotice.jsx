import { useTranslation } from "react-i18next";

function OutdatedNotice({ isElsewhere }) {
  const { t } = useTranslation();

  return (
    <div className={S.wrapper} role="status">
      <span className={S.title}>
        <span className={S.dot} /> {t("map.outdated")}
      </span>
      <span className={S.hint}>
        {t(isElsewhere ? "map.outdatedMap" : "map.outdatedRaid")}
      </span>
    </div>
  );
}

export default OutdatedNotice;

const S = {
  wrapper:
    "pointer-events-none fixed left-1/2 top-24 z-50 flex -translate-x-1/2 flex-col items-center gap-0.5 whitespace-nowrap border border-red-700/60 bg-black/68 px-5 py-1 font-mono uppercase select-none",
  title:
    "flex items-center gap-2 text-[10px] font-bold tracking-[0.3em] text-red-500",
  hint: "text-[9px] tracking-widest text-red-400",
  dot: "size-1.5 animate-pulse rounded-full bg-red-500",
};
