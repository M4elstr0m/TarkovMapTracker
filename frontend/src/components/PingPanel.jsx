import { useState, useEffect } from "react";
import { useTranslation } from "react-i18next";
import toast from "react-hot-toast";
import {
  MapPin,
  Save,
  X,
  ShieldCheck,
  TextCursorInput,
  ScrollText,
  Compass,
  Trash,
} from "lucide-react";
import {
  GetCustomPOIInformations,
  AddCustomPOI,
  RemoveCustomPOI,
  ChangeNameCustomPOI,
  ChangeDescriptionCustomPOI,
  ChangeCoordinatesCustomPOI,
  SaveCustomPOIs,
} from "@bindings/client/app";
import { cn } from "@/utils/cn";
import { useModalTransition } from "@/hooks/useModalTransition";
import ModalFrame from "@components/common/ModalFrame";
import ModalHeader from "@components/common/ModalHeader";
import FieldSection from "@components/common/FieldSection";
import UndoButton from "@components/common/UndoButton";
import { modalStyles } from "@components/common/modalStyles";

const NAME_MAX_LENGTH = 50;

const COORDINATE_PLACEHOLDERS = [
  "pingPanel.coordinatesXPlaceholder",
  "pingPanel.coordinatesZPlaceholder",
];

const COORDINATE_INPUT_CLASS = `${modalStyles.input} [appearance:textfield] [&::-webkit-outer-spin-button]:appearance-none [&::-webkit-inner-spin-button]:appearance-none`;

const parseCoordinates = (coordinates) => {
  const numeric = coordinates.map((coord) => parseFloat(coord));

  // Check if conversion resulted in valid numbers (prevents sending NaN to Go)
  return numeric.every((num) => !isNaN(num)) ? numeric : null;
};

