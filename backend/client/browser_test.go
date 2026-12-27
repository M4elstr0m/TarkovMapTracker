package client

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/M4elstr0m/TarkovMapTracker/backend/coordinates"
)

func TestBrowserBindingMethodIDsMatchGeneratedBindings(t *testing.T) {
	want := map[string]uint32{
		"FetchConfig":              2402639298,
		"ClearLocationHistory":     425479914,
		"FetchCurrentMapPOIs":      3628797536,
		"GetAllPlayersLocation":    397387068,
		"SetInternalMapDimensions": 2484739060,
		"OpenBrowserApp":           370937511,
		"SaveOptBrowserEnabled":    2104206983,
	}
	for name, id := range want {
		if got := browserMethodIDs[name]; got != id {
			t.Errorf("method ID for %s = %d; want %d", name, got, id)
		}
	}
}

func TestBrowserHandlerServesIndexAndShim(t *testing.T) {
	dist := fstest.MapFS{
		"index.html":    {Data: []byte("<!doctype html><html><head><title>x</title></head><body>ok</body></html>")},
		"wails-shim.js": {Data: []byte("console.log('shim');")},
		"assets/app.js": {Data: []byte("console.log('app');")},
	}
	h, err := newBrowserHandler(&App{}, dist)
	if err != nil {
		t.Fatal(err)
	}

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:17321/", nil)
	req.RemoteAddr = "127.0.0.1:5000"
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("index status = %d; want 200", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), `<script src="/wails-shim.js"></script></head>`) {
		t.Fatalf("index did not inject browser shim: %s", rec.Body.String())
	}

	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "http://127.0.0.1:17321/assets/app.js", nil)
	req.RemoteAddr = "127.0.0.1:5000"
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || rec.Body.String() != "console.log('app');" {
		t.Fatalf("asset response = %d %q", rec.Code, rec.Body.String())
	}
}

func TestBrowserBindingCallDispatch(t *testing.T) {
	dist := fstest.MapFS{"index.html": {Data: []byte("<html><head></head><body></body></html>")}}
	h, err := newBrowserHandler(&App{}, dist)
	if err != nil {
		t.Fatal(err)
	}
	oldW, oldH := coordinates.MapWidthOnDisplay, coordinates.MapHeightOnDisplay
	defer func() {
		coordinates.MapWidthOnDisplay, coordinates.MapHeightOnDisplay = oldW, oldH
	}()

	payload := map[string]any{
		"object": 0,
		"method": 0,
		"args": map[string]any{
			"call-id":  "test-call",
			"methodID": browserMethodIDs["SetInternalMapDimensions"],
			"args":     []int{800, 600},
		},
	}
	body, _ := json.Marshal(payload)
	req := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:17321/wails/runtime", strings.NewReader(string(body)))
	req.RemoteAddr = "127.0.0.1:5000"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("binding call status = %d body = %s", rec.Code, rec.Body.String())
	}
	if coordinates.MapWidthOnDisplay != 800 || coordinates.MapHeightOnDisplay != 600 {
		t.Fatalf("dimensions = %dx%d; want 800x600", coordinates.MapWidthOnDisplay, coordinates.MapHeightOnDisplay)
	}

	bad := `{"object":0,"method":0,"args":{"call-id":"x","methodID":1,"args":[]}}`
	req = httptest.NewRequest(http.MethodPost, "http://127.0.0.1:17321/wails/runtime", strings.NewReader(bad))
	req.RemoteAddr = "127.0.0.1:5000"
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("unknown binding status = %d; want 422", rec.Code)
	}
	var errResp map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &errResp); err != nil {
		t.Fatalf("decode error response: %v", err)
	}
	if errResp["kind"] != "RuntimeError" {
		t.Fatalf("error kind = %q; want RuntimeError", errResp["kind"])
	}
}
