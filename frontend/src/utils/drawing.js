// quadratic curves through the midpoints: smooth, and never overshooting
export function strokePath(points) {
  if (!points.length) return "";

  const [first, ...others] = points;
  let d = `M ${first.x} ${first.y}`;

  for (let i = 0; i < others.length - 1; i++) {
    const { x, y } = others[i];
    d += ` Q ${x} ${y} ${(x + others[i + 1].x) / 2} ${(y + others[i + 1].y) / 2}`;
  }

  const last = points.at(-1);
  return `${d} L ${last.x} ${last.y}`;
}

const offsetFromSegment = (p, a, b) => {
  const dx = b.x - a.x;
  const dy = b.y - a.y;
  const ratio = Math.max(
    0,
    Math.min(
      1,
      ((p.x - a.x) * dx + (p.y - a.y) * dy) / (dx * dx + dy * dy || 1),
    ),
  );

  return Math.hypot(p.x - a.x - ratio * dx, p.y - a.y - ratio * dy);
};

// Ramer-Douglas-Peucker, drops the points a stroke looks the same without
export function simplify(points, tolerance) {
  if (points.length < 3) return points;

  let farthest = 0;
  let offset = 0;
  for (let i = 1; i < points.length - 1; i++) {
    const other = offsetFromSegment(points[i], points[0], points.at(-1));
    if (other > offset) {
      farthest = i;
      offset = other;
    }
  }

  if (offset <= tolerance) return [points[0], points.at(-1)];

  return [
    ...simplify(points.slice(0, farthest + 1), tolerance).slice(0, -1),
    ...simplify(points.slice(farthest), tolerance),
  ];
}

export function drawingLength(strokes) {
  let length = 0;
  for (const stroke of strokes) {
    for (let i = 2; i < stroke.length; i += 2) {
      length += Math.hypot(
        stroke[i] - stroke[i - 2],
        stroke[i + 1] - stroke[i - 1],
      );
    }
  }

  return Math.round(length);
}

const CURVE_SAMPLES = 8;

// the curve strokePath draws, as points
function flatten(points) {
  if (points.length < 3) return points;

  const flat = [points[0]];
  for (let i = 1; i < points.length - 1; i++) {
    const from = flat.at(-1);
    const control = points[i];
    const to = {
      x: (control.x + points[i + 1].x) / 2,
      y: (control.y + points[i + 1].y) / 2,
    };
    for (let step = 1; step <= CURVE_SAMPLES; step++) {
      const t = step / CURVE_SAMPLES;
      const rest = 1 - t;
      flat.push({
        x: rest * rest * from.x + 2 * rest * t * control.x + t * t * to.x,
        y: rest * rest * from.y + 2 * rest * t * control.y + t * t * to.y,
      });
    }
  }
  flat.push(points.at(-1));

  return flat;
}

// closest spot to p on any of the lines, with its distance
export function snapToLines(p, lines) {
  let best = null;

  for (const line of lines) {
    const flat = flatten(line);
    for (let i = 1; i < flat.length; i++) {
      const a = flat[i - 1];
      const dx = flat[i].x - a.x;
      const dy = flat[i].y - a.y;
      const ratio = Math.max(
        0,
        Math.min(
          1,
          ((p.x - a.x) * dx + (p.y - a.y) * dy) / (dx * dx + dy * dy || 1),
        ),
      );
      const x = a.x + ratio * dx;
      const y = a.y + ratio * dy;
      const distance = Math.hypot(p.x - x, p.y - y);
      if (!best || distance < best.distance) best = { x, y, distance };
    }
  }

  return best;
}

// milestones whose part of the drawing was undone go with it
export function milestonesOn(milestones, strokes) {
  const lines = strokes.map((stroke) =>
    Array.from({ length: stroke.length / 2 }, (_, i) => ({
      x: stroke[2 * i],
      y: stroke[2 * i + 1],
    })),
  );

  return milestones.filter(
    ([x, y]) => snapToLines({ x, y }, lines)?.distance < 5,
  );
}

// distance along the line of the spot closest to p
const distanceAlong = (p, line) => {
  let best = { offset: Infinity, along: 0 };
  let walked = 0;

  for (let i = 1; i < line.length; i++) {
    const a = line[i - 1];
    const dx = line[i].x - a.x;
    const dy = line[i].y - a.y;
    const ratio = Math.max(
      0,
      Math.min(
        1,
        ((p.x - a.x) * dx + (p.y - a.y) * dy) / (dx * dx + dy * dy || 1),
      ),
    );
    const length = Math.hypot(dx, dy);
    const offset = Math.hypot(p.x - a.x - ratio * dx, p.y - a.y - ratio * dy);
    if (offset < best.offset) {
      best = { offset, along: walked + ratio * length };
    }
    walked += length;
  }

  return best.along;
};

// the part of the line between two distances, walked backwards when from > to
const slice = (line, from, to) => {
  const [low, high] = from < to ? [from, to] : [to, from];
  const points = [];
  let walked = 0;

  for (let i = 1; i < line.length; i++) {
    const a = line[i - 1];
    const b = line[i];
    const length = Math.hypot(b.x - a.x, b.y - a.y);
    const at = (distance) => {
      const ratio = length ? (distance - walked) / length : 0;
      return { x: a.x + ratio * (b.x - a.x), y: a.y + ratio * (b.y - a.y) };
    };
    const end = walked + length;

    if (end >= low && walked <= high) {
      if (!points.length) points.push(at(Math.max(low, walked)));
      points.push(at(Math.min(high, end)));
    }
    walked = end;
  }

  if (from > to) points.reverse();

  return points.flatMap(({ x, y }) => [x, y]);
};

// splits a drawing into what was walked and what is left, going from one
// milestone to the next only along the drawn line
export function drawnLegs(strokes, milestones, reached) {
  if (!reached) return { walked: [], ahead: strokes };

  const line = strokes.flatMap((stroke) =>
    Array.from({ length: stroke.length / 2 }, (_, i) => ({
      x: stroke[2 * i],
      y: stroke[2 * i + 1],
    })),
  );
  const stops = [
    0,
    ...milestones.map(([x, y]) => distanceAlong({ x, y }, line)),
    Infinity,
  ];
  const total = line.reduce(
    (sum, p, i) =>
      i ? sum + Math.hypot(p.x - line[i - 1].x, p.y - line[i - 1].y) : 0,
    0,
  );
  stops[stops.length - 1] = total;

  const legs = stops
    .slice(1)
    .map((to, i) => slice(line, stops[i], to))
    .map((leg) => (leg.length >= 4 ? leg : []));

  return {
    walked: legs.slice(0, reached).filter((leg) => leg.length),
    ahead: legs.slice(reached).filter((leg) => leg.length),
  };
}
