import {
  OpenGitHubInBrowser,
  OpenURL,
  ShutdownApp,
} from "@bindings/client/app";
import { useState, useEffect } from "react";
import { useTranslation } from "react-i18next";
import Markdown from "react-markdown";

function StartupOverlay({ versionInfo, setOverlayVisibility }) {
  const { t } = useTranslation();
  const [isEntering, setIsEntering] = useState(false);
  const [isClosing, setIsClosing] = useState(false);

  // Opening animation on mount
  useEffect(() => {
    const timer = setTimeout(() => setIsEntering(true), 50);
    return () => clearTimeout(timer);
  }, []);

  // Handle the closing sequence
  const handleClose = () => {
    setIsClosing(true);
    // Wait for the 500ms transition (defined in S.layout.container) to finish
    setTimeout(() => {
      setOverlayVisibility(false);
    }, 500);
  };

  if (!versionInfo || versionInfo.is_latest) return null;

  return (
    <div
      className={`
            ${S.layout.wrapper} 
            ${isEntering && !isClosing ? "opacity-100" : "opacity-0"}
        `}
    >
      {/* Background Visuals */}
      <div className={S.effects.scanline} />
      <div className={S.effects.grid} />

      <div
        className={`
                ${S.layout.container} 
                ${isEntering && !isClosing ? S.variants.containerOpen : S.variants.containerHidden}
            `}
      >
        <div className={S.decor.cornerTL} />
        <div className={S.decor.cornerBR} />
        <div className={S.decor.cornerTR} />
        <div className={S.decor.cornerBL} />

        <div className={S.layout.header}>
          <span className={S.text.statusStamp}>
            {t("startup.statusStamp")}
          </span>
          <h2 className={S.text.title}>
            {versionInfo.current_tag} <span className="opacity-30">→</span>{" "}
            {versionInfo.latest_tag}
          </h2>
        </div>

        <p className={S.text.description}>{t("startup.description")}</p>

        <div className={S.layout.contentBody}>
          <div className={`${S.layout.scrollArea} markdown-body`}>
            <Markdown
              components={{
                // red linting is due to the a tag for some reasons
                a: ({ node, href, ...props }) => (
                  <a
                    {...props}
                    href={href}
                    className={S.text.markdownLink}
                    onClick={(e) => {
                      e.preventDefault();
                      OpenURL(href);
                    }}
                    target="_blank"
                    rel="noopener noreferrer"
                  />
                ),
                h1: ({ node, ...props }) => (
                  <h1 {...props} className={S.text.markdownH1} />
                ),
                h2: ({ node, ...props }) => (
                  <h2 {...props} className={S.text.markdownH2} />
                ),
                h3: ({ node, ...props }) => (
                  <h3 {...props} className={S.text.markdownH3} />
                ),
              }}
            >
              {versionInfo.body}
            </Markdown>
          </div>
        </div>

        <div className={S.layout.controlsGroup}>
          <button
            onClick={async () => {
              await OpenGitHubInBrowser();
              ShutdownApp();
            }}
            className={S.decor.buttonPrimary}
          >
            {t("startup.update")}
          </button>
          <button onClick={handleClose} className={S.decor.buttonSecondary}>
            {t("startup.maybeLater")}
          </button>
        </div>
      </div>

      <style jsx>{scrollbarStyles}</style>
    </div>
  );
}

export default StartupOverlay;

const S = {
  layout: {
    wrapper:
      "fixed inset-0 z-[2000] flex items-center justify-center bg-black/60 font-mono text-emerald-500 overflow-hidden transition-opacity duration-700 ease-in-out",
    container:
      "relative w-full max-w-lg p-8 bg-black/80 backdrop-blur-md border border-emerald-900/40 shadow-2xl flex flex-col gap-6 transition-all duration-500 ease-in-out",
    header: "flex flex-col gap-1 border-b border-emerald-900/20 pb-4",
    contentBody:
      "flex flex-col gap-4 p-1 border-b border-emerald-700 bg-emerald-400/15",
    scrollArea:
      "h-48 overflow-y-auto pr-2 text-[11px] leading-relaxed opacity-80 border-t border-emerald-900/10 pt-4",
    controlsGroup: "flex flex-col sm:flex-row gap-3 pt-4",
  },
  text: {
    statusStamp: "text-[10px] tracking-[0.4em] text-emerald-800 animate-pulse",
    title: "text-2xl font-bold tracking-tighter text-emerald-400",
    description: "text-xs tracking-wide opacity-70",
    markdownLink:
      "text-emerald-400 underline hover:no-underline decoration-emerald-800 hover:text-black hover:bg-emerald-400 transition-colors",
    markdownH1: "text-[1rem] font-extrabold text-emerald-300",
    markdownH2: "text-[0.9rem] font-extrabold text-emerald-300",
    markdownH3: "font-extrabold text-emerald-300",
  },
  decor: {
    cornerTL:
      "absolute -top-0.5 -left-0.5 w-8 h-8 border-t-2 border-l-2 border-emerald-500",
    cornerBR:
      "absolute -bottom-0.5 -right-0.5 w-8 h-8 border-b-2 border-r-2 border-emerald-500",
    cornerTR:
      "absolute -top-0.5 -right-0.5 w-2 h-2 border-t-2 border-r-2 border-emerald-900/50",
    cornerBL:
      "absolute -bottom-0.5 -left-0.5 w-2 h-2 border-b-2 border-l-2 border-emerald-900/50",
    buttonPrimary:
      "flex-1 bg-emerald-600 hover:bg-emerald-500 text-black font-bold py-2.5 px-6 text-xs tracking-[0.2em] transition-all duration-200",
    buttonSecondary:
      "flex-1 border border-emerald-900/60 hover:bg-emerald-900/50 text-emerald-600 font-bold py-2.5 px-6 text-xs tracking-[0.2em] transition-all duration-200",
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

const scrollbarStyles = `
    .markdown-body::-webkit-scrollbar { width: 4px; }
    .markdown-body::-webkit-scrollbar-track { background: rgba(6, 78, 59, 0.05); }
    .markdown-body::-webkit-scrollbar-thumb { background: #064e3b; }
    .markdown-body::-webkit-scrollbar-thumb:hover { background: #10b981; }
    .markdown-body p { margin-bottom: 0.75rem; }
    .markdown-body ul { margin-left: 1rem; margin-bottom: 0.75rem; list-style-type: disc; }
    .markdown-body li { margin-bottom: 0.25rem; }
`;
