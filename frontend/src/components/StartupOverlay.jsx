import {
  InstallUpdate,
  OpenGitHubInBrowser,
  OpenURL,
  ShutdownApp,
} from "@bindings/client/app";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import { useModalTransition } from "@/hooks/useModalTransition";
import ModalFrame from "@components/common/ModalFrame";
import Markdown from "react-markdown";

function StartupOverlay({ versionInfo, onClose }) {
  const { t } = useTranslation();
  const { isVisible, close } = useModalTransition(onClose);
  const [status, setStatus] = useState("idle");

  if (!versionInfo || versionInfo.is_latest) return null;

  const isUpdating = status === "updating";
  const hasFailed = status === "failed";
  const canUpdate = versionInfo.can_update && !hasFailed;

  // the app restarts by itself when this succeeds
  const install = async () => {
    setStatus("updating");
    try {
      await InstallUpdate();
    } catch {
      setStatus("failed");
    }
  };

  const visit = async () => {
    await OpenGitHubInBrowser();
    ShutdownApp();
  };

  return (
    <ModalFrame isVisible={isVisible} widthClass="max-w-lg">
      <div className={S.layout.header}>
        <span className={S.text.statusStamp}>{t("startup.statusStamp")}</span>
        <h2 className={S.text.title}>
          {versionInfo.current_tag} <span className="opacity-30">→</span>{" "}
          {versionInfo.latest_tag}
        </h2>
      </div>

      <p className={hasFailed ? S.text.failure : S.text.description}>
        {t(hasFailed ? "startup.updateFailed" : "startup.description")}
      </p>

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
        {canUpdate && (
          <button
            onClick={install}
            disabled={isUpdating}
            className={S.decor.buttonPrimary}
          >
            {t(isUpdating ? "startup.updating" : "startup.update")}
          </button>
        )}
        <button
          onClick={visit}
          disabled={isUpdating}
          className={canUpdate ? S.decor.buttonOutline : S.decor.buttonPrimary}
        >
          {t("startup.visit")}
        </button>
        <button
          onClick={close}
          disabled={isUpdating}
          className={S.decor.buttonSecondary}
        >
          {t(hasFailed ? "startup.close" : "startup.maybeLater")}
        </button>
      </div>
    </ModalFrame>
  );
}

export default StartupOverlay;

const S = {
  layout: {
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
    failure: "text-xs tracking-wide text-amber-400",
    markdownLink:
      "text-emerald-400 underline hover:no-underline decoration-emerald-800 hover:text-black hover:bg-emerald-400 transition-colors",
    markdownH1: "text-[1rem] font-extrabold text-emerald-300",
    markdownH2: "text-[0.9rem] font-extrabold text-emerald-300",
    markdownH3: "font-extrabold text-emerald-300",
  },
  decor: {
    buttonPrimary:
      "flex-1 bg-emerald-600 hover:bg-emerald-500 text-black font-bold py-2.5 px-6 text-xs tracking-[0.2em] transition-all duration-200 disabled:animate-pulse",
    buttonOutline:
      "flex-1 border border-emerald-500 hover:bg-emerald-500/15 text-emerald-400 font-bold py-2.5 px-6 text-xs tracking-[0.2em] transition-all duration-200 disabled:opacity-40",
    buttonSecondary:
      "flex-1 border border-emerald-900/60 hover:bg-emerald-900/50 text-emerald-600 font-bold py-2.5 px-6 text-xs tracking-[0.2em] transition-all duration-200 disabled:opacity-40",
  },
};
