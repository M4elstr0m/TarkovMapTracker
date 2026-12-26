import { useEffect, useRef } from "react";
import { Events } from "@wailsio/runtime";

export function useWailsEvent(eventName, handler) {
  const handlerRef = useRef(handler);

  useEffect(() => {
    handlerRef.current = handler;
  });

  useEffect(
    // 2. Setup the Listener
    // 3. Cleanup: Stop listening when component unmounts
    () => Events.On(eventName, (event) => handlerRef.current(event)),
    [eventName],
  );
}