function PingPanel({ onClose, name, initialCoordinates }) {
  const { t } = useTranslation();
  const isExisting = !!name;

  const [savedPoi, setSavedPoi] = useState(null);
  const [poiName, setPoiName] = useState(() => t("pingPanel.defaultName"));
  const [description, setDescription] = useState("");
  const [coordinates, setCoordinates] = useState(
    () => initialCoordinates ?? [0, 0],
  );

  const [isSaved, setIsSaved] = useState(true); // only when existing

  const { isVisible, close } = useModalTransition(onClose);

  useEffect(() => {
    if (!name) return;

    GetCustomPOIInformations(name)
      .then((data) => {
        setSavedPoi(data);

        setPoiName(data.name);
        setDescription(data.description);
        setCoordinates(data.coordinates);
      })
      .catch((err) => console.error("Custom POI fetching error:", err));
  }, [name]);

  const edit = (setter, value) => {
    setIsSaved(false);
    setter(value);
  };

  const updateCoord = (index, value) => {
    // Create a shallow copy of the array
    const newCoords = [...coordinates];

    // Use the raw string value so the user can type dots and minus signs
    // React is smart enough to handle strings in numeric inputs
    newCoords[index] = value;

    edit(setCoordinates, newCoords);
  };

  const isUnchanged = (value, field) =>
    !isExisting || !savedPoi || value === savedPoi[field];

  const handleModify = async () => {
    const numericCoords = parseCoordinates(coordinates);
    if (!numericCoords) return;

    setIsSaved(true);
    if (description !== savedPoi.description) {
      await ChangeDescriptionCustomPOI(savedPoi.name, description);
    }

    if (coordinates !== savedPoi.coordinates) {
      await ChangeCoordinatesCustomPOI(savedPoi.name, numericCoords);
    }

    // ALWAYS AT LAST
    if (poiName !== savedPoi.name) {
      await ChangeNameCustomPOI(savedPoi.name, poiName);
    }

    await SaveCustomPOIs();
  };

  const handleAdd = async () => {
    const numericCoords = parseCoordinates(coordinates);

    if (numericCoords) {
      setIsSaved(true);
      await AddCustomPOI(poiName, description, numericCoords);

      await SaveCustomPOIs();
    }

    close();
  };

  const handleRemove = async () => {
    if (!isExisting) return;

    await RemoveCustomPOI(name);
    close();
  };

  const handleSubmit = () => {
    let hasError = false;

    if (!poiName.trim()) {
      toast.error(t("pingPanel.errorNameEmpty"));
      hasError = true;
    }

    // 2. Validation: Check if Coordinates array is empty or contains empty strings
    // This ensures you don't map over an empty or invalid set
    if (
      !coordinates ||
      coordinates.some((coord) => coord.toString().trim() === "")
    ) {
      toast.error(t("pingPanel.errorCoordinatesEmpty"));
      hasError = true;
    }

    if (hasError) return;

    if (isExisting) {
      handleModify();
    } else {
      handleAdd();
    }
  };

  const submitLabel = () => {
    if (!isExisting) return t("common.addPin");
    return isSaved ? t("pingPanel.applied") : t("pingPanel.apply");
  };

  return (
    <ModalFrame isVisible={isVisible}>
      <ModalHeader
        icon={MapPin}
        stamp={t("pingPanel.statusStamp")}
        title={
          isExisting ? t("pingPanel.titleModify") : t("pingPanel.titleCreate")
        }
      />

      <div className={modalStyles.contentBody}>
        {/* Name Section */}
        <FieldSection icon={TextCursorInput} label={t("pingPanel.name")}>
          <div className="flex gap-2">
            <input
              type="text"
              value={poiName}
              autoFocus={!!initialCoordinates}
              onFocus={(e) => e.target.select()}
              placeholder={t("pingPanel.namePlaceholder")}
              onChange={(e) =>
                edit(setPoiName, e.target.value.slice(0, NAME_MAX_LENGTH))
              }
              className={modalStyles.input}
            />
            <UndoButton
              onClick={() => edit(setPoiName, savedPoi?.name ?? poiName)}
              disabled={isUnchanged(poiName, "name")}
            />
          </div>
        </FieldSection>

        {/* Description Section */}
        <FieldSection icon={ScrollText} label={t("pingPanel.description")}>
          <div className="flex gap-2">
            <textarea
              rows={4}
              value={description}
              placeholder={t("pingPanel.descriptionPlaceholder")}
              onChange={(e) => edit(setDescription, e.target.value)}
              className={cn(
                modalStyles.input,
                "custom-scrollbar resize-none h-auto",
              )}
            />
            <UndoButton
              onClick={() =>
                edit(setDescription, savedPoi?.description ?? description)
              }
              disabled={isUnchanged(description, "description")}
            />
          </div>
        </FieldSection>

        {/* Coordinates Section */}
        <FieldSection icon={Compass} label={t("pingPanel.coordinates")}>
          <div className="flex gap-2">
            {COORDINATE_PLACEHOLDERS.map((placeholder, index) => (
              <input
                key={placeholder}
                type="number"
                value={!coordinates ? 0 : coordinates[index]}
                placeholder={t(placeholder)}
                onChange={(e) => updateCoord(index, e.target.value)}
                className={COORDINATE_INPUT_CLASS}
              />
            ))}
            <UndoButton
              onClick={() =>
                edit(setCoordinates, savedPoi?.coordinates ?? coordinates)
              }
              disabled={isUnchanged(coordinates, "coordinates")}
            />
          </div>
          <div
            className={modalStyles.statusStamp}
            style={{
              fontSize: "calc(1rem - 8px)",
              marginLeft: "2rem",
            }}
          >
            {t("pingPanel.coordinatesHint")}
          </div>
          <div className="mt-2 ml-auto">
            <button
              onClick={handleRemove}
              className={modalStyles.buttonPrimary}
              disabled={!isExisting}
            >
              <Trash size={14} className="mr-2" />
              {t("common.delete")}
            </button>
          </div>
        </FieldSection>
      </div>

      <div className={modalStyles.controlsGroup}>
        <button
          onClick={handleSubmit}
          className={modalStyles.buttonPrimary}
          disabled={isSaved && isExisting}
        >
          {isSaved ? (
            <ShieldCheck size={14} className="mr-2" />
          ) : (
            <Save size={14} className="mr-2" />
          )}
          {submitLabel()}
        </button>
        <button onClick={close} className={modalStyles.buttonGhost}>
          <X size={14} className="mr-2" /> {t("common.cancel")}
        </button>
      </div>
    </ModalFrame>
  );
}

export default PingPanel;
