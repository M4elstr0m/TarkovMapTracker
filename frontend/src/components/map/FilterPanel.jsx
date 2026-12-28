import { memo, useState } from "react";
import { ListFilter } from "lucide-react";
import { useTranslation } from "react-i18next";
import { SetDisplayFilter } from "@bindings/client/app";
import { cn } from "@/utils/cn";
import {
  formatPoiLabel,
  groupPoiTypesByCategory,
  poiFilterKey,
} from "@/utils/poi";

const PLAYER_FILTERS = [
  {
    id: "map.yourHistory",
    key: "mapdisplayfilter_player_selfHistory",
  },
  {
    id: "map.friendlyPlayers",
    key: "mapdisplayfilter_player_friendlyPlayer",
  },
  {
    id: "map.friendlyHistory",
    key: "mapdisplayfilter_player_friendlyPlayerHistory",
  },
];

// drawn lines rather than markers, listed with the custom pins
const ROUTE_FILTERS = [
  { id: "map.routePath", key: "mapdisplayfilter_route_path" },
  { id: "map.nextStopPath", key: "mapdisplayfilter_route_next" },
];

function FilterRow({ label, labelClass, checked, onChange, className }) {
  return (
    <label className={cn(S.filterRow, className)}>
      <span className={labelClass}>{label}</span>
      <input
        type="checkbox"
        checked={checked}
        onChange={onChange}
        className={S.checkbox}
      />
    </label>
  );
}

const floorLabel = (t, level) => {
  if (level === null) return t("map.floorGround");
  if (level === "-1") return t("map.floorUnderground");
  return t("map.floorLevel", { number: level });
};

function FilterPanel({
  mapPOIs,
  config,
  setConfig,
  floors,
  floor,
  onFloorChange,
}) {
  const { t } = useTranslation();
  // the trigger moves down with the widgets above it, the list must still fit
  const [spaceBelow, setSpaceBelow] = useState();
  const measureSpaceBelow = (e) =>
    setSpaceBelow(
      window.innerHeight - e.currentTarget.getBoundingClientRect().bottom - 8,
    );
  const poiTypes = Object.keys(mapPOIs);

  const toggleFilter = (key) => {
    const newValue = !config[key];

    setConfig((prevConfig) => ({
      ...prevConfig, // Spread previous state to keep other values
      [key]: newValue, // Toggle the specific boolean key
    }));

    // set in go backend
    SetDisplayFilter(key, newValue);
  };

  const areAllChecked = (keys) => keys.every((key) => !!config[key]);

  // 3. Create a bulk toggle handler
  const toggleAll = (keys) => {
    const newValue = !areAllChecked(keys);
    // You'll need a way to update multiple keys in your state at once.
    // If your handler only supports one key, you might need a new bulkUpdate function.
    // Only trigger update if the value is actually changing
    keys.filter((key) => !!config[key] !== newValue).forEach(toggleFilter);
  };

  const poiKeys = poiTypes.map(poiFilterKey);

  return (
    <div className={S.widgetGroup} onMouseEnter={measureSpaceBelow}>
      {/* THE TRIGGER (Visible Button) */}
      <div className={S.trigger}>
        <div className="flex items-center gap-3">
          <ListFilter size={14} className={S.triggerIcon} />
          <span className={S.btnLabel}>{t("map.filters")}</span>
        </div>
        <span className="opacity-40 text-[9px]">▼</span>
      </div>

      {/* THE DROPDOWN (Now positioned top-full) */}
      <div className={S.dropdownWrapper}>
        <div className={S.container} style={{ maxHeight: spaceBelow }}>
          <div className={S.header}>
            <span className="animate-pulse mr-1.5">{">"}</span>{" "}
            {t("map.mapLegends")} 0x0999_TMT
          </div>

          <p className={S.hint}>{t("map.trackHint")}</p>

          {/* FLOORS, one at a time */}
          {floors.length > 0 && (
            <>
              <span className={cn(S.masterLabel, "uppercase")}>
                {t("map.floors")}
              </span>
              {floors.map((level) => (
                <div key={level ?? "ground"} className="pl-3">
                  <FilterRow
                    label={floorLabel(t, level).toUpperCase()}
                    labelClass={S.filterLabel}
                    checked={floor === level}
                    onChange={() => onFloorChange(level)}
                  />
                </div>
              ))}
              <div className={S.divider} />
            </>
          )}

          {/* PLAYER TRACKING */}
          {PLAYER_FILTERS.map(({ id, key }) => (
            <div key={key}>
              <FilterRow
                label={t(id).toUpperCase()}
                labelClass={S.filterLabel}
                checked={!!config[key]}
                onChange={() => toggleFilter(key)}
              />
            </div>
          ))}

          <div className={S.divider} />

          {/* MASTER CHECKBOX */}
          {/* 2. Determine if all are checked (to control the master checkbox state) */}
          <FilterRow
            label={t("map.allPois")}
            labelClass={S.masterLabel}
            checked={areAllChecked(poiKeys)}
            onChange={() => toggleAll(poiKeys)}
            className="cursor-pointer group/master"
          />

          {/* POIS BY CATEGORY */}
          {groupPoiTypesByCategory(poiTypes).map(({ category, types }) => {
            const lineFilters = category === "custom" ? ROUTE_FILTERS : [];
            const categoryKeys = [
              ...types.map(poiFilterKey),
              ...lineFilters.map(({ key }) => key),
            ];

            return (
              <div key={category}>
                <FilterRow
                  label={t(`poiCategories.${category}`)}
                  labelClass={S.masterLabel}
                  checked={areAllChecked(categoryKeys)}
                  onChange={() => toggleAll(categoryKeys)}
                  className="cursor-pointer"
                />

                {types.map((poiType) => {
                  const filterKey = poiFilterKey(poiType);

                  return (
                    <div key={filterKey} className="pl-3">
                      <FilterRow
                        label={formatPoiLabel(t, poiType)}
                        labelClass={S.filterLabel}
                        checked={!!config[filterKey]}
                        onChange={() => toggleFilter(filterKey)}
                      />
                    </div>
                  );
                })}

                {lineFilters.map(({ id, key }) => (
                  <div key={key} className="pl-3">
                    <FilterRow
                      label={t(id).toUpperCase()}
                      labelClass={S.filterLabel}
                      checked={!!config[key]}
                      onChange={() => toggleFilter(key)}
                    />
                  </div>
                ))}
              </div>
            );
          })}
        </div>
      </div>
    </div>
  );
}

