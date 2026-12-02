package httpapi

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/beskosorg/beskos/backend/internal/billing"
	"github.com/beskosorg/beskos/backend/internal/edition"
	"github.com/beskosorg/beskos/backend/internal/stalwart"
)

// The proxy must reach Stalwart under Stalwart's own Host, keep the path and query, carry the
// client chain in X-Forwarded-For, and add no X-Forwarded-Host/Proto.
func TestJMAPProxyForwardsToStalwart(t *testing.T) {
	var got *http.Request
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.Clone(r.Context())
		w.WriteHeader(http.StatusNoContent)
	}))
	defer upstream.Close()

	srv := NewServer(nil, stalwart.New(upstream.URL, "", ""), nil, nil, nil,
		billing.ManualProvider{}, billing.Settings{}, edition.CommunityCapabilities())
	r := httptest.NewRequest(http.MethodGet, "https://app.example.com/jmap/session?x=1", nil)
	r.RemoteAddr = "203.0.113.7:5000"
	r.Header.Set("X-Forwarded-For", "198.51.100.1")
	w := httptest.NewRecorder()

	srv.newJMAPProxy().ServeHTTP(w, r)

	if w.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusNoContent)
	}
	u, _ := url.Parse(upstream.URL)
	if got.Host != u.Host {
		t.Errorf("Host = %q, want %q", got.Host, u.Host)
	}
	if got.URL.Path != "/jmap/session" || got.URL.RawQuery != "x=1" {
		t.Errorf("URL = %s, want /jmap/session?x=1", got.URL)
	}
	if xff := got.Header.Get("X-Forwarded-For"); xff != "198.51.100.1, 203.0.113.7" {
		t.Errorf("X-Forwarded-For = %q", xff)
	}
	for _, h := range []string{"X-Forwarded-Host", "X-Forwarded-Proto"} {
		if v := got.Header.Get(h); v != "" {
			t.Errorf("%s = %q, want empty", h, v)
		}
	}
}
