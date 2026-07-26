import React, { useState, useEffect } from "react";

// Static variable to ensure the 5s timer doesn't reset if App re-renders during fetch
let hasTimeoutFinished = false;

const LoadingScreen = ({ onFinished }) => {
  const [dots, setDots] = useState("\u00A0\u00A0\u00A0");
  const [isClosing, setIsClosing] = useState(false);

  useEffect(() => {
    // If already done, don't show timer again
    if (hasTimeoutFinished) {
      onFinished(true);
      return;
    }

    const timer = setTimeout(() => {
      setIsClosing(true); // Trigger transition

      // Wait for the CSS transition (600ms) to finish before unmounting
      setTimeout(() => {
        hasTimeoutFinished = true;
        onFinished(true);
      }, 600);
    }, 2000); // 2 second stay

    return () => clearTimeout(timer);
  }, [onFinished]);

  // Dots Animation logic
  useEffect(() => {
    const interval = setInterval(() => {
      setDots((prev) => {
        const dotCount = prev.replace(/\u00A0/g, "").length;
        return dotCount < 3
          ? ".".repeat(dotCount + 1).padEnd(3, "\u00A0")
          : "\u00A0\u00A0\u00A0";
      });
    }, 500);
    return () => clearInterval(interval);
  }, []);

  return (
    <div
      className={`${S.layout.wrapper} ${isClosing ? "opacity-0" : "opacity-100"}`}
    >
      {/* Background Visuals */}
      <div className={S.effects.scanline} />
      <div className={S.effects.grid} />

      {/* Main Container */}
      <div
        className={`
                ${S.layout.container} 
                ${isClosing ? S.variants.containerClosing : S.variants.containerOpen}
            `}
      >
        {/* Corner Accents */}
        <div className={S.decor.cornerTL} />
        <div className={S.decor.cornerBR} />
        <div className={S.decor.cornerTR} />
        <div className={S.decor.cornerBL} />

        {/* Header Info */}
        <div
          className={`${S.layout.header} ${isClosing ? "opacity-0" : "opacity-70"}`}
        >
          <div className="flex flex-col">
            <span>UPLINK: ACTIVE</span>
            <span className={S.text.nodeId}>NODE: 0x77-BTR</span>
          </div>
          <div className="text-right flex flex-col">
            <span>SIG: 144.800 MHz</span>
            <span className={`${S.text.nodeId} animate-pulse`}>
              ENCRYPTION: AES-256
            </span>
          </div>
        </div>

        {/* Main Content Area */}
        <div
          className={`
                    ${S.layout.contentMain} 
                    ${isClosing ? "opacity-0 transform translate-y-4" : "opacity-100"}
                `}
        >
          <div className="text-center">
            <h1 className={S.text.title}>TARKOV MAP TRACKER</h1>
            <h2 className={S.text.statusSub}>BY M4ELSTR0M</h2>
            <div className={S.text.statusSub}>
              <span
                className={`${isClosing ? "hidden" : "animate-ping"} h-2 w-2 rounded-full bg-emerald-500`}
              />
              {isClosing
                ? "UPLINK SECURED - REDIRECTING"
                : "SCANNING SECTOR 7-B"}
            </div>
          </div>

          {/* Loading Bar Section */}
          <div className="w-full max-w-2xl space-y-4">
            <div className={S.text.loadingMeta}>
              <span>Data Stream...</span>
              <span>{isClosing ? "100% VERIFIED" : "88% Verified"}</span>
            </div>
            <div className={S.decor.barContainer}>
              <div
                className={`
                                ${S.decor.barFill} 
                                ${isClosing ? "w-full" : "animate-[loading_3s_infinite]"}
                            `}
              />
            </div>
            <p className={S.text.decryptionMsg}>
              {isClosing
                ? "DECRYPTION COMPLETE"
                : `ESTABLISHING SECURE CHANNEL${dots}`}
            </p>
          </div>
        </div>

        {/* Footer Technical Metadata */}
        <div
          className={`${S.layout.footer} ${isClosing ? "opacity-0" : "opacity-40"}`}
        >
          <div className={S.decor.footerCell}>
            LAT: 48.8574° N<br />
            LON: 02.2958° E
          </div>
          <div className={`${S.decor.footerCell} text-center border-r`}>
            SIGNAL STRENGTH: 94%
            <br />
            PACKET LOSS: 0.002%
          </div>
          <div className="text-right pr-2">
            CAUTION: PROTOCOL 12-B IN EFFECT
            <br />
            SCANNING FOR TRACKERS... OK.
          </div>
        </div>
      </div>

      <style jsx>{keyframes}</style>
    </div>
  );
};

