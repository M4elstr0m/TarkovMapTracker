import { useState } from "react";
import { useTranslation } from "react-i18next";
import {
  Settings2,
  User,
  Folder,
  Globe,
  Save,
  X,
  Image,
  Terminal,
  ShieldCheck,
  TriangleAlert,
  Crosshair,
  Check,
  Eraser,
} from "lucide-react";
import {
  OpenScreenshotsFolder,
  OpenLogsFolder,
  SaveOptUsername,
  SaveOptScreenshotsPath,
  PushConfig,
  SaveConfig,
  SetClearLogsOnExit,
  SetClearAllDataOnExit,
  ClearLocationHistory,
} from "@bindings/client/app";
import i18n, { SUPPORTED_LOCALES } from "../i18n";
import { cn } from "@/utils/cn";
import { useModalTransition } from "@/hooks/useModalTransition";
import { useSessionState } from "@/hooks/useSessionState";
import ModalFrame from "@components/common/ModalFrame";
import ModalHeader from "@components/common/ModalHeader";
import FieldSection from "@components/common/FieldSection";
import UndoButton from "@components/common/UndoButton";
import { modalStyles } from "@components/common/modalStyles";

const USERNAME_MAX_LENGTH = 20;

const EDITABLE_KEYS = [
  "username",
  "screenshots_path",
  "locale",
  "auto_find_player",
];

const pickEditable = (config) =>
  Object.fromEntries(EDITABLE_KEYS.map((key) => [key, config[key]]));

function ArmedToggle({
  armed,
  onToggle,
  armedLabel,
  label,
  armedClass,
  iconClass,
}) {
  return (
    <button
      onClick={() => onToggle(!armed)}
      className={cn(modalStyles.buttonSecondary, armed && armedClass)}
    >
      <TriangleAlert
        size={12}
        className={cn(
          "mr-2 transition-opacity",
          armed ? ["opacity-100", iconClass] : "opacity-50",
        )}
      />
      {armed ? armedLabel : label}
    </button>
  );
}