export default memo(FilterPanel);

const S = {
  widgetGroup: "relative group pointer-events-auto select-none",
  trigger:
    "flex items-center justify-between px-4 py-2 w-44 bg-black/68 border border-emerald-900/60 text-emerald-500 font-mono transition-all duration-200 cursor-pointer group-hover:bg-emerald-500 group-hover:text-black",
  triggerIcon:
    "opacity-80 group-hover:opacity-100 shrink-0 transition-all duration-300 group-hover:scale-125 group-hover:brightness-125",
  btnLabel: "text-[11px] font-bold tracking-[0.2em] uppercase",
  dropdownWrapper:
    "absolute top-full left-0 mt-1 opacity-0 invisible scale-y-95 origin-top group-hover:opacity-100 group-hover:visible group-hover:scale-y-100 transition-all duration-200 ease-out z-50 animate-[flicker_0.2s_ease-in-out] select-none",
  container:
    "bg-[#0a0a0a] border border-emerald-900/40 h-48 w-60 flex flex-col p-3 overflow-y-auto backdrop-blur-md pointer-events-auto custom-scrollbar select-none",
  header:
    "text-[10px] text-emerald-500/50 font-mono font-bold tracking-widest mb-2 border-b border-emerald-900/20 pb-1 flex items-center",
  filterRow:
    "flex items-center justify-between py-1 hover:bg-emerald-500/5 transition-colors duration-150 select-none",
  filterLabel: "text-[10px] font-mono text-emerald-500/70 tracking-wider",
  masterLabel:
    "text-[10px] font-mono text-emerald-400 font-bold tracking-widest group-hover:text-emerald-300",
  checkbox:
    "appearance-none w-3.5 h-3.5 border border-emerald-500/40 checked:bg-emerald-500 checked:border-emerald-400 hover:border-emerald-500 cursor-pointer transition-all",
  hint: "text-[9px] font-mono text-emerald-500/50 mb-2",
  divider: "border-b border-emerald-900/40 my-2 w-full",
};
