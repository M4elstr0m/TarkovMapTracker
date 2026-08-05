import React from "react";
import {
  RotateCcw,
  Crosshair,
  MapPinPlus,
  ListFilter,
  Sun,
  Moon,
} from "lucide-react";
import { useState, useRef, useEffect, useMemo } from "react";
import { useTranslation } from "react-i18next";
import { Events } from "@wailsio/runtime";
import MapImage from "@components/MapImage";
import Player from "@components/Player";
import {
  FetchCurrentGlobalMapData,
  GetAllPlayersLocation,
  SetInternalMapDimensions,
  FetchCurrentMapPOIs,
  SetDisplayFilter,
} from "@bindings/client/app";
import MapPOI from "@components/MapPOI";
import { TransformWrapper, TransformComponent } from "react-zoom-pan-pinch";
import PlayerHistory from "@components/PlayerHistory";
import PingPanel from "./PingPanel";

const POI_OVERRIDES = {
  custom: "PINS",
  lootMedbagSmu06: "MEDICAL BAG (SMU06)",
  lootPcBlock: "COMPUTER TOWER",
  lootShturmansStash: "SHTURMAN'S STASH",
  lootBuriedBarrelCache: "BURIED BARREL",
};

const autoFormatPoiLabel = (key) => {
  // 1. Check if we have a hand-written name first
  if (POI_OVERRIDES[key]) return POI_OVERRIDES[key].toUpperCase();

  // 2. Fallback to dynamic formatting
  return (
    key
      // Add space before capital letters and numbers
      .replace(/([A-Z0-9])/g, " $1")
      // Strip the category prefix (shown by the category header instead)
      .replace(/^(extract|loot|spawn)/i, "")
      // Clean up
      .toUpperCase()
      .trim()
      // Optional: replace double spaces if they occur from the regex
      .replace(/\s\s+/g, " ")
  );
};

const formatPoiLabel = (t, key) =>
  t(`poi.${key}`, { defaultValue: autoFormatPoiLabel(key) });

const POI_CATEGORY_ORDER = ["custom", "extract", "loot", "spawn", "other"];

const getPoiCategory = (poiType) => {
  if (poiType === "custom") return "custom";
  if (poiType.startsWith("extract")) return "extract";
  if (poiType.startsWith("loot")) return "loot";
  if (poiType.startsWith("spawn")) return "spawn";
  return "other";
};

