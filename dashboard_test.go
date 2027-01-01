package xrayhq

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// Every page must show its own content. They all define a "content" template,
// so parsing them as one set once made each page render the last one.
func TestDashboardPagesRenderTheirOwnContent(t *testing.T) {
	cfg := DefaultConfig()
	col := NewCollector(cfg)
	srv := NewDashboardServer(col, cfg)
	for path, want := range map[string]string{"/": "Routes Overview", "/live": "Live Tail</h2>", "/alerts": "Alerts</h2>", "/system": "System Overview"} {
		w := httptest.NewRecorder()
		srv.Handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
		body := w.Body.String()
		if w.Code != 200 || strings.Contains(body, "Template error") || !strings.Contains(body, want) {
			t.Errorf("%s: status %d, wanted %q", path, w.Code, want)
		}
		if path != "/system" && strings.Contains(body, "System Overview") {
			t.Errorf("%s shows the System page", path)
		}
	}
}

// Plain net/http has no adapter, so the route name must come from ServeMux.
func TestPlainHTTPRoutesKeepTheirNames(t *testing.T) {
	cfg := DefaultConfig()
	col := NewCollector(cfg)
	mux := http.NewServeMux()
	ok := func(w http.ResponseWriter, r *http.Request) {}
	mux.HandleFunc("GET /users/{id}", ok)
	mux.HandleFunc("/orders", ok)
	h := coreMiddleware(col, cfg, mux)
	for _, p := range []string{"/users/1", "/users/2", "/orders"} {
		h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, p, nil))
	}
	for _, want := range []string{"/users/{id}", "/orders"} {
		if col.GetRoute("GET", want) == nil {
			t.Errorf("route %q is missing", want)
		}
	}
	if n := len(col.GetRoutes()); n != 2 {
		t.Errorf("got %d routes, want 2", n)
	}
}

func TestRoutePageDrawsItsCharts(t *testing.T) {
	cfg := DefaultConfig()
	col := NewCollector(cfg)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /orders", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Has("fail") {
			w.WriteHeader(http.StatusInternalServerError)
		}
	})
	h := coreMiddleware(col, cfg, mux)
	for _, p := range []string{"/orders", "/orders", "/orders", "/orders?fail"} {
		h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, p, nil))
	}
	w := httptest.NewRecorder()
	NewDashboardServer(col, cfg).Handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/route/GET/orders", nil))
	for _, want := range []string{"width: 75%", "width: 25%"} { // three 200s and one 500
		if !strings.Contains(w.Body.String(), want) {
			t.Errorf("status chart has no bar with %q", want)
		}
	}
}
