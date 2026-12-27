/*
 * Browser transport shim for TarkovMapTracker's Wails v3 frontend.
 *
 * When the optional browser server is enabled, the desktop backend serves the
 * same embedded frontend over HTTP. This shim provides the environment object
 * Wails normally injects and forwards server-sent backend events into the
 * Wails runtime dispatcher.
 */
(function () {
  "use strict";

  // Match the native Wails window surface and keep the map wrapper sized in a
  // regular browser tab.
  var style = document.createElement("style");
  style.textContent = [
    "html, body { margin: 0; width: 100%; height: 100%; background: #181a1b; }",
    "#root { height: 100%; }",
    ".map-view { width: 100%; height: 100%; }",
  ].join("\n");
  (document.head || document.documentElement).appendChild(style);

  window._wails = window._wails || {};
  window._wails.environment = { OS: "linux", Arch: "amd64", Debug: false };
  window._wails.flags = window._wails.flags || {};
  window.wails = window.wails || {};
  if (typeof window.wails.invoke !== "function") {
    // Window drag/resize hints have no native window to move in a browser.
    window.wails.invoke = function () {};
  }

  var pending = [];
  var flushing = false;

  function flush() {
    var dispatch = window._wails && window._wails.dispatchWailsEvent;
    if (typeof dispatch !== "function") return;
    flushing = true;
    try {
      while (pending.length) {
        var event = pending.shift();
        try {
          dispatch(event);
        } catch (err) {
          console.error("[tmt-shim] event dispatch failed:", event && event.name, err);
        }
      }
    } finally {
      flushing = false;
    }
  }

  // The bundle attaches dispatchWailsEvent when it evaluates; poll so events
  // queued before that are delivered instead of dropped.
  window.setInterval(flush, 50);

  var source = null;
  var lastSeen = Date.now();

  function connect() {
    if (source) {
      try {
        source.close();
      } catch (err) {}
      source = null;
    }
    lastSeen = Date.now();
    try {
      source = new EventSource("/wails/events");
    } catch (err) {
      console.error("[tmt-shim] could not open event stream:", err);
      return;
    }
    source.onopen = function () {
      lastSeen = Date.now();
    };
    source.onmessage = function (ev) {
      lastSeen = Date.now();
      var msg;
      try {
        msg = JSON.parse(ev.data);
      } catch (err) {
        return;
      }
      if (!msg || typeof msg.name !== "string") return;
      if (msg.name === "tmt:keepalive") return;
      pending.push(msg);
      if (!flushing) flush();
    };
    source.onerror = function () {
      // EventSource reconnects automatically; the watchdog below catches
      // half-open streams that never emit an error event.
    };
  }

  connect();

  function checkConnection() {
    if (document.visibilityState === "hidden") return;
    if (Date.now() - lastSeen > 30000) {
      connect();
    }
  }
  window.setInterval(checkConnection, 5000);
  document.addEventListener("visibilitychange", function () {
    if (document.visibilityState === "visible") checkConnection();
  });
  window.addEventListener("online", connect);
})();
