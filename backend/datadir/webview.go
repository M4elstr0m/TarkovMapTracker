package datadir

import (
	"os"
	"path/filepath"
	"runtime"
)

// RedirectWebKit makes WebKitGTK store its files in dir. GLib reads these
// variables once, so the returned function can put them back once the app has
// started, for the browser and file manager we launch to keep their own.
func RedirectWebKit(dir string) (restore func()) {
	if runtime.GOOS != "linux" {
		return func() {}
	}

	variables := map[string]string{
		"XDG_DATA_HOME":  filepath.Join(dir, "webview", "data"),
		"XDG_CACHE_HOME": filepath.Join(dir, "webview", "cache"),
	}

	var restores []func()
	for name, value := range variables {
		previous, wasSet := os.LookupEnv(name)
		os.Setenv(name, value)

		restores = append(restores, func() {
			if wasSet {
				os.Setenv(name, previous)
			} else {
				os.Unsetenv(name)
			}
		})
	}

	return func() {
		for _, restore := range restores {
			restore()
		}
	}
}
