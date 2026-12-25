/*
 * Browser transport shim for TarkovMapTracker's embedded Wails v3 frontend.
 *
 * The original frontend bundle already contains the Wails JS runtime: binding
 * calls POST to /wails/runtime (handled by the Go server) and backend events
 * arrive through window._wails.dispatchWailsEvent. This script only provides
 * the environment object Wails normally injects and pumps events from the
 * server's SSE stream into the runtime's dispatcher.
 */
(function () {
  "use strict";

  // Wails paints its native window with the dark app background and injects
  // the core runtime before the bundle. In a browser tab we provide the same
  // base surface here. The embedded map-view has no explicit size in the
  // bundled CSS; filling its wrapper keeps it aligned with the ResizeObserver
  // dimensions the backend uses for marker projection.
  var style = document.createElement("style");
  style.textContent = [
    "html, body { margin: 0; width: 100%; height: 100%; background: #1a1a1a; }",
    "#root { height: 100%; }",
    ".map-view { width: 100%; height: 100%; }",
  ].join("\n");
  (document.head || document.documentElement).appendChild(style);

  window._wails = window._wails || {};
  window._wails.environment = { OS: "linux", Arch: "amd64", Debug: false };
  window._wails.flags = window._wails.flags || {};
  window.wails = window.wails || {};
  if (typeof window.wails.invoke !== "function") {
    // The runtime calls this for window drag/resize hints. A browser tab has
    // no native window to drag, so acknowledge and ignore them.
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

  // The bundle defines window._wails.dispatchWailsEvent when it evaluates.
  // Poll briefly so events queued before that are delivered, not dropped.
  window.setInterval(flush, 50);

  try {
    var source = new EventSource("/wails/events");
    source.onmessage = function (ev) {
      var msg;
      try {
        msg = JSON.parse(ev.data);
      } catch (err) {
        return;
      }
      if (!msg || typeof msg.name !== "string") return;
      pending.push(msg);
      if (!flushing) flush();
    };
    // EventSource reconnects automatically; no custom error handling needed.
  } catch (err) {
    console.error("[tmt-shim] could not open event stream:", err);
  }
})();
