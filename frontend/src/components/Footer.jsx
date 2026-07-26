import { useEffect, useState } from "react";
import { useTranslation } from "react-i18next";
import SettingsPanel from "@components/SettingsPanel";
import {
  GetMapsObjects,
  ChangeMap,
  OpenGitHubInBrowser,
} from "@bindings/client/app";
import { Settings } from "lucide-react";

function Footer({ config, setConfig }) {
  const { t } = useTranslation();
  const [mapObjects, setMapObjects] = useState(null);
  const [showSettingsOverlay, setShowSettingsOverlay] = useState(false);
  const [isOpen, setIsOpen] = useState(false);

  useEffect(() => {
    GetMapsObjects()
      .then(setMapObjects)
      .catch((err) => console.error("Map fetch error:", err));
  }, []);

  return (
    <>
      {/* 1. THE POPUP */}
      {showSettingsOverlay && (
        <div className={S.layout.popupWrapper}>
          <SettingsPanel
            config={config}
            setConfig={setConfig}
            setOverlayVisibility={setShowSettingsOverlay}
          />
        </div>
      )}

      {/* 2. THE FOOTER HUD */}
      <div className={S.layout.footerWrapper}>
        <span className={S.text.statusStamp}>
          {t("footer.by")} <span className="text-emerald-500/50">M4ELSTR0M</span>
        </span>

        <div className={S.layout.controlsGroup}>
          {!mapObjects ? null : (
            <div className={S.layout.selectContainer}>
              <label className={S.text.selectLabel}>{t("footer.appName")}</label>

              {/* Display for the currently selected map */}
              <button
                onClick={() => setIsOpen(!isOpen)}
                className={S.decor.selectField}
              >
                {t("footer.selectMap")}
                <span className="absolute right-3 opacity-30 text-[10px]">
                  ▼
                </span>
              </button>

              {/* The Custom Options List */}
              {isOpen && (
                <div className={S.layout.customDropdownList}>
                  {[...mapObjects]
                    .sort((a, b) => a.name.localeCompare(b.name))
                    .map((mapobj) => (
                      <div
                        key={mapobj.name}
                        className={S.decor.customOption}
                        onClick={() => {
                          ChangeMap(mapobj.name);
                          setIsOpen(false);
                        }}
                      >
                        {t(`mapNames.${mapobj.name}`, {
                          defaultValue: mapobj.display_name,
                        })}
                      </div>
                    ))}
                </div>
              )}
            </div>
          )}

          <button
            onClick={() => setShowSettingsOverlay(!showSettingsOverlay)}
            className={S.decor.button}
          >
            <Settings size={18} className={S.effects.gearRotate} />
          </button>

          <button
            onClick={() => OpenGitHubInBrowser()}
            className={S.decor.button}
          >
            <svg
              role="img"
              viewBox="0 0 24 24"
              xmlns="http://www.w3.org/2000/svg"
              fill="currentColor" /* This allows the icon to change color on hover */
              width="18"
              height="18"
              className={S.effects.iconPop}
            >
              <title>GitHub</title>
              <path d="M12 .297c-6.63 0-12 5.373-12 12 0 5.303 3.438 9.8 8.205 11.385.6.113.82-.258.82-.577 0-.285-.01-1.04-.015-2.04-3.338.724-4.042-1.61-4.042-1.61C4.422 18.07 3.633 17.7 3.633 17.7c-1.087-.744.084-.729.084-.729 1.205.084 1.838 1.236 1.838 1.236 1.07 1.835 2.809 1.305 3.495.998.108-.776.417-1.305.76-1.605-2.665-.3-5.466-1.332-5.466-5.93 0-1.31.465-2.38 1.235-3.22-.135-.303-.54-1.523.105-3.176 0 0 1.005-.322 3.3 1.23.96-.267 1.98-.399 3-.405 1.02.006 2.04.138 3 .405 2.28-1.552 3.285-1.23 3.285-1.23.645 1.653.24 2.873.12 3.176.765.84 1.23 1.91 1.23 3.22 0 4.61-2.805 5.625-5.475 5.92.42.36.81 1.096.81 2.22 0 1.606-.015 2.896-.015 3.286 0 .315.21.69.825.57C20.565 22.092 24 17.592 24 12.297c0-6.627-5.373-12-12-12" />
            </svg>
          </button>
        </div>
      </div>
    </>
  );
}

export default Footer;

const S = {
  layout: {
    // High-level wrappers
    popupWrapper:
      "fixed inset-0 z-1000 flex items-center justify-center backdrop-blur-md bg-emerald-950/10 pointer-events-auto",
    footerWrapper:
      "fixed bottom-0 left-0 w-full flex flex-col items-center justify-center pb-6 pointer-events-none z-990 select-none",

    // Main HUD bar
    controlsGroup:
      "flex items-center gap-4 pointer-events-auto bg-[#0a0a0a]/90 p-2 border border-emerald-900/40 shadow-2xl select-none",

    // Custom Dropdown Layout
    selectContainer: "relative flex flex-col w-48 select-none",
    customDropdownList: `
            absolute bottom-full mb-1 w-full 
            bg-[#0a0a0a] border border-emerald-900/60 
            z-[10001] shadow-[0_-10px_30px_rgba(0,0,0,0.5)]
            animate-[flicker_0.2s_ease-in-out]
            select-none
        `,
  },
  decor: {
    // The "Trigger" box for the dropdown
    selectField: `
            relative text-left appearance-none bg-black text-emerald-500 border border-emerald-900/60 
            px-4 py-2 pr-10 rounded-none outline-none font-mono text-xs tracking-widest
            focus:border-emerald-600 transition-all cursor-pointer duration-200 hover:bg-emerald-500 hover:text-black
        `,
    // THE FIX: Fully themed hover colors
    customOption: `
            px-4 py-2 font-mono text-[11px] tracking-widest cursor-pointer
            text-emerald-500 bg-transparent
            hover:bg-emerald-500 hover:text-black 
            transition-colors duration-150 border-b border-emerald-900/10 last:border-0 uppercase
        `,
    button: `
            group flex items-center justify-center bg-emerald-900/10 hover:bg-emerald-500 
            text-emerald-500 hover:text-black border border-emerald-900/60 
            p-2.5 transition-all duration-200 cursor-pointer
        `,
  },
  text: {
    statusStamp:
      "text-emerald-500/30 font-mono text-[10px] tracking-[0.4em] uppercase mb-1 animate-pulse",
    selectLabel:
      "text-[9px] text-emerald-800 tracking-tighter uppercase font-bold mb-1 ml-1",
  },
  effects: {
    // Perfectly centered spin
    gearRotate:
      "block origin-center transition-transform duration-500 ease-in-out group-hover:rotate-180",
    iconPop: `
        transition-all duration-300 ease-out 
        group-hover:scale-120 
        group-hover:drop-shadow-[0_0_8px_rgba(16,185,129,0.5)]`,
  },
};

// Optional: Add this to your <style jsx> block for the dropdown appearing
const keyframes = `
    @keyframes flicker {
        0% { opacity: 0.5; transform: translateY(5px); }
        50% { opacity: 0.8; transform: translateY(-1px); }
        100% { opacity: 1; transform: translateY(0); }
    }
`;
