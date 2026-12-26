const distance = (a, b) => Math.hypot(b.x - a.x, b.y - a.y);

// Fonction pour calculer les points de contrôle (Tension de la courbe)
const getControlPoints = (p0, p1, p2, t = 0.2) => {
  const d01 = distance(p0, p1);
  const d12 = distance(p1, p2);
  const fa = (t * d01) / (d01 + d12);
  const fb = (t * d12) / (d01 + d12);
  return {
    cp1: { x: p1.x + fa * (p0.x - p2.x), y: p1.y + fa * (p0.y - p2.y) },
    cp2: { x: p1.x - fb * (p0.x - p2.x), y: p1.y - fb * (p0.y - p2.y) },
  };
};

export function buildSmoothPath(points) {
  if (points.length < 2) return "";

  let d = `M ${points[0].x} ${points[0].y}`;

  for (let i = 0; i < points.length - 1; i++) {
    const p0 = points[i - 1] || points[i];
    const p1 = points[i];
    const p2 = points[i + 1];
    const p3 = points[i + 2] || p2;

    const cp1 = getControlPoints(p0, p1, p2).cp2;
    const cp2 = getControlPoints(p1, p2, p3).cp1;

    // C cp1x cp1y, cp2x cp2y, destX destY
    d += ` C ${cp1.x} ${cp1.y}, ${cp2.x} ${cp2.y}, ${p2.x} ${p2.y}`;
  }

  return d;
}