export default LoadingScreen;

const S = {
  layout: {
    wrapper:
      "fixed inset-0 bg-[#060606] flex py-27 px-16 items-center justify-center font-mono text-emerald-500 overflow-hidden z-99999 transition-opacity duration-700 select-none",
    container:
      "relative w-full max-w-4xl h-125 p-12 border border-emerald-900/40 bg-black/60 backdrop-blur-md flex flex-col justify-between transition-all duration-500 ease-in-out",
    header:
      "flex justify-between text-xs tracking-[0.3em] uppercase font-bold transition-opacity duration-300",
    contentMain:
      "flex flex-col items-center justify-center space-y-10 transition-all duration-300",
    footer:
      "grid grid-cols-3 text-[9px] uppercase tracking-tighter transition-opacity duration-300",
  },
  effects: {
    scanline:
      "pointer-events-none absolute inset-0 z-50 bg-[linear-gradient(rgba(18,16,16,0)_50%,rgba(0,0,0,0.1)_50%),linear-gradient(90deg,rgba(255,0,0,0.03),rgba(0,255,0,0.01),rgba(0,0,255,0.03))] bg-size-[100%_3px,3px_100%]",
    grid: "absolute inset-0 opacity-10 bg-[linear-gradient(to_right,#064e3b_1px,transparent_1px),linear-gradient(to_bottom,#064e3b_1px,transparent_1px)] bg-size-[40px_40px]",
  },
  decor: {
    cornerTL:
      "absolute -top-0.5 -left-0.5 w-12 h-12 border-t-2 border-l-2 border-emerald-500",
    cornerBR:
      "absolute -bottom-0.5 -right-0.5 w-12 h-12 border-b-2 border-r-2 border-emerald-500",
    cornerTR:
      "absolute -top-0.5 -right-0.5 w-4 h-4 border-t-2 border-r-2 border-emerald-900/50",
    cornerBL:
      "absolute -bottom-0.5 -left-0.5 w-4 h-4 border-b-2 border-l-2 border-emerald-900/50",
    barContainer:
      "w-full h-2 bg-emerald-900/20 border border-emerald-900/50 overflow-hidden relative",
    barFill: "h-full bg-emerald-500 shadow-[0_0_15px_#10b981]",
    footerCell: "border-l border-emerald-900/50 pl-2",
  },
  text: {
    title:
      "text-5xl md:text-6xl tracking-wider mb-2 text-emerald-400 drop-shadow-[0_0_15px_rgba(52,211,153,0.3)]",
    statusSub:
      "flex items-center justify-center gap-2 opacity-50 text-sm tracking-widest",
    loadingMeta:
      "flex justify-between text-[10px] tracking-widest uppercase opacity-60",
    decryptionMsg:
      "text-center text-xs tracking-[0.5em] opacity-40 uppercase whitespace-pre",
    nodeId: "text-[10px] text-emerald-700",
  },
  variants: {
    containerOpen: "scale-100 opacity-100",
    containerClosing: "scale-x-0 scale-y-[0.05] opacity-0 blur-sm",
  },
};

const keyframes = `
    @keyframes loading {
        0% { width: 0%; transform: translateX(-100%); }
        50% { width: 70%; transform: translateX(20%); }
        100% { width: 100%; transform: translateX(100%); }
    }
`;
