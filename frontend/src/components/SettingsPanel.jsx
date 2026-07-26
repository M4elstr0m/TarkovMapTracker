import {
  OpenScreenshotsFolder,
  OpenLogsFolder,
  SaveOptUsername,
  SaveOptScreenshotsPath,
  SaveConfig,
  SetClearLogsOnExit,
  SetClearAllDataOnExit,
} from "@bindings/client/app";
import { useState, useEffect } from "react";
import {
  Settings2,
  User,
  Folder,
  Undo2,
  Save,
  X,
  Image,
  Terminal,
  ShieldCheck,
  TriangleAlert,
} from "lucide-react";
import { clsx } from "clsx";
import { twMerge } from "tailwind-merge";

function cn(...inputs) {
  return twMerge(clsx(inputs));
}

const getSessionValue = (key, defaultValue) => {
  // Check if we're in a browser environment
  if (typeof window === "undefined") return defaultValue;

  const saved = sessionStorage.getItem(key);
  return saved !== null ? JSON.parse(saved) : defaultValue;
};

function SettingsPanel({ config, setConfig, setOverlayVisibility }) {
  const [OptUsername, setOptUsername] = useState(config["username"]);
  const [OptScreenshotsPath, setOptScreenshotsPath] = useState(
    config["screenshots_path"],
  );

  const [IsSaved, setIsSaved] = useState(() =>
    getSessionValue("isSaved", true),
  );
  const [clearLogs, setClearLogs] = useState(() =>
    getSessionValue("clearLogs", false),
  );
  const [clearAll, setClearAll] = useState(() =>
    getSessionValue("clearAll", false),
  );

  // Animation states
  const [isEntering, setIsEntering] = useState(false);
  const [isClosing, setIsClosing] = useState(false);

  useEffect(() => {
    sessionStorage.setItem("isSaved", JSON.stringify(IsSaved));
  }, [IsSaved]);

  useEffect(() => {
    sessionStorage.setItem("clearLogs", JSON.stringify(clearLogs));
  }, [clearLogs]);

  useEffect(() => {
    sessionStorage.setItem("clearAll", JSON.stringify(clearAll));
  }, [clearAll]);

  // Opening animation on mount (Matching Base Logic)
  useEffect(() => {
    const timer = setTimeout(() => setIsEntering(true), 50);
    return () => clearTimeout(timer);
  }, []);

  // Handle the closing sequence (Matching Base Logic)
  const handleClose = () => {
    setIsClosing(true);
    setTimeout(() => {
      setOverlayVisibility(false);
    }, 500);
  };

  const handleChangeOptUsername = (e) => {
    setIsSaved(false);
    const maxLength = 20;
    const rawValue = e.target.value;
    // const cleanedValue = rawValue.replace(/[\s\\]/g, "").slice(0, maxLength);
    const cleanedValue = rawValue.slice(0, maxLength);
    setOptUsername(cleanedValue);
  };

  const handleSave = () => {
    setIsSaved(true);
    if (OptUsername !== config["username"]) {
      SaveOptUsername(OptUsername);
      setConfig((prev) => ({ ...prev, ["username"]: OptUsername }));
    }
    if (OptScreenshotsPath !== config["screenshots_path"]) {
      SaveOptScreenshotsPath(OptScreenshotsPath);
      setConfig((prev) => ({
        ...prev,
        ["screenshots_path"]: OptScreenshotsPath,
      }));
    }
    SaveConfig();
  };

  return (
    <div
      className={`
            ${S.layout.wrapper} 
            ${isEntering && !isClosing ? "opacity-100" : "opacity-0"}
        `}
    >
      {/* Background Visuals - Exact Base Copy */}
      <div className={S.effects.scanline} />
      <div className={S.effects.grid} />

      <div
        className={`
                ${S.layout.container} 
                ${isEntering && !isClosing ? S.variants.containerOpen : S.variants.containerHidden}
            `}
      >
        {/* Decorative Corners - Exact Base Copy */}
        <div className={S.decor.cornerTL} />
        <div className={S.decor.cornerBR} />
        <div className={S.decor.cornerTR} />
        <div className={S.decor.cornerBL} />

        <div className={S.layout.header}>
          <div className="flex items-center gap-2">
            <Settings2 size={14} className="text-emerald-800" />
            <span className={S.text.statusStamp}>SYSTEM CONFIGURATION</span>
          </div>
          <h2 className={S.text.title}>SETTINGS</h2>
        </div>

        <div className={S.layout.contentBody}>
          {/* Username Section */}
          <div className={S.layout.settingGroup}>
            <div className="flex items-center gap-2 mb-1">
              <User size={10} className="text-emerald-900" />
              <h3 className={S.text.label}>Username</h3>
            </div>
            <div className="flex gap-2">
              <input
                type="text"
                value={OptUsername}
                onChange={handleChangeOptUsername}
                className={S.decor.input}
              />
              <button
                className={S.decor.buttonInline}
                onClick={() => setOptUsername(config["username"])}
                disabled={OptUsername === config["username"]}
              >
                <Undo2 size={12} />
              </button>
            </div>
          </div>

          {/* Path Section */}
          <div className={S.layout.settingGroup}>
            <div className="flex items-center gap-2 mb-1">
              <Folder size={10} className="text-emerald-900" />
              <h3 className={S.text.label}>Screenshots Directory</h3>
            </div>
            <div className="flex gap-2">
              <input
                type="text"
                value={OptScreenshotsPath}
                onChange={(e) => {
                  setIsSaved(false);
                  setOptScreenshotsPath(e.target.value);
                }}
                className={S.decor.input}
              />
              <button
                className={S.decor.buttonInline}
                onClick={() =>
                  setOptScreenshotsPath(config["screenshots_path"])
                }
                disabled={OptScreenshotsPath === config["screenshots_path"]}
              >
                <Undo2 size={12} />
              </button>
            </div>
          </div>

          {/* Quick Access Folders */}
          <div className="grid grid-cols-2 gap-3 mt-2">
            <button
              onClick={() => OpenLogsFolder()}
              className={S.decor.buttonSecondary}
            >
              <Terminal size={12} className="mr-2 opacity-50" /> LOGS FOLDER
            </button>
            <button
              onClick={() => OpenScreenshotsFolder()}
              className={S.decor.buttonSecondary}
            >
              <Image size={12} className="mr-2 opacity-50" /> SCREENSHOTS FOLDER
            </button>
            <button
              onClick={async () => {
                const nextState = !clearLogs;
                await SetClearLogsOnExit(nextState);
                setClearLogs(nextState);
              }}
              className={cn(
                S.decor.buttonSecondary,
                clearLogs &&
                  "border-amber-700/60 bg-amber-900/20 text-amber-500 hover:bg-amber-900/40",
              )}
            >
              <TriangleAlert
                size={12}
                className={`mr-2 transition-opacity ${clearLogs ? "opacity-100 text-amber-500" : "opacity-50"}`}
              />
              {clearLogs ? "CLEAR LOGS (ARMED)" : "CLEAR LOGS ON EXIT"}
            </button>
            <button
              onClick={async () => {
                const nextState = !clearAll;
                await SetClearAllDataOnExit(nextState);
                setClearAll(nextState);
              }}
              className={cn(
                S.decor.buttonSecondary,
                clearAll &&
                  "border-red-700/60 bg-red-900/20 text-red-500 hover:bg-red-900/40",
              )}
            >
              <TriangleAlert
                size={12}
                className={`mr-2 transition-opacity ${clearAll ? "opacity-100 text-red-500" : "opacity-50"}`}
              />
              {clearAll ? "CLEAR ALL (ARMED)" : "CLEAR PREFERENCES"}
            </button>
          </div>
        </div>

        <div className={S.layout.controlsGroup}>
          <button
            onClick={handleSave}
            className={S.decor.buttonPrimary}
            disabled={!!IsSaved}
          >
            {IsSaved ? (
              <ShieldCheck size={14} className="mr-2" />
            ) : (
              <Save size={14} className="mr-2" />
            )}
            {IsSaved ? "SAVED" : "SAVE CONFIG"}
          </button>
          <button onClick={handleClose} className={S.decor.buttonGhost}>
            <X size={14} className="mr-2" /> CLOSE
          </button>
        </div>
      </div>
    </div>
  );
}

