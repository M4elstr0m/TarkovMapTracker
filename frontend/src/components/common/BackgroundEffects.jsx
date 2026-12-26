function BackgroundEffects() {
  return (
    <>
      <div className={S.scanline} />
      <div className={S.grid} />
    </>
  );
}

export default BackgroundEffects;

const S = {
  scanline:
    "pointer-events-none absolute inset-0 z-50 bg-[linear-gradient(rgba(18,16,16,0)_50%,rgba(0,0,0,0.1)_50%),linear-gradient(90deg,rgba(255,0,0,0.03),rgba(0,255,0,0.01),rgba(0,0,255,0.03))] bg-size-[100%_3px,3px_100%]",
  grid: "absolute inset-0 opacity-10 bg-[linear-gradient(to_right,#064e3b_1px,transparent_1px),linear-gradient(to_bottom,#064e3b_1px,transparent_1px)] bg-size-[40px_40px]",
};
