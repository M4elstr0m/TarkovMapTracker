import { useState, useRef, useMemo, useCallback } from "react";
import { useTranslation } from "react-i18next";
import { TransformWrapper, TransformComponent } from "react-zoom-pan-pinch";
import MapImage from "@components/MapImage";
import PingPanel from "@components/PingPanel";
import PopupLayer from "@components/common/PopupLayer";
import FilterPanel from "@components/map/FilterPanel";
import MapControls from "@components/map/MapControls";
import PlayerLayer from "@components/map/PlayerLayer";
import PoiLayer from "@components/map/PoiLayer";
import TimeDisplay from "@components/map/TimeDisplay";
import { useDimensionsSync } from "@/hooks/useDimensionsSync";
import { useMapData } from "@/hooks/useMapData";
import { getMarkerScaleVariables } from "@/utils/markerScale";

const clamp = (value, min, max) => Math.max(min, Math.min(max, value));

function Map({ config, setConfig }) {
  const { t } = useTranslation();
  const containerRef = useRef(null);
  const transformWrapperRef = useRef(null);

  const [zoomLevel, setZoomLevel] = useState(1);

  // view-only, never persisted: resets to 0 on every map change
  const [mapRotation, setMapRotation] = useState(0);

  const displayFrameBorder = false;

  const [showPOICreationOverlay, setShowPOICreationOverlay] = useState(false);
  const [selectedCustomPOIName, setSelectedCustomPOIName] = useState(null);

  const findPlayer = () =>
    transformWrapperRef.current?.zoomToElement("player-self");

  const selectCustomPOI = useCallback((name) => {
    setSelectedCustomPOIName(name);
    setShowPOICreationOverlay(true);
  }, []);

  const { mapData, mapPOIs, playersData, inGameTime, loadPlayers, loadPOIs } =
    useMapData({
      onPlayerChange: (players) => {
        if (!config.auto_find_player) return;

        const self = players.find((player) => player.is_self);
        if (self?.valid) {
          // the player marker animates to its new position over 0.05s
          // (see Player.jsx's containerStyle transition) - zooming
          // immediately would center on the marker's pre-transition
          // position, so wait for the transition to finish first
          setTimeout(findPlayer, 100);
        }
      },
      onMapChange: (mapName) => {
        setConfig((prevConfig) => ({
          ...prevConfig,
          current_map: mapName,
        }));
        setMapRotation(0);
      },
    });

  const reloadMarkers = useCallback(
    (isCurrent) => {
      loadPlayers(isCurrent);
      loadPOIs(isCurrent);
    },
    [loadPlayers, loadPOIs],
  );

  const dimensions = useDimensionsSync(containerRef, reloadMarkers);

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

  const zoomPercent = clamp(
    (zoomLevel - config.zoom_level_min) /
      (config.zoom_level_max - config.zoom_level_min),
    0,
    1,
  );

  return (
    <>
      {showPOICreationOverlay && (
        <PopupLayer>
          <PingPanel
            onClose={() => setShowPOICreationOverlay(false)}
            name={selectedCustomPOIName}
          />
        </PopupLayer>
      )}
      <div className={S.mapWrapper}>
        <div className={S.grid} />
        <div className={S.scanline} />

        {!mapData && (
          <span className={S.loadingLabel}>{t("map.loadingMap")}</span>
        )}

        <MapControls
          onResetView={() => transformWrapperRef.current?.resetTransform()}
          onFindPlayer={findPlayer}
          onAddPin={() => {
            setSelectedCustomPOIName(null);
            setShowPOICreationOverlay(!showPOICreationOverlay);
          }}
          rotation={mapRotation}
          onRotationChange={setMapRotation}
        >
          {mapData && mapPOIs && (
            <FilterPanel
              mapPOIs={mapPOIs}
              config={config}
              setConfig={setConfig}
            />
          )}
        </MapControls>

        {/* TOP CENTER: TIME DISPLAY */}
        <TimeDisplay time={inGameTime} />

        <div
          className="h-[65vh] w-auto border border-gray-300 overflow-visible relative"
          style={{
            aspectRatio: mapAspectRatio ?? undefined,
            borderWidth: `${displayFrameBorder ? "1" : "0"}px`,
          }}
        >
          <TransformWrapper
            ref={transformWrapperRef} // for transform buttons
            initialScale={config.zoom_level_min}
            minScale={config.zoom_level_min}
            maxScale={config.zoom_level_max}
            // Logic to track scale changes
            onTransformed={(ref) => setZoomLevel(ref.state.scale)}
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
                  ...getMarkerScaleVariables(zoomPercent),
                  "--map-rotation": `${mapRotation}deg`,
                  "--wails-draggable": "no-drag",
                  transform: `rotate(${mapRotation}deg)`,
                  transition: "--map-rotation 0.1s linear",
                }}
              >
                {mapData && (
                  <span>
                    <MapImage mapName={mapData.name} />

                    {playersData && (
                      <PlayerLayer players={playersData} config={config} />
                    )}
                    {mapPOIs && (
                      <PoiLayer
                        mapPOIs={mapPOIs}
                        config={config}
                        onSelectCustomPOI={selectCustomPOI}
                      />
                    )}
                  </span>
                )}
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
            User: {config.username}
            <br />
            ZoomLevel: {zoomLevel}
          </div>
        )}
      </div>
    </>
  );
}

export default Map;

const S = {
  mapWrapper:
    "fixed inset-0 flex items-center justify-center z-0 overflow-hidden select-none",
  loadingLabel:
    "text-[10px] font-mono text-emerald-400 font-bold tracking-widest group-hover:text-emerald-300",
  scanline:
    "pointer-events-none absolute inset-0 z-0 bg-[linear-gradient(rgba(18,16,16,0)_50%,rgba(0,0,0,0.1)_50%),linear-gradient(90deg,rgba(255,0,0,0.03),rgba(0,255,0,0.01),rgba(0,0,255,0.03))] bg-size-[100%_3px,3px_100%]",
  grid: "absolute inset-0 z-0 opacity-20 bg-[linear-gradient(to_right,#064e3b_1px,transparent_1px),linear-gradient(to_bottom,#064e3b_1px,transparent_1px)] bg-size-[40px_40px]",
};
