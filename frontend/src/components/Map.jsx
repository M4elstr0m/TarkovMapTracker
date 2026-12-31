import { useState, useRef, useMemo, useCallback, useEffect } from "react";
import { useTranslation } from "react-i18next";
import { TransformWrapper, TransformComponent } from "react-zoom-pan-pinch";
import MapImage from "@components/MapImage";
import PingPanel from "@components/PingPanel";
import PopupLayer from "@components/common/PopupLayer";
import CursorCoordinates from "@components/map/CursorCoordinates";
import DrawingLayer from "@components/map/DrawingLayer";
import FilterPanel from "@components/map/FilterPanel";
import MapControls from "@components/map/MapControls";
import OutdatedNotice from "@components/map/OutdatedNotice";
import MilestoneLayer from "@components/map/MilestoneLayer";
import PlayerLayer from "@components/map/PlayerLayer";
import PoiLayer from "@components/map/PoiLayer";
import RouteLayer from "@components/map/RouteLayer";
import RoutePanel from "@components/map/RoutePanel";
import TimeDisplay from "@components/map/TimeDisplay";
import TrackedIndicators from "@components/map/TrackedIndicators";
import { SetTrackedPOIs } from "@bindings/client/app";
import { useDimensionsSync } from "@/hooks/useDimensionsSync";
import { useMapData } from "@/hooks/useMapData";
import { useRoute } from "@/hooks/useRoute";
import { screenToGame } from "@/utils/coordinates";
import { floorAt, getFloors } from "@/utils/floors";
import { cn } from "@/utils/cn";
import { getMarkerScaleVariables } from "@/utils/markerScale";

const clamp = (value, min, max) => Math.max(min, Math.min(max, value));

