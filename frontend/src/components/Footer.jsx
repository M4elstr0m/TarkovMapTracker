import { useState } from "react";
import { useTranslation } from "react-i18next";
import { Settings } from "lucide-react";
import { OpenGitHubInBrowser } from "@bindings/client/app";
import SettingsPanel from "@components/SettingsPanel";
import PopupLayer from "@components/common/PopupLayer";
import GitHubIcon from "@components/footer/GitHubIcon";
import MapSelector from "@components/footer/MapSelector";

function Footer({ config, setConfig }) {
  const { t } = useTranslation();
  const [showSettingsOverlay, setShowSettingsOverlay] = useState(false);

  return (
    <>
      {/* 1. THE POPUP */}
      {showSettingsOverlay && (
        <PopupLayer>
          <SettingsPanel
            config={config}
            setConfig={setConfig}
            onClose={() => setShowSettingsOverlay(false)}
          />
        </PopupLayer>
      )}

      {/* 2. THE FOOTER HUD */}
      <div className={S.layout.footerWrapper}>
        <span className={S.text.statusStamp}>
          {t("footer.by")} <span className="text-emerald-500/50">M4ELSTR0M</span>
        </span>

        {/* Main HUD bar */}
        <div data-hud className={S.layout.controlsGroup}>
          <MapSelector />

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
            <GitHubIcon className={S.effects.iconPop} />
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
    footerWrapper:
      "fixed bottom-0 left-0 w-full flex flex-col items-center justify-center pb-6 pointer-events-none z-990 select-none",
    controlsGroup:
      "flex items-center gap-4 pointer-events-auto bg-[#0a0a0a]/96 p-2 border border-emerald-900/40 shadow-2xl select-none",
  },
  decor: {
    button:
      "group flex items-center justify-center bg-emerald-900/10 hover:bg-emerald-500 text-emerald-500 hover:text-black border border-emerald-900/60 p-2.5 transition-all duration-200 cursor-pointer",
  },
  text: {
    statusStamp:
      "text-emerald-500/30 font-mono text-[10px] tracking-[0.4em] uppercase mb-1 animate-pulse",
  },
  effects: {
    // Perfectly centered spin
    gearRotate:
      "block origin-center transition-transform duration-500 ease-in-out group-hover:rotate-180",
    iconPop:
      "transition-all duration-300 ease-out group-hover:scale-120 group-hover:drop-shadow-[0_0_8px_rgba(16,185,129,0.5)]",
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
