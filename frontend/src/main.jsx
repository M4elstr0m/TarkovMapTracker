import React from "react";
import ReactDOM from "react-dom/client";
import App from "@pages/App";
import "./i18n";

// this prevents the default right click context-menu
window.addEventListener(
  "contextmenu",
  (e) => {
    e.preventDefault();
  },
  false,
);

ReactDOM.createRoot(document.getElementById("root")).render(
  <React.StrictMode>
    <App />
  </React.StrictMode>,

  // <Homepage />
);