// markers shrink as the map zooms in up to here, then keep their screen size
const MARKER_ZOOM_MAX = 10;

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

  // waiting for the click that drops a pin
  const [isPlacingPin, setIsPlacingPin] = useState(false);
  const [placedCoordinates, setPlacedCoordinates] = useState(null);
  const pressedAt = useRef(null);

  useEffect(() => {
    if (!isPlacingPin) return;

    const cancelOnEscape = (e) => {
      if (e.key === "Escape") setIsPlacingPin(false);
    };
    window.addEventListener("keydown", cancelOnEscape);

    return () => window.removeEventListener("keydown", cancelOnEscape);
  }, [isPlacingPin]);

  const findPlayer = () =>
    transformWrapperRef.current?.zoomToElement("player-self");

  // moves the view without touching the zoom
  const centerPlayer = () => {
    const wrapper = transformWrapperRef.current;
    const marker = document.getElementById("player-self");
    if (!wrapper || !marker) return;

    const { wrapperComponent, transformState } = wrapper.instance;
    const view = wrapperComponent.getBoundingClientRect();
    const target = marker.getBoundingClientRect();
    const { positionX, positionY, scale } = transformState;

    wrapper.setTransform(
      positionX + view.x + view.width / 2 - (target.x + target.width / 2),
      positionY + view.y + view.height / 2 - (target.y + target.height / 2),
      scale,
    );
  };

  const selectCustomPOI = useCallback((name) => {
    setSelectedCustomPOIName(name);
    setShowPOICreationOverlay(true);
  }, []);

  const { mapData, mapPOIs, playersData, inGameTime, loadPlayers, loadPOIs } =
    useMapData({
      onPlayerChange: (players) => {
        if (!config.auto_find_player || config.auto_rotate) return;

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
        route.cancel();
        setIsPlacingPin(false);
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

  const { exactWidth, exactHeight } = dimensions;
  const exactSize = useMemo(
    () => ({ width: exactWidth, height: exactHeight }),
    [exactWidth, exactHeight],
  );

  const trackedKeys = useMemo(
    () => config.tracked_pois?.[config.current_map] ?? [],
    [config.tracked_pois, config.current_map],
  );

  const route = useRoute(config, setConfig, mapPOIs);
  const { stopPOIs, currentStop } = route;
  const showRoutePath = !!config.mapdisplayfilter_route_path;

  const isRouteDone = !route.isCreating && route.reached >= route.total;

  // a revisited marker carries every one of its positions in the route
  const stopNumbers = useMemo(() => {
    const numbers = new globalThis.Map();
    if (isRouteDone) return numbers;

    stopPOIs.forEach((poi, i) => {
      const isShown = route.isCreating || showRoutePath || i === route.reached;
      if (!poi || !isShown) return;

      const previous = numbers.get(poi.key);
      numbers.set(poi.key, previous ? `${previous}·${i + 1}` : `${i + 1}`);
    });

    return numbers;
  }, [isRouteDone, stopPOIs, route.isCreating, showRoutePath, route.reached]);

  const routeLegs = useMemo(() => {
    const points = stopPOIs.map((poi) => poi?.coordinates);
    const isShown = route.isCreating || (showRoutePath && !isRouteDone);
    const from = route.isCreating ? 0 : route.reached;
    const self = playersData?.find((player) => player.is_self);

    return {
      walked: isShown ? points.slice(0, from + 1).filter(Boolean) : [],
      ahead: isShown ? points.slice(from).filter(Boolean) : [],
      toNext:
        config.mapdisplayfilter_route_next && self?.valid && currentStop
          ? [self, currentStop.coordinates]
          : [],
    };
  }, [
    stopPOIs,
    route.isCreating,
    route.reached,
    showRoutePath,
    isRouteDone,
    playersData,
    currentStop,
    config.mapdisplayfilter_route_next,
  ]);

  // distances are only shown once a screenshot has located the player
  const distanceOrigin = config.show_distances
    ? playersData?.find((player) => player.is_self && player.valid)
    : undefined;

  // the floor on display belongs to one map, others start on their ground
  const [floorChoice, setFloorChoice] = useState({ map: null, level: null });
  const floor =
    floorChoice.map === config.current_map ? floorChoice.level : null;
  const selectFloor = useCallback(
    (level) => setFloorChoice({ map: config.current_map, level }),
    [config.current_map],
  );

  const self = playersData?.find((player) => player.is_self && player.valid);
  const { game_x: selfX, game_y: selfY, game_z: selfZ } = self ?? {};

  useEffect(() => {
    if (!config.auto_floor || selfY === undefined) return;

    selectFloor(
      floorAt(config.current_map, {
        game_x: selfX,
        game_y: selfY,
        game_z: selfZ,
      }),
    );
  }, [selfX, selfY, selfZ, config.auto_floor, config.current_map, selectFloor]);

  // turns the map so that the player heads up, then centers on them
  useEffect(() => {
    const player = playersData?.find((other) => other.is_self && other.valid);
    if (!config.auto_rotate || !player) return;

    // the player icon points left when unrotated
    setMapRotation(Math.round((((90 - player.r) % 360) + 360) % 360));

    // once the new position and rotation are on screen
    const timer = setTimeout(centerPlayer, 150);
    return () => clearTimeout(timer);
  }, [playersData, config.auto_rotate]);

  const trackedPOIs = useMemo(
    () =>
      Object.values(mapPOIs ?? {})
        .flatMap((poiList) => poiList ?? [])
        .filter((poi) => trackedKeys.includes(poi.key)),
    [mapPOIs, trackedKeys],
  );

  const edgePOIs = useMemo(
    () =>
      currentStop && !trackedPOIs.includes(currentStop)
        ? [...trackedPOIs, currentStop]
        : trackedPOIs,
    [trackedPOIs, currentStop],
  );

  const toggleTracked = useCallback(
    (key) => {
      const keys = trackedKeys.includes(key)
        ? trackedKeys.filter((other) => other !== key)
        : [...trackedKeys, key];

      setConfig((prevConfig) => ({
        ...prevConfig,
        tracked_pois: {
          ...prevConfig.tracked_pois,
          [prevConfig.current_map]: keys,
        },
      }));
      SetTrackedPOIs(config.current_map, keys);
    },
    [trackedKeys, config.current_map, setConfig],
  );

  const rememberPress = (e) => {
    pressedAt.current = { x: e.clientX, y: e.clientY };
  };

  const placePin = (e) => {
    if (!isPlacingPin) return;
    // markers must not react to the click that places a pin on them
    e.stopPropagation();

    const start = pressedAt.current;
    const hasPanned =
      start && Math.hypot(e.clientX - start.x, e.clientY - start.y) >= 5;
    const coordinates = screenToGame(
      containerRef.current,
      e.clientX,
      e.clientY,
      mapData,
      mapRotation,
    );
    if (hasPanned || !coordinates) return;

    setIsPlacingPin(false);
    setSelectedCustomPOIName(null);
    setPlacedCoordinates(coordinates);
    setShowPOICreationOverlay(true);
  };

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
      (MARKER_ZOOM_MAX - config.zoom_level_min),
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
            initialCoordinates={
              selectedCustomPOIName ? undefined : placedCoordinates
            }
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
            route.cancel();
            setIsPlacingPin(!isPlacingPin);
          }}
          isPlacingPin={isPlacingPin}
          routeSlot={
            <RoutePanel
              route={{
                ...route,
                start: () => {
                  setIsPlacingPin(false);
                  route.start();
                },
              }}
              mapName={config.current_map}
            />
          }
          rotation={mapRotation}
          onRotationChange={setMapRotation}
        >
          {mapData && mapPOIs && (
            <FilterPanel
              mapPOIs={mapPOIs}
              config={config}
              setConfig={setConfig}
              floors={getFloors(config.current_map)}
              floor={floor}
              onFloorChange={selectFloor}
            />
          )}
        </MapControls>

        {/* TOP CENTER: TIME DISPLAY */}
        <TimeDisplay time={inGameTime} />

        {self?.outdated && (
          <OutdatedNotice isElsewhere={self.map !== config.current_map} />
        )}

        <TrackedIndicators
          pois={edgePOIs}
          stopNumbers={stopNumbers}
          showNames={config.show_edge_names}
          showAllNames={config.show_all_names}
          player={distanceOrigin}
          nextStopKey={currentStop?.key}
          mapName={config.current_map}
          onSelect={(element) =>
            transformWrapperRef.current?.zoomToElement(element, zoomLevel)
          }
          onUntrack={toggleTracked}
        />

        <CursorCoordinates
          mapRef={containerRef}
          mapData={mapData}
          rotation={mapRotation}
          isPlacing={isPlacingPin}
        />

        <div
          onMouseDownCapture={rememberPress}
          onClickCapture={placePin}
          className={cn(
            "h-[65vh] w-auto border border-gray-300 overflow-visible relative",
            isPlacingPin && "cursor-crosshair [&_*]:!cursor-crosshair",
          )}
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
              // the left button belongs to the pencil while drawing
              allowLeftClickPan: !route.isDrawing,
              allowRightClickPan: route.isDrawing,
            }}
            doubleClick={{ disabled: route.isDrawing || route.isMarking }}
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
                  ...getMarkerScaleVariables(
                    zoomPercent,
                    (config.icon_scale / 100) *
                      Math.min(1, MARKER_ZOOM_MAX / zoomLevel),
                  ),
                  "--map-rotation": `${mapRotation}deg`,
                  "--wails-draggable": "no-drag",
                  transform: `rotate(${mapRotation}deg)`,
                  transition: "--map-rotation 0.1s linear",
                }}
              >
                {mapData && (
                  <span>
                    <MapImage mapName={mapData.name} floor={floor} />

                    {playersData && (
                      <PlayerLayer players={playersData} config={config} />
                    )}
                    <RouteLayer {...routeLegs} />
                    {(route.isDrawing ||
                      route.isMarking ||
                      (!route.isCreating && showRoutePath)) && (
                      <DrawingLayer
                        strokes={route.aheadStrokes}
                        walkedStrokes={route.walkedStrokes}
                        mapData={mapData}
                        size={exactSize}
                        zoomLevel={zoomLevel}
                        rotation={mapRotation}
                        isDrawing={route.isDrawing}
                        onStroke={route.addStroke}
                        onDetached={route.warnDetached}
                      />
                    )}
                    {(route.isDrawing ||
                      route.isMarking ||
                      (!route.isCreating && showRoutePath)) && (
                      <MilestoneLayer
                        milestones={route.milestones}
                        strokes={route.strokes}
                        done={route.done}
                        mapData={mapData}
                        size={exactSize}
                        zoomLevel={zoomLevel}
                        iconScale={config.icon_scale / 100}
                        rotation={mapRotation}
                        isMarking={route.isMarking}
                        onAdd={route.addMilestone}
                        onRemove={route.removeMilestone}
                      />
                    )}
                    {mapPOIs && (
                      <PoiLayer
                        floor={floor}
                        mapPOIs={mapPOIs}
                        config={config}
                        onSelectCustomPOI={selectCustomPOI}
                        trackedKeys={trackedKeys}
                        onToggleTracked={toggleTracked}
                        onPickStop={
                          route.draft?.mode === "stops"
                            ? route.togglePick
                            : undefined
                        }
                        stopNumbers={stopNumbers}
                        currentKey={currentStop?.key}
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
