import { useState, useEffect } from "react";
import { Toaster } from "react-hot-toast";
import Footer from "@components/Footer";
import Map from "@components/Map";
import LoadingScreen from "@components/LoadingScreen";
import StartupOverlay from "@components/StartupOverlay";
import { GetVersionInfo, FetchConfig } from "@bindings/client/app";
import i18n, { SUPPORTED_LOCALES } from "../i18n";

function App() {
  const [config, setConfig] = useState(null);
  const [versionInfo, setVersionInfo] = useState(null);
  const [showOverlay, setShowOverlay] = useState(true);
  const [isLoadingScreenTimeoutOver, setIsLoadingScreenTimeoutOver] =
    useState(false);

  useEffect(() => {
    FetchConfig()
      .then((cfg) => {
        setConfig(cfg);
        if (cfg?.locale && SUPPORTED_LOCALES.includes(cfg.locale)) {
          i18n.changeLanguage(cfg.locale);
        }
      })
      .catch((err) => console.error("Config fetch error:", err));

    GetVersionInfo()
      .then((data) => {
        setVersionInfo(data);
      })
      .catch((err) => console.error("Version Info fetch error:", err));
  }, []);

  if (!versionInfo || !config || !isLoadingScreenTimeoutOver) {
    // LOCKED FOR TESTING
    return (
      <>
        <LoadingScreen onFinished={setIsLoadingScreenTimeoutOver} />
      </>
    );
  }

  return (
    <div className="container overflow-hidden">
      <Toaster
        position="top-center"
        reverseOrder={false}
        toastOptions={{
          duration: 2500,
          className: "font-mono border border-emerald-900/40", // Adds your custom font class
          style: {
            borderRadius: "0px",
            background: "#000",
            color: "#10b981",
            border: "1px solid #064e3b",
            fontSize: "10px",
            letterSpacing: "0.2em",
          },
          error: {
            style: {
              borderColor: "#064e3b", // Keep error red, or stay emerald for "hacker" feel
            },
          },
        }}
      />

      {showOverlay && (
        <StartupOverlay
          versionInfo={versionInfo}
          setOverlayVisibility={setShowOverlay}
        />
      )}

      <div>
        <Map config={config} setConfig={setConfig} />
      </div>

      <Footer config={config} setConfig={setConfig} />

      <style jsx>{scrollbarStyles}</style>
    </div>
  );
}

export default App;

const scrollbarStyles = `
    .custom-scrollbar::-webkit-scrollbar { width: 4px; }
    .custom-scrollbar::-webkit-scrollbar-track { background: rgba(6, 78, 59, 0.1); }
    .custom-scrollbar::-webkit-scrollbar-thumb { background: #10b981; }
`;
