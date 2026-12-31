import { useState, useEffect } from "react";
import { SetInternalMapDimensions } from "@bindings/client/app";

const STABILIZATION_DELAY_MS = 200; // 200ms delay before converting everything

export function useDimensionsSync(elementRef, onSynced) {
  const [dimensions, setDimensions] = useState({
    width: 0,
    height: 0,
    exactWidth: 0,
    exactHeight: 0,
  });

  // the observer is only watching "map-view" because of containerRef
  useEffect(() => {
    if (!elementRef.current) return;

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

        setDimensions({
          width: wRounded,
          height: hRounded,
          exactWidth: width,
          exactHeight: height,
        });

        if (stabilizationTimer) clearTimeout(stabilizationTimer);

        stabilizationTimer = setTimeout(() => {
          const thisRequestId = ++requestId;
          const isCurrent = () => thisRequestId === requestId;

          SetInternalMapDimensions(wRounded, hRounded)
            .then(() => {
              if (isCurrent()) onSynced(isCurrent);
            })
            .catch((err) => {
              console.error("Failed to update backend dimensions:", err);
            });
        }, STABILIZATION_DELAY_MS);
      }
    });

    // Start observing the element
    resizeObserver.observe(elementRef.current);

    // Cleanup on unmount
    return () => {
      resizeObserver.disconnect();
      if (stabilizationTimer) clearTimeout(stabilizationTimer);
    };
  }, [elementRef, onSynced]);

  return dimensions;
}