const S = {
  layout: {
    wrapper:
      "fixed inset-0 z-[2000] flex items-center justify-center bg-black/60 font-mono text-emerald-500 overflow-hidden transition-opacity duration-700 ease-in-out",
    container:
      "relative w-full max-w-md p-8 bg-black/80 backdrop-blur-md border border-emerald-900/40 shadow-2xl flex flex-col gap-6 transition-all duration-500 ease-in-out",
    header: "flex flex-col gap-1 border-b border-emerald-900/20 pb-4",
    contentBody: "flex flex-col gap-6",
    settingGroup: "flex flex-col",
    controlsGroup: "flex flex-col sm:flex-row gap-3 pt-4",
  },
  text: {
    statusStamp:
      "text-[10px] tracking-[0.4em] text-emerald-800 animate-pulse select-none",
    title:
      "text-2xl font-bold tracking-tighter text-emerald-400 uppercase select-none",
    label:
      "text-[10px] uppercase tracking-[0.2em] text-emerald-700 font-bold select-none",
  },
  decor: {
    input:
      "flex-1 bg-black/40 border border-emerald-900/40 px-3 py-2 text-xs text-emerald-400 outline-none focus:border-emerald-500/60 transition-colors placeholder:text-emerald-900",
    cornerTL:
      "absolute -top-0.5 -left-0.5 w-8 h-8 border-t-2 border-l-2 border-emerald-500",
    cornerBR:
      "absolute -bottom-0.5 -right-0.5 w-8 h-8 border-b-2 border-r-2 border-emerald-500",
    cornerTR:
      "absolute -top-0.5 -right-0.5 w-2 h-2 border-t-2 border-r-2 border-emerald-900/50",
    cornerBL:
      "absolute -bottom-0.5 -left-0.5 w-2 h-2 border-b-2 border-l-2 border-emerald-900/50",
    buttonPrimary:
      "flex-1 flex items-center justify-center bg-emerald-600 hover:bg-emerald-500 disabled:bg-emerald-900/40 disabled:text-emerald-800 text-black font-bold py-2.5 px-6 text-xs tracking-[0.2em] transition-all duration-200 select-none",
    buttonSecondary:
      "flex items-center justify-center border border-emerald-900/60 hover:bg-emerald-900/50 text-emerald-600 font-bold py-2 px-4 text-[10px] tracking-[0.1em] transition-all duration-200 select-none",
    buttonInline:
      "flex items-center justify-center bg-emerald-900/20 border border-emerald-900/40 hover:bg-emerald-900/40 disabled:opacity-20 px-3 text-emerald-500 transition-all select-none",
    buttonGhost:
      "flex-1 flex items-center justify-center border border-emerald-900/60 hover:bg-emerald-900/50 text-emerald-600 font-bold py-2.5 px-6 text-xs tracking-[0.2em] transition-all duration-200 select-none",
  },
  effects: {
    scanline:
      "pointer-events-none absolute inset-0 z-50 bg-[linear-gradient(rgba(18,16,16,0)_50%,rgba(0,0,0,0.1)_50%),linear-gradient(90deg,rgba(255,0,0,0.03),rgba(0,255,0,0.01),rgba(0,0,255,0.03))] bg-[length:100%_3px,3px_100%]",
    grid: "absolute inset-0 opacity-10 bg-[linear-gradient(to_right,#064e3b_1px,transparent_1px),linear-gradient(to_bottom,#064e3b_1px,transparent_1px)] bg-[length:40px_40px]",
  },
  variants: {
    containerOpen: "scale-100 opacity-100 blur-none",
    containerHidden: "scale-x-0 scale-y-[0.05] opacity-0 blur-sm",
  },
};

export default SettingsPanel;
