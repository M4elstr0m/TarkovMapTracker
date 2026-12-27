import { useState, useEffect, useCallback } from "react";
import {
  FetchCurrentGlobalMapData,
  GetAllPlayersLocation,
  FetchCurrentMapPOIs,
} from "@bindings/client/app";
import { useWailsEvent } from "@/hooks/useWailsEvent";

const always = () => true;

const load = (fetcher, setter, label, isCurrent = always) =>
  fetcher()
    .then((data) => {
      if (isCurrent()) setter(data);
    })
    .catch((err) => console.error(`${label} fetch error:`, err));

export function useMapData({ onPlayerChange, onMapChange }) {
  const [mapData, setMapData] = useState(null);
  const [mapPOIs, setMapPOIs] = useState(null);
  const [playersData, setPlayersData] = useState(null);
  const [inGameTime, setInGameTime] = useState(null);

  const loadMapData = useCallback(
    () => load(FetchCurrentGlobalMapData, setMapData, "Map"),
    [],
  );
  const loadPlayers = useCallback(
    (isCurrent) =>
      load(GetAllPlayersLocation, setPlayersData, "Player", isCurrent),
    [],
  );
  const loadPOIs = useCallback(
    (isCurrent) => load(FetchCurrentMapPOIs, setMapPOIs, "POIs", isCurrent),
    [],
  );

  // Initial fetch for static data & initial data
  useEffect(() => {
    loadMapData();
  }, [loadMapData]);

  // event listeners
  useWailsEvent("tmt:map:player-change", (event) => {
    setPlayersData(event.data);
    onPlayerChange(event.data);
  });

  useWailsEvent("tmt:map:time-change", (event) => setInGameTime(event.data));

  useWailsEvent("tmt:map:map-change", (event) => {
    onMapChange(event.data);
    loadMapData();
    loadPlayers();
    loadPOIs();
  });

  useWailsEvent("tmt:map:fetch-pois", () => loadPOIs());
  useWailsEvent("tmt:map:fetch-players", () => loadPlayers());

  return {
    mapData,
    mapPOIs,
    playersData,
    inGameTime,
    loadPlayers,
    loadPOIs,
  };
}
