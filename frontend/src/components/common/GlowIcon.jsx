// WebKit rasterizes filtered elements at their layout size, before the map zoom
const SUPERSAMPLING = 10;

export default function GlowIcon({
  src,
  alt,
  color,
  radius,
  rotation = "0deg",
  supersampling = SUPERSAMPLING,
}) {
  const style = {
    position: "absolute",
    left: "50%",
    top: "50%",
    width: `${supersampling * 100}%`,
    height: `${supersampling * 100}%`,
    maxWidth: "none",
    transform: `translate(-50%, -50%) scale(${1 / supersampling}) rotate(${rotation})`,
    filter: `drop-shadow(0px 0px calc(${radius} * ${supersampling}) ${color})`,
  };

  return <img src={src} style={style} alt={alt} />;
}
