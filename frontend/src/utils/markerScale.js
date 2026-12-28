// Each pair is [size when fully zoomed out, size when fully zoomed in]
const MARKER_SCALES = {
  // export settings to config.go ??
  extract: { size: [10, 3], gap: [0.6, 0.4], dropShadow: [3, 0.5] },
  custom: { size: [10, 3], gap: [0.2, 0.1], dropShadow: [3, 0.5] },
  label: { size: [8, 3], gap: [0.6, 0.4] },
  loot: { size: [8, 1], gap: [0.6, 0.4] },
  location: { size: [9, 2.7] },

  // export settings to config.go ??
  self: { size: [28, 3], gap: [2.5, 0.2], dropShadow: [2.5, 0.3] },
  friendly: { size: [20, 2], gap: [2.5, 0.2], dropShadow: [2.5, 0.3] },

  "self-history": { size: [14, 2] },
  "friendly-history": { size: [12, 1] },
  "history-path": { stroke: [2, 0.3] },
};

const POI_VARIANTS = ["extract", "custom", "label", "loot", "location"];

// POIs are laid out at this size and scaled down, because WebKit snaps small
// layout boxes to whole pixels before the map zoom magnifies them
export const POI_BASE_SIZE = 100;

const interpolate = ([from, to], ratio) => from - ratio * (from - to);

export const scaleVar = (variant, property) => `var(--${variant}-${property})`;

function toPoiVariables(variant, { size, ...others }) {
  const scale = size / POI_BASE_SIZE;

  return [
    [`--${variant}-scale`, scale],
    ...Object.entries(others).map(([property, value]) => [
      `--${variant}-${property}`,
      `${value / scale}px`,
    ]),
  ];
}

export function getMarkerScaleVariables(zoomPercent, userScale = 1) {
  return Object.fromEntries(
    Object.entries(MARKER_SCALES).flatMap(([variant, properties]) => {
      const values = Object.fromEntries(
        Object.entries(properties).map(([property, range]) => [
          property,
          interpolate(range, zoomPercent) * userScale,
        ]),
      );

      if (POI_VARIANTS.includes(variant)) {
        return toPoiVariables(variant, values);
      }

      return Object.entries(values).map(([property, value]) => [
        `--${variant}-${property}`,
        `${value}px`,
      ]);
    }),
  );
}

export const COUNTER_MAP_ROTATION = "rotate(calc(-1 * var(--map-rotation)))";