function SettingsPanel({ config, setConfig, onClose }) {
  const { t } = useTranslation();
  const [draft, setDraft] = useState(() => pickEditable(config));

  const [isSaved, setIsSaved] = useSessionState("isSaved", true);
  const [clearLogs, setClearLogs] = useSessionState("clearLogs", false);
  const [clearAll, setClearAll] = useSessionState("clearAll", false);

  const [isHistoryCleared, setIsHistoryCleared] = useState(false);

  const { isVisible, close } = useModalTransition(onClose);

  const editDraft = (key, value) => {
    setIsSaved(false);
    setDraft((prev) => ({ ...prev, [key]: value }));
  };

  const revertDraft = (key) =>
    setDraft((prev) => ({ ...prev, [key]: config[key] }));

  const isUnchanged = (key) => draft[key] === config[key];

  const handleChangeUsername = (e) => {
    // const cleanedValue = rawValue.replace(/[\s\\]/g, "").slice(0, maxLength);
    editDraft("username", e.target.value.slice(0, USERNAME_MAX_LENGTH));
  };

  const handleClearHistory = async () => {
    await ClearLocationHistory();
    setIsHistoryCleared(true);
  };

  const handleSave = () => {
    setIsSaved(true);

    const changedKeys = EDITABLE_KEYS.filter((key) => !isUnchanged(key));
    const hasChanged = (key) => changedKeys.includes(key);

    if (hasChanged("locale") || hasChanged("auto_find_player")) {
      PushConfig({ ...config, ...draft });
    }

    if (hasChanged("username")) {
      SaveOptUsername(draft.username);
    }
    if (hasChanged("screenshots_path")) {
      SaveOptScreenshotsPath(draft.screenshots_path);
    }

    if (changedKeys.length > 0) {
      setConfig((prev) => ({ ...prev, ...draft }));
    }

    if (hasChanged("locale")) {
      i18n.changeLanguage(draft.locale);
    }

    SaveConfig();
  };

  return (
    <ModalFrame isVisible={isVisible}>
      <ModalHeader
        icon={Settings2}
        stamp={t("settings.statusStamp")}
        title={t("settings.title")}
      />

      <div className={cn(modalStyles.contentBody, "gap-4")}>
        {/* Username & Language Section */}
        <div className="grid grid-cols-2 gap-3">
          <FieldSection icon={User} label={t("settings.username")}>
            <div className="flex gap-2">
              <input
                type="text"
                value={draft.username}
                onChange={handleChangeUsername}
                className={cn(modalStyles.input, "min-w-0")}
              />
              <UndoButton
                onClick={() => revertDraft("username")}
                disabled={isUnchanged("username")}
              />
            </div>
          </FieldSection>

          <FieldSection icon={Globe} label={t("settings.language")}>
            <div className="flex gap-2">
              <select
                value={draft.locale}
                onChange={(e) => editDraft("locale", e.target.value)}
                className={cn(modalStyles.input, "min-w-0")}
              >
                {SUPPORTED_LOCALES.map((locale) => (
                  <option key={locale} value={locale}>
                    {t(`languages.${locale}`)}
                  </option>
                ))}
              </select>
              <UndoButton
                onClick={() => revertDraft("locale")}
                disabled={isUnchanged("locale")}
              />
            </div>
          </FieldSection>
        </div>

        {/* Path Section */}
        <FieldSection icon={Folder} label={t("settings.screenshotsDirectory")}>
          <div className="flex gap-2">
            <input
              type="text"
              value={draft.screenshots_path}
              onChange={(e) => editDraft("screenshots_path", e.target.value)}
              className={modalStyles.input}
            />
            <UndoButton
              onClick={() => revertDraft("screenshots_path")}
              disabled={isUnchanged("screenshots_path")}
            />
          </div>
        </FieldSection>

        {/* Map Behavior Section */}
        <FieldSection icon={Crosshair} label={t("settings.mapBehavior")}>
          <div className="grid grid-cols-2 gap-3">
            <button
              onClick={() =>
                editDraft("auto_find_player", !draft.auto_find_player)
              }
              className={cn(
                modalStyles.buttonSecondary,
                draft.auto_find_player &&
                  "border-emerald-500/60 bg-emerald-900/30 text-emerald-400",
              )}
            >
              <Crosshair
                size={12}
                className={cn(
                  "mr-2 shrink-0 transition-opacity",
                  draft.auto_find_player ? "opacity-100" : "opacity-50",
                )}
              />
              {t("settings.autoFindPlayer")}
            </button>
            <button
              onClick={handleClearHistory}
              className={modalStyles.buttonSecondary}
              disabled={isHistoryCleared}
            >
              {isHistoryCleared ? (
                <Check size={12} className="mr-2 shrink-0" />
              ) : (
                <Eraser size={12} className="mr-2 shrink-0 opacity-50" />
              )}
              {isHistoryCleared
                ? t("settings.historyCleared")
                : t("settings.clearHistory")}
            </button>
          </div>
        </FieldSection>

        {/* Quick Access Folders */}
        <div className="grid grid-cols-2 gap-3 mt-2">
          <button
            onClick={() => OpenLogsFolder()}
            className={modalStyles.buttonSecondary}
          >
            <Terminal size={12} className="mr-2 opacity-50" />{" "}
            {t("settings.logsFolder")}
          </button>
          <button
            onClick={() => OpenScreenshotsFolder()}
            className={modalStyles.buttonSecondary}
          >
            <Image size={12} className="mr-2 opacity-50" />{" "}
            {t("settings.screenshotsFolder")}
          </button>
          <ArmedToggle
            armed={clearLogs}
            onToggle={async (next) => {
              await SetClearLogsOnExit(next);
              setClearLogs(next);
            }}
            label={t("settings.clearLogsOnExit")}
            armedLabel={t("settings.clearLogsArmed")}
            armedClass="border-amber-700/60 bg-amber-900/20 text-amber-500 hover:bg-amber-900/40"
            iconClass="text-amber-500"
          />
          <ArmedToggle
            armed={clearAll}
            onToggle={async (next) => {
              await SetClearAllDataOnExit(next);
              setClearAll(next);
            }}
            label={t("settings.clearPreferences")}
            armedLabel={t("settings.clearAllArmed")}
            armedClass="border-red-700/60 bg-red-900/20 text-red-500 hover:bg-red-900/40"
            iconClass="text-red-500"
          />
        </div>
      </div>

      <div className={cn(modalStyles.controlsGroup, "pt-4")}>
        <button
          onClick={handleSave}
          className={modalStyles.buttonPrimary}
          disabled={isSaved}
        >
          {isSaved ? (
            <ShieldCheck size={14} className="mr-2" />
          ) : (
            <Save size={14} className="mr-2" />
          )}
          {isSaved ? t("settings.saved") : t("settings.saveConfig")}
        </button>
        <button onClick={close} className={modalStyles.buttonGhost}>
          <X size={14} className="mr-2" /> {t("common.close")}
        </button>
      </div>
    </ModalFrame>
  );
}

export default SettingsPanel;
