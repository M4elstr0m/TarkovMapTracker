import { useEffect, useState } from "react";
import { useTranslation } from "react-i18next";
import { GetMapsObjects, ChangeMap } from "@bindings/client/app";

function MapSelector() {
  const { t } = useTranslation();
  const [mapObjects, setMapObjects] = useState(null);
  const [isOpen, setIsOpen] = useState(false);

  useEffect(() => {
    GetMapsObjects()
      .then(setMapObjects)
      .catch((err) => console.error("Map fetch error:", err));
  }, []);

  if (!mapObjects) return null;

  const sortedMaps = [...mapObjects].sort((a, b) =>
    a.name.localeCompare(b.name),
  );

  const selectMap = (mapName) => {
    ChangeMap(mapName);
    setIsOpen(false);
  };

  return (
    <div className={S.container}>
      <label className={S.label}>{t("footer.appName")}</label>

      {/* Display for the currently selected map */}
      <button onClick={() => setIsOpen(!isOpen)} className={S.selectField}>
        {t("footer.selectMap")}
        <span className="absolute right-3 opacity-30 text-[10px]">▼</span>
      </button>

      {/* The Custom Options List */}
      {isOpen && (
        <div className={S.dropdownList}>
          {sortedMaps.map(({ name, display_name }) => (
            <div key={name} className={S.option} onClick={() => selectMap(name)}>
              {t(`mapNames.${name}`, { defaultValue: display_name })}
            </div>
          ))}
        </div>
      )}
    </div>
  );
}

export default MapSelector;

const S = {
  // Custom Dropdown Layout
  container: "relative flex flex-col w-48 select-none",
  dropdownList:
    "absolute bottom-full mb-1 w-full bg-[#0a0a0a] border border-emerald-900/60 z-[10001] shadow-[0_-10px_30px_rgba(0,0,0,0.5)] animate-[flicker_0.2s_ease-in-out] select-none",
  // The "Trigger" box for the dropdown
  selectField:
    "relative text-left appearance-none bg-black text-emerald-500 border border-emerald-900/60 px-4 py-2 pr-10 rounded-none outline-none font-mono text-xs tracking-widest focus:border-emerald-600 transition-all cursor-pointer duration-200 hover:bg-emerald-500 hover:text-black",
  // THE FIX: Fully themed hover colors
  option:
    "px-4 py-2 font-mono text-[11px] tracking-widest cursor-pointer text-emerald-500 bg-transparent hover:bg-emerald-500 hover:text-black transition-colors duration-150 border-b border-emerald-900/10 last:border-0 uppercase",
  label:
    "text-[9px] text-emerald-800 tracking-tighter uppercase font-bold mb-1 ml-1",
};
