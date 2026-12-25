# Fork notes

Upstream `M4elstr0m/TarkovMapTracker` ships only a compiled Windows executable; there is no source tree to patch in place. This fork keeps the upstream files untouched and adds an independent companion in [`web-tracker/`](web-tracker/README.md) that runs the original embedded Wails frontend as a localhost web app on Windows and Linux, with a Windows → Linux screenshot push path for Moonlight setups.

Licensing caveat: upstream is **CC BY-NC-ND 4.0** (NoDerivatives) and its source is not published. Treat this fork as a personal, noncommercial local build; do not open an upstream PR or redistribute a modified package without the author's permission. See [`web-tracker/README.md`](web-tracker/README.md#license--fork-caveat).