function Map({ config, setConfig }) {
  const { t } = useTranslation();
  const containerRef = useRef(null);
  const [dimensions, setDimensions] = useState({ width: 0, height: 0 });

  const [mapData, setMapData] = useState(null);
  const [mapPOIs, setMapPOIs] = useState(null);
  const [playersData, setPlayersData] = useState(null);
  const [InGameTime, setInGameTime] = useState(null);

  const [zoomLevel, setZoomLevel] = useState(1);
  const transformWrapperRef = useRef(null);

  // view-only, never persisted: resets to 0 on every map change
  const [mapRotation, setMapRotation] = useState(0);

  const displayFrameBorder = false;

  const [ShowPOICreationOverlay, setShowPOICreationOverlay] = useState(false);
  const [selectedCustomPOIName, setSelectedCustomPOIName] = useState(null);

  // Derived purely from the map's own config (xmin/xmax/zmin/zmax), never
  // from the live-measured "map-view" size below: sizing the wrapper off a
  // measurement of its own descendant creates a resize feedback loop
  // (wrapper aspect-ratio -> layout -> map-view size -> ResizeObserver ->
  // wrapper aspect-ratio -> ...), which is what was causing the map-view
  // size to oscillate forever and starve the POI/player position sync.
  const mapAspectRatio = useMemo(() => {
    if (!mapData) return null;

    const xdis = Math.abs(mapData.xmax - mapData.xmin);
    const zdis = Math.abs(mapData.zmax - mapData.zmin);

    // coordinates_rotation 90/270 swap which world axis maps to screen
    // width vs height (see backend/coordinates/coordinates.go Convert()).
    return mapData.coordinates_rotation === 180 ? xdis / zdis : zdis / xdis;
  }, [mapData]);

  // Initial fetch for static data & initial data
  useEffect(() => {
    FetchCurrentGlobalMapData()
      .then(setMapData)
      .catch((err) => console.error("Map fetch error:", err));
  }, []);

  // the observer is only watching "map-view" because of containerRef
  useEffect(() => {
    if (!containerRef.current) return;

    let stabilizationTimer = null;
    // Bumped on every dispatched backend sync so that if multiple resize
    // bursts overlap (e.g. a slow/stepped window drag firing more than
    // 200ms apart), an older dispatch resolving after a newer one can't
    // clobber it with stale player/POI positions.
    let requestId = 0;

    // Create the observer to watch for size changes
    const resizeObserver = new ResizeObserver((entries) => {
      for (let entry of entries) {
        const { width, height } = entry.contentRect;
        const wRounded = Math.floor(width);
        const hRounded = Math.floor(height);

        if (wRounded <= 0 || hRounded <= 0) return;

        setDimensions({ width: wRounded, height: hRounded });

        if (stabilizationTimer) clearTimeout(stabilizationTimer);

        stabilizationTimer = setTimeout(() => {
          const thisRequestId = ++requestId;

          SetInternalMapDimensions(wRounded, hRounded)
            .then(() => {
              if (thisRequestId !== requestId) return;

              GetAllPlayersLocation()
                .then((data) => {
                  if (thisRequestId === requestId) setPlayersData(data);
                })
                .catch((err) => console.error("Player fetch error:", err));

              FetchCurrentMapPOIs()
                .then((data) => {
                  if (thisRequestId === requestId) setMapPOIs(data);
                })
                .catch((err) => console.error("POIs fetch error:", err));
            })
            .catch((err) => {
              console.error("Failed to update backend dimensions:", err);
            });
        }, 200); // 200ms delay before converting everything
      }
    });

    // Start observing the element
    resizeObserver.observe(containerRef.current);

    // Cleanup on unmount
    return () => {
      resizeObserver.disconnect();
      if (stabilizationTimer) clearTimeout(stabilizationTimer);
    };
  }, []);

  // event listeners
  useEffect(() => {
    // 2. Setup the Listener
    const unsubscribe = Events.On("tmt:map:player-change", (event) => {
      setPlayersData(event.data);

      if (config.auto_find_player) {
        const self = event.data.find((player) => player.is_self);
        if (self?.valid) {
          // the player marker animates to its new position over 0.05s
          // (see Player.jsx's containerStyle transition) - zooming
          // immediately would center on the marker's pre-transition
          // position, so wait for the transition to finish first
          setTimeout(() => {
            transformWrapperRef.current?.zoomToElement("player-self");
          }, 100);
        }
      }
    });

    // 3. Cleanup: Stop listening when component unmounts
    return () => {
      unsubscribe();
    };
  }, [config.auto_find_player]);

  useEffect(() => {
    const unsubscribe = Events.On("tmt:map:time-change", (event) => {
      setInGameTime(event.data);
    });

    return () => {
      unsubscribe();
    };
  }, []);

  useEffect(() => {
    // 2. Setup the Listener
    const unsubscribe = Events.On("tmt:map:map-change", (event) => {
      setConfig((prevConfig) => ({
        ...prevConfig,
        ["current_map"]: event.data,
      }));

      setMapRotation(0);

      FetchCurrentGlobalMapData()
        .then(setMapData)
        .catch((err) => console.error("Map fetch error:", err));

      GetAllPlayersLocation()
        .then(setPlayersData)
        .catch((err) => console.error("Player fetch error:", err));

      FetchCurrentMapPOIs()
        .then(setMapPOIs)
        .catch((err) => console.error("POIs fetch error:", err));
    });

    // 3. Cleanup: Stop listening when component unmounts
    return () => {
      unsubscribe();
    };
  }, []);

  useEffect(() => {
    // 2. Setup the Listener
    const unsubscribe = Events.On("tmt:map:fetch-pois", () => {
      FetchCurrentMapPOIs()
        .then(setMapPOIs)
        .catch((err) => console.error("POIs fetch error:", err));
    });

    // 3. Cleanup: Stop listening when component unmounts
    return () => {
      unsubscribe();
    };
  }, []);

  let loadingScreen = null;
  let mapViewContent = null;
  let filtersSettingsContent = null;

  if (mapData && config) {
    let playersContent = null;
    let poisContent = null;

    let zoomPercent =
      (zoomLevel - config.zoom_level_min) /
      (config.zoom_level_max - config.zoom_level_min);
    zoomPercent = Math.max(0, Math.min(1, zoomPercent));

    if (mapPOIs) {
      poisContent = (
        <>
          {Object.entries(mapPOIs).map(([poiType, poiList]) => {
            const filterKey = `mapdisplayfilter_poi_${poiType}`;

            const isVisible = config[filterKey];

            if (isVisible) {
              return poiList.map((poi, j) => (
                <MapPOI
                  key={`${poiType}-${j}-object`}
                  keyValue={`${poiType}-${j}`}
                  poi={poi}
                  config={config}
                  zoomPercent={zoomPercent}
                  mapRotation={mapRotation}
                  setPOIOverlayVisibility={setShowPOICreationOverlay}
                  setSelectedCustomPOIName={setSelectedCustomPOIName}
                />
              ));
            }

            return null;
          })}
        </>
      );

      const handleCheckboxOnChange = (key) => {
        const newValue = !config[key];

        setConfig((prevConfig) => ({
          ...prevConfig, // Spread previous state to keep other values
          [key]: newValue, // Toggle the specific boolean key
        }));

        // set in go backend
        SetDisplayFilter(key, newValue);
      };

      const orderedPoiTypes = Object.keys(mapPOIs).sort();
      const btrStopIndex = orderedPoiTypes.indexOf("btrStop");
      if (btrStopIndex !== -1) {
        orderedPoiTypes.splice(btrStopIndex, 1);
        const spawnPmcIndex = orderedPoiTypes.indexOf("spawnPmc");
        orderedPoiTypes.splice(
          spawnPmcIndex === -1 ? orderedPoiTypes.length : spawnPmcIndex + 1,
          0,
          "btrStop",
        );
      }

      const poiKeys = orderedPoiTypes.map(
        (type) => `mapdisplayfilter_poi_${type}`,
      );

      const poiCategories = POI_CATEGORY_ORDER.map((category) => ({
        category,
        types: orderedPoiTypes.filter(
          (type) => getPoiCategory(type) === category,
        ),
      })).filter((group) => group.types.length > 0);

      // 2. Determine if all are checked (to control the master checkbox state)
      const allPoisSelected = poiKeys.every((key) => !!config[key]);

      // 3. Create a bulk toggle handler
      const toggleAllPois = () => {
        const newValue = !allPoisSelected;
        // You'll need a way to update multiple keys in your state at once.
        // If your handler only supports one key, you might need a new bulkUpdate function.
        poiKeys.forEach((key) => {
          // Only trigger update if the value is actually changing
          if (!!config[key] !== newValue) {
            handleCheckboxOnChange(key);
          }
        });
      };

      filtersSettingsContent = (
        <div className={S.layout.filterWidgetGroup}>
          {/* THE TRIGGER (Visible Button) */}
          <div className={S.decor.filterTrigger}>
            <div className="flex items-center gap-3">
              <ListFilter
                size={14}
                className={`${S.effects.iconSpacing} ${S.effects.pulse}`}
              />
              <span className={S.text.btnLabel}>{t("map.filters")}</span>
            </div>
            <span className="opacity-40 text-[9px]">▼</span>
          </div>

          {/* THE DROPDOWN (Now positioned top-full) */}
          <div className={S.layout.filterDropdownWrapper}>
            <div className={S.layout.filtersContainer}>
              <div className={S.text.filtersHeader}>
                <span className="animate-pulse mr-1.5">{">"}</span>{" "}
                {t("map.mapLegends")} 0x0999_TMT
              </div>

              {/* PLAYER TRACKING */}
              {[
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
              ].map((item) => (
                <div key={item.key}>
                  <label className={S.layout.filterRow}>
                    <span className={S.text.filterLabel}>
                      {t(item.id).toUpperCase()}
                    </span>
                    <input
                      type="checkbox"
                      checked={!!config[item.key]}
                      onChange={() => handleCheckboxOnChange(item.key)}
                      className={S.decor.checkbox}
                    />
                  </label>
                </div>
              ))}

              <div className={S.decor.divider} />

              {/* MASTER CHECKBOX */}
              <label
                className={`${S.layout.filterRow} cursor-pointer group/master`}
              >
                <span className={S.text.masterLabel}>
                  {t("map.allPois")}
                </span>
                <input
                  type="checkbox"
                  checked={allPoisSelected}
                  onChange={toggleAllPois}
                  className={S.decor.checkbox}
                />
              </label>

              {/* POIS BY CATEGORY */}
              {poiCategories.map(({ category, types }) => {
                const categoryKeys = types.map(
                  (type) => `mapdisplayfilter_poi_${type}`,
                );
                const categorySelected = categoryKeys.every(
                  (key) => !!config[key],
                );

                const toggleCategory = () => {
                  const newValue = !categorySelected;
                  categoryKeys.forEach((key) => {
                    if (!!config[key] !== newValue) handleCheckboxOnChange(key);
                  });
                };

                return (
                  <div key={category}>
                    <label className={`${S.layout.filterRow} cursor-pointer`}>
                      <span className={S.text.masterLabel}>
                        {t(`poiCategories.${category}`)}
                      </span>
                      <input
                        type="checkbox"
                        checked={categorySelected}
                        onChange={toggleCategory}
                        className={S.decor.checkbox}
                      />
                    </label>

                    {types.map((poiType) => {
                      const filterKey = `mapdisplayfilter_poi_${poiType}`;

                      return (
                        <div key={filterKey} className="pl-3">
                          <label className={S.layout.filterRow}>
                            <span className={S.text.filterLabel}>
                              {formatPoiLabel(t, poiType)}
                            </span>
                            <input
                              type="checkbox"
                              checked={!!config[filterKey]}
                              onChange={() => handleCheckboxOnChange(filterKey)}
                              className={S.decor.checkbox}
                            />
                          </label>
                        </div>
                      );
                    })}
                  </div>
                );
              })}
              <style jsx>{scrollbarStyles}</style>
            </div>
          </div>
        </div>
      );
    }

    if (playersData) {
      playersContent = (
        <>
          {playersData.map((player, i) => {
            const showPlayer =
              player.is_self || config.mapdisplayfilter_player_friendlyPlayer;
            const showHistory =
              (player.is_self && config.mapdisplayfilter_player_selfHistory) ||
              (!player.is_self &&
                config.mapdisplayfilter_player_friendlyPlayerHistory);

            if (!showPlayer) return null;

            return (
              <React.Fragment key={`${player.username}-${i}`}>
                <Player
                  playerData={player}
                  config={config}
                  zoomPercent={zoomPercent}
                  mapRotation={mapRotation}
                />

                {showHistory && (
                  <PlayerHistory
                    playerData={player}
                    config={config}
                    zoomPercent={zoomPercent}
                  />
                )}
              </React.Fragment>
            );
          })}
        </>
      );
    }

    mapViewContent = (
      <span>
        <MapImage mapName={mapData.name} />

        {playersContent}
        {poisContent}
      </span>
    );
  } else {
    loadingScreen = (
      <span className={S.text.masterLabel}>{t("map.loadingMap")}</span>
    );
  }

  return (
    <>
      {ShowPOICreationOverlay && (
        <div className={S.layout.popupWrapper}>
          <PingPanel
            setOverlayVisibility={setShowPOICreationOverlay}
            name={selectedCustomPOIName}
          />
        </div>
      )}
      <div className={S.layout.mapWrapper}>
        <div className={S.effects.grid} />
        <div className={S.effects.scanline} />

        {loadingScreen}

        <div className={S.layout.widgetWrapper}>
          <div className={S.layout.buttonGroup}>
            <button
              onClick={() => transformWrapperRef.current?.resetTransform()}
              className={S.decor.actionBtn}
            >
              <RotateCcw
                size={14}
                className={`${S.effects.iconSpacing} ${S.effects.spin}`}
              />
              <span className={S.text.btnLabel}>{t("common.resetView")}</span>
            </button>

            <button
              onClick={() =>
                transformWrapperRef.current?.zoomToElement("player-self")
              }
              className={S.decor.actionBtn}
            >
              <Crosshair
                size={14}
                className={`${S.effects.iconSpacing} ${S.effects.pulse}`}
              />
              <span className={S.text.btnLabel}>{t("common.findPlayer")}</span>
            </button>

            <button
              onClick={() => {
                setSelectedCustomPOIName(null);
                setShowPOICreationOverlay(!ShowPOICreationOverlay);
              }}
              className={S.decor.actionBtn}
            >
              <MapPinPlus
                size={14}
                className={`${S.effects.iconSpacing} ${S.effects.pulse}`}
              />
              <span className={S.text.btnLabel}>{t("common.addPin")}</span>
            </button>

            <div className={S.decor.sliderBox}>
              <div className="flex items-center justify-between">
                <span className={S.text.btnLabel}>
                  {t("common.rotateView")}
                </span>
                <span className={S.text.sliderValue}>{mapRotation}°</span>
              </div>
              <input
                type="range"
                min={0}
                max={360}
                step={1}
                value={mapRotation}
                onChange={(e) => setMapRotation(Number(e.target.value))}
                onDoubleClick={() => setMapRotation(0)}
                className={S.decor.slider}
              />
            </div>

            {/* Filters is now part of the column at the end */}
            {filtersSettingsContent}
          </div>
        </div>

        {/* TOP CENTER: TIME DISPLAY */}
        {!InGameTime ? null : (
          <div className={S.layout.timeWrapper}>
            <div className={S.layout.timeWrapper}>
              <div className={S.layout.timeDisplay}>
                <div className={S.layout.timeLabel}>
                  {parseInt(InGameTime.split(":")[0]) >= 6 &&
                  parseInt(InGameTime.split(":")[0]) < 20 ? (
                    <Sun size={12} className={S.text.timeIcon} />
                  ) : (
                    <Moon size={12} className={S.text.timeIcon} />
                  )}
                  <div className={S.text.timeLabel}>
                    {t("map.localTime")}
                  </div>
                </div>
                <p className={S.text.timeValue}>{InGameTime}</p>
              </div>
            </div>
          </div>
        )}

        <div
          className="h-[65vh] w-auto border border-gray-300 overflow-visible relative"
          style={{
            aspectRatio: mapAspectRatio ?? undefined,
            borderWidth: `${displayFrameBorder ? "1" : "0"}px`,
          }}
        >
          <TransformWrapper
            ref={transformWrapperRef} // for transform buttons
            initialScale={config ? config.zoom_level_min : 1}
            minScale={config ? config.zoom_level_min : 1}
            maxScale={config ? config.zoom_level_max : 1}
            // Logic to track scale changes
            onTransformed={(ref) => {
              if (config) {
                setZoomLevel(ref.state.scale);
              }
            }}
            // Limits panning so map doesn't fly off screen
            limitToBounds={true}
            panning={{
              velocityDisabled: true,
              activateInactivePan: true,
            }}
            wheel={{
              smoothStep: 0.001 * zoomLevel,
            }}
            centerOnInit={true}
            centerZoomedOut={true}
          >
            <TransformComponent
              // Dynamic overflow based on scale
              wrapperClass={"!w-full !h-full !overflow-visible"}
              contentClass="min-w-full min-h-full flex items-center justify-center"
            >
              <div
                className="map-view relative overflow-visible"
                ref={containerRef}
                style={{
                  "--wails-draggable": "no-drag",
                  transform: `rotate(${mapRotation}deg)`,
                  transition: "transform 0.1s linear",
                }}
                onContextMenu={(e) => e.preventDefault()}
              >
                {mapViewContent}
              </div>
            </TransformComponent>
          </TransformWrapper>
        </div>

        {/* Displaying the values for demo purposes */}
        {!false ? null : (
          <div className="absolute top-0 right-0 bg-black/50 text-white p-2 z-50">
            Width: {dimensions.width.toFixed(0)}px | Height:{" "}
            {dimensions.height.toFixed(0)}px
            <br />
            User: {config ? config.username : "username loading..."}
            <br />
            ZoomLevel: {zoomLevel}
          </div>
        )}

        <style jsx>{scrollbarStyles}</style>
      </div>
    </>
  );
}

