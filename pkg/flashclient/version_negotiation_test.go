package flashclient

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNewFlashClientRejectsMalformedServerVersions(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"version":["2.46","invalid"]}`))
	}))
	defer server.Close()
	if _, err := NewFlashClient(server.URL, "token"); err == nil {
		t.Fatal("accepted malformed API version")
	}
}
