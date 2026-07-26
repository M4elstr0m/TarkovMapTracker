import { useState, useEffect } from "react";
import { useTranslation } from "react-i18next";
import {
  GetCustomPOIInformations,
  AddCustomPOI,
  RemoveCustomPOI,
  ChangeNameCustomPOI,
  ChangeDescriptionCustomPOI,
  ChangeCoordinatesCustomPOI,
  SaveCustomPOIs,
} from "@bindings/client/app";
import {
  MapPin,
  Undo2,
  Save,
  X,
  ShieldCheck,
  TextCursorInput,
  ScrollText,
  Compass,
  Trash,
} from "lucide-react";
import toast from "react-hot-toast";

function PingPanel({ setOverlayVisibility, name, coordinates }) {
  const { t } = useTranslation();
  const isExisting = !!name;

  const [POIObject, setPOIObject] = useState(null);
  const [POIName, setPOIName] = useState(() => t("pingPanel.defaultName"));
  const [POIDescription, setPOIDescription] = useState("");
  const [POICoordinates, setPOICoordinates] = useState([0, 0]);

  const [isSaved, setIsSaved] = useState(true); // only when existing

  // Animation states
  const [isEntering, setIsEntering] = useState(false);
  const [isClosing, setIsClosing] = useState(false);

  useEffect(() => {
    if (isExisting) {
      GetCustomPOIInformations(name)
        .then((data) => {
          setPOIObject(data);

          setPOIName(data.name);
          setPOIDescription(data.description);
          setPOICoordinates(data.coordinates);
        })
        .catch((err) => console.error("Custom POI fetching error:", err));
    }
  }, [isExisting]);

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

  const handleChangeName = (e) => {
    setIsSaved(false);
    const maxLength = 50;
    const rawValue = e.target.value;
    const cleanedValue = rawValue.slice(0, maxLength);
    setPOIName(cleanedValue);
  };

  const handleChangeDescription = (e) => {
    setIsSaved(false);
    const rawValue = e.target.value;
    setPOIDescription(rawValue);
  };

  const updateCoord = (index, value) => {
    setIsSaved(false);

    // Create a shallow copy of the array
    const newCoords = [...POICoordinates];

    // Use the raw string value so the user can type dots and minus signs
    // React is smart enough to handle strings in numeric inputs
    newCoords[index] = value;

    setPOICoordinates(newCoords);
  };

  const handleChangeCoordinatesX = (e) => updateCoord(0, e.target.value);
  const handleChangeCoordinatesZ = (e) => updateCoord(1, e.target.value);

  const handleModify = async () => {
    const numericCoords = POICoordinates.map((coord) => parseFloat(coord));

    // Check if conversion resulted in valid numbers (prevents sending NaN to Go)
    const isValid = numericCoords.every((num) => !isNaN(num));

    if (isValid) {
      setIsSaved(true);
      if (POIDescription !== POIObject.description) {
        await ChangeDescriptionCustomPOI(POIObject.name, POIDescription);
      }

      if (POICoordinates !== POIObject.coordinates) {
        await ChangeCoordinatesCustomPOI(POIObject.name, numericCoords);
      }

      // ALWAYS AT LAST
      if (POIName !== POIObject.name) {
        await ChangeNameCustomPOI(POIObject.name, POIName);
      }

      await SaveCustomPOIs();
    }
  };

  const handleAdd = async () => {
    const numericCoords = POICoordinates.map((coord) => parseFloat(coord));

    // Check if conversion resulted in valid numbers (prevents sending NaN to Go)
    const isValid = numericCoords.every((num) => !isNaN(num));

    if (isValid) {
      setIsSaved(true);
      AddCustomPOI(POIName, POIDescription, numericCoords);

      await SaveCustomPOIs();
    }

    handleClose();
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
            <MapPin size={14} className="text-emerald-800" />
            <span className={S.text.statusStamp}>
              {t("pingPanel.statusStamp")}
            </span>
          </div>
          <h2 className={S.text.title}>
            {isExisting
              ? t("pingPanel.titleModify")
              : t("pingPanel.titleCreate")}
          </h2>
        </div>

        <div className={S.layout.contentBody}>
          {/* Name Section */}
          <div className={S.layout.settingGroup}>
            <div className="flex items-center gap-2 mb-1">
              <TextCursorInput size={10} className="text-emerald-900" />
              <h3 className={S.text.label}>{t("pingPanel.name")}</h3>
            </div>
            <div className="flex gap-2">
              <input
                type="text"
                value={POIName}
                placeholder={t("pingPanel.namePlaceholder")}
                onChange={handleChangeName}
                className={S.decor.input}
              />
              <button
                className={S.decor.buttonInline}
                onClick={() => {
                  setPOIName(POIObject?.name ?? POIName);
                  setIsSaved(false);
                }}
                disabled={
                  !isExisting || !POIObject || POIName === POIObject.name
                }
              >
                <Undo2 size={12} />
              </button>
            </div>
          </div>

          {/* Description Section */}
          <div className={S.layout.settingGroup}>
            <div className="flex items-center gap-2 mb-1">
              <ScrollText size={10} className="text-emerald-900" />
              <h3 className={S.text.label}>{t("pingPanel.description")}</h3>
            </div>
            <div className="flex gap-2">
              <textarea
                rows={4}
                value={POIDescription}
                placeholder={t("pingPanel.descriptionPlaceholder")}
                onChange={handleChangeDescription}
                className={`${S.decor.input} custom-scrollbar resize-none h-auto`}
              />
              <button
                className={S.decor.buttonInline}
                onClick={() => {
                  setPOIDescription(POIObject?.description ?? POIDescription);
                  setIsSaved(false);
                }}
                disabled={
                  !isExisting ||
                  !POIObject ||
                  POIDescription === POIObject.description
                }
              >
                <Undo2 size={12} />
              </button>
            </div>
          </div>

          {/* Coordinates Section */}
          <div className={S.layout.settingGroup}>
            <div className="flex items-center gap-2 mb-1">
              <Compass size={10} className="text-emerald-900" />
              <h3 className={S.text.label}>{t("pingPanel.coordinates")}</h3>
            </div>
            <div className="flex gap-2">
              <input
                type="number"
                value={!POICoordinates ? 0 : POICoordinates[0]}
                placeholder={t("pingPanel.coordinatesXPlaceholder")}
                onChange={handleChangeCoordinatesX}
                className={`
                  ${S.decor.input}
                  flex-1 [appearance:textfield] [&::-webkit-outer-spin-button]:appearance-none [&::-webkit-inner-spin-button]:appearance-none
                  `}
              />
              <input
                type="number"
                value={!POICoordinates ? 0 : POICoordinates[1]}
                placeholder={t("pingPanel.coordinatesZPlaceholder")}
                onChange={handleChangeCoordinatesZ}
                className={`
                  ${S.decor.input}
                  flex-1 [appearance:textfield] [&::-webkit-outer-spin-button]:appearance-none [&::-webkit-inner-spin-button]:appearance-none
                  `}
              />
              <button
                className={S.decor.buttonInline}
                onClick={() => {
                  setPOICoordinates(POIObject?.coordinates ?? POICoordinates);
                  setIsSaved(false);
                }}
                disabled={
                  !isExisting ||
                  !POIObject ||
                  POICoordinates === POIObject.coordinates
                }
              >
                <Undo2 size={12} />
              </button>
            </div>
            <div
              className={S.text.statusStamp}
              style={{
                fontSize: "calc(1rem - 8px)",
                marginLeft: "2rem",
              }}
            >
              {t("pingPanel.coordinatesHint")}
            </div>
            <div className="mt-2 ml-auto">
              <button
                onClick={async () => {
                  if (isExisting) {
                    await RemoveCustomPOI(name);
                    handleClose();
                  }
                }}
                className={S.decor.buttonPrimary}
                disabled={!isExisting}
              >
                <Trash size={14} className="mr-2" />
                {t("common.delete")}
              </button>
            </div>
          </div>
        </div>

        <div className={S.layout.controlsGroup}>
          <button
            onClick={() => {
              let hasError = false;

              if (!POIName.trim()) {
                toast.error(t("pingPanel.errorNameEmpty"));
                hasError = true;
              }

              // 2. Validation: Check if Coordinates array is empty or contains empty strings
              // This ensures you don't map over an empty or invalid set
              if (
                !POICoordinates ||
                POICoordinates.some((coord) => coord.toString().trim() === "")
              ) {
                toast.error(t("pingPanel.errorCoordinatesEmpty"));
                hasError = true;
              }

              if (hasError) {
                return;
              }

              if (isExisting) {
                handleModify();
              } else {
                handleAdd();
              }
            }}
            className={S.decor.buttonPrimary}
            disabled={!!isSaved && isExisting}
          >
            {isSaved ? (
              <ShieldCheck size={14} className="mr-2" />
            ) : (
              <Save size={14} className="mr-2" />
            )}
            {isExisting
              ? isSaved
                ? t("pingPanel.applied")
                : t("pingPanel.apply")
              : t("common.addPin")}
          </button>
          <button onClick={handleClose} className={S.decor.buttonGhost}>
            <X size={14} className="mr-2" /> {t("common.cancel")}
          </button>
        </div>
      </div>
      <style jsx>{scrollbarStyles}</style>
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
    controlsGroup: "flex flex-col sm:flex-row gap-3",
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

const scrollbarStyles = `
    .custom-scrollbar::-webkit-scrollbar { width: 4px; }
    .custom-scrollbar::-webkit-scrollbar-track { background: rgba(6, 78, 59, 0.1); }
    .custom-scrollbar::-webkit-scrollbar-thumb { background: #10b981; }
`;

export default PingPanel;