export default Map;

const S = {
  layout: {
    popupWrapper:
      "fixed inset-0 z-1000 flex items-center justify-center backdrop-blur-md bg-emerald-950/10 pointer-events-auto",
    mapWrapper:
      "fixed inset-0 flex items-center justify-center z-0 overflow-hidden select-none",
    widgetWrapper:
      "absolute top-4 left-4 z-50 p-6 pointer-events-none select-none",
    buttonGroup: "flex flex-col gap-2 pointer-events-auto select-none",
    filterWidgetGroup: "relative group pointer-events-auto select-none",
    filterDropdownWrapper: `
            absolute top-full left-0 mt-1
            opacity-0 invisible scale-y-95 origin-top
            group-hover:opacity-100 group-hover:visible group-hover:scale-y-100 
            transition-all duration-200 ease-out z-50
            animate-[flicker_0.2s_ease-in-out]
            select-none
        `,
    filtersContainer: `
            bg-[#0a0a0a]/95 border border-emerald-900/40 
            h-48 w-60 flex flex-col p-3 overflow-y-auto 
            backdrop-blur-md pointer-events-auto custom-scrollbar
            select-none
        `,
    filterRow:
      "flex items-center justify-between py-1 hover:bg-emerald-500/5 transition-colors duration-150 select-none",
    timeDisplay: `
            flex flex-col items-center justify-center bg-black/60 
            border border-emerald-900/60 px-6 py-1 pointer-events-auto 
            min-w-[120px]
            select-none
        `,
    timeLabel: "flex items-center gap-2 animate-pulse select-none",
    timeWrapper:
      "fixed top-4 left-1/2 -translate-x-1/2 z-50 pointer-events-none select-none",
  },
  decor: {
    actionBtn:
      "group flex items-center justify-start gap-3 px-4 py-2 w-44 bg-black/60 border border-emerald-900/60 text-emerald-500 transition-all duration-200 hover:bg-emerald-500 hover:text-black font-mono cursor-pointer active:scale-95",
    filterTrigger:
      "flex items-center justify-between px-4 py-2 w-44 bg-black/60 border border-emerald-900/60 text-emerald-500 font-mono transition-all duration-200 cursor-pointer group-hover:bg-emerald-500 group-hover:text-black",
    checkbox:
      "appearance-none w-3.5 h-3.5 border border-emerald-500/40 checked:bg-emerald-500 checked:border-emerald-400 hover:border-emerald-500 cursor-pointer transition-all",
    divider: "border-b border-emerald-900/40 my-2 w-full",
    sliderBox:
      "flex flex-col gap-1 px-4 py-2 w-44 bg-black/60 border border-emerald-900/60 text-emerald-500 font-mono",
    slider:
      "w-full h-1 accent-emerald-500 cursor-pointer bg-emerald-900/40 appearance-none",
  },
  text: {
    btnLabel: "text-[11px] font-bold tracking-[0.2em] uppercase",
    sliderValue: "text-[11px] font-bold tracking-[0.1em] text-emerald-400",
    filtersHeader:
      "text-[10px] text-emerald-500/50 font-mono font-bold tracking-widest mb-2 border-b border-emerald-900/20 pb-1 flex items-center",
    timeLabel:
      "text-[8px] text-emerald-600 tracking-tighter uppercase font-bold",
    timeIcon: "text-emerald-500/40",
    timeValue: "text-emerald-400 font-mono text-sm tracking-widest",
    filterLabel: "text-[10px] font-mono text-emerald-500/70 tracking-wider",
    masterLabel:
      "text-[10px] font-mono text-emerald-400 font-bold tracking-widest group-hover:text-emerald-300",
  },
  effects: {
    spin: "shrink-0 transition-transform duration-500 ease-in-out group-hover:rotate-[-180deg]",
    pulse:
      "shrink-0 transition-all duration-300 group-hover:scale-125 group-hover:brightness-125",
    iconSpacing: "opacity-80 group-hover:opacity-100",
    scanline: `
            pointer-events-none absolute inset-0 z-0 
            bg-[linear-gradient(rgba(18,16,16,0)_50%,rgba(0,0,0,0.1)_50%),linear-gradient(90deg,rgba(255,0,0,0.03),rgba(0,255,0,0.01),rgba(0,0,255,0.03))] 
            [background-size:100%_3px,3px_100%]
        `,
    grid: `
            absolute inset-0 z-0 opacity-20
            bg-[linear-gradient(to_right,#064e3b_1px,transparent_1px),linear-gradient(to_bottom,#064e3b_1px,transparent_1px)] 
            [background-size:40px_40px]
        `,
  },
};

const scrollbarStyles = `
    .custom-scrollbar::-webkit-scrollbar { width: 4px; }
    .custom-scrollbar::-webkit-scrollbar-track { background: rgba(6, 78, 59, 0.1); }
    .custom-scrollbar::-webkit-scrollbar-thumb { background: #10b981; }
`;
