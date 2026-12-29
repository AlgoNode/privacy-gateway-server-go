package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

// The allow list must hold for redirects too: a 3xx from an allowed target goes back to the client
// and the gateway never contacts the redirect target.
func TestRedirectFromAllowedTargetIsNotFollowed(t *testing.T) {
	for _, code := range []int{301, 302, 303, 307, 308} {
		hits, leaked := 0, ""
		internal := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			hits++
			leaked = r.Header.Get("X-Algo-API-Token")
			io.WriteString(w, "internal data")
		}))
		allowed := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Location", internal.URL+"/secret")
			w.WriteHeader(code)
		}))
		u, _ := url.Parse(allowed.URL)
		h := FilteredHttpRequestHandler{
			client:         HTTPClientRequestHandler{client: newTargetClient()},
			allowedOrigins: map[string]bool{u.Host: true},
		}
		req, _ := http.NewRequest(http.MethodGet, allowed.URL+"/", nil)
		req.Header.Set("X-Algo-API-Token", "client-token")
		resp, err := h.Handle(req, &MockMetrics{eventName: "test", resultLabels: map[string]bool{}})
		if err != nil {
			t.Fatalf("%d: %v", code, err)
		}
		body, _ := io.ReadAll(resp.Body)
		if hits != 0 || strings.Contains(string(body), "internal data") {
			t.Errorf("%d: gateway followed the redirect off the allow list (hits=%d, token sent=%q, body=%q)", code, hits, leaked, body)
		}
		if resp.StatusCode != code || resp.Header.Get("Location") != internal.URL+"/secret" {
			t.Errorf("%d: client got %d, Location %q", code, resp.StatusCode, resp.Header.Get("Location"))
		}
		internal.Close()
		allowed.Close()
	}
}
