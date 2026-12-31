const round = (value) => Math.round(value * 10) / 10;

// position under the pointer in the map's own pixels, undoing zoom and rotation
export function screenToMap(element, clientX, clientY, rotation) {
  const rect = element.getBoundingClientRect();
  // offsetWidth is rounded to a whole pixel, which the map zoom then magnifies
  const style = getComputedStyle(element);
  const width = parseFloat(style.width) || element.offsetWidth;
  const height = parseFloat(style.height) || element.offsetHeight;
  const angle = (rotation * Math.PI) / 180;
  const cos = Math.cos(angle);
  const sin = Math.sin(angle);

  // the bounding box of a rotated element grows, its center stays put
  const scale =
    rect.width / (width * Math.abs(cos) + height * Math.abs(sin) || 1);
  const dx = (clientX - rect.left - rect.width / 2) / scale;
  const dy = (clientY - rect.top - rect.height / 2) / scale;

  const x = dx * cos + dy * sin + width / 2;
  const y = dy * cos - dx * sin + height / 2;

  return { u: x / width, v: y / height };
}

// inverse of Convert() in backend/coordinates/coordinates.go
export function screenToGame(element, clientX, clientY, mapData, rotation) {
  if (!element || !mapData || !element.offsetWidth) return null;

  const { u, v } = screenToMap(element, clientX, clientY, rotation);
  if (u < 0 || u > 1 || v < 0 || v > 1) return null;

  return mapToGame({ u, v }, mapData);
}

export function mapToGame({ u, v }, mapData) {
  const { xmin, xmax, zmin, zmax } = mapData;
  const xdis = Math.abs(xmax - xmin);
  const zdis = Math.abs(zmax - zmin);

  const [x, z] = {
    90: [xmin + (1 - v) * xdis, zmin + (1 - u) * zdis],
    180: [xmax - u * xdis, zmin + v * zdis],
    270: [xmax - (1 - v) * xdis, zmin + u * zdis],
  }[mapData.coordinates_rotation];

  return [round(x), round(z)];
}

export function gameToMap(x, z, mapData) {
  const { xmin, xmax, zmin, zmax } = mapData;
  const xdis = Math.abs(xmax - xmin);
  const zdis = Math.abs(zmax - zmin);

  const [u, v] = {
    90: [1 - (z - zmin) / zdis, 1 - (x - xmin) / xdis],
    180: [(xmax - x) / xdis, (z - zmin) / zdis],
    270: [(z - zmin) / zdis, 1 - (xmax - x) / xdis],
  }[mapData.coordinates_rotation];

  return { u, v };
}

// flat distance in game meters, a marker key ends with its game coordinates
export function distanceTo(player, poi) {
  if (!player || !poi) return null;

  const [x, z] = poi.key.slice(poi.key.lastIndexOf(":") + 1).split(",");

  return Math.round(Math.hypot(x - player.game_x, z - player.game_z));
}
