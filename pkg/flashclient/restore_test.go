package flashclient

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRestoreVolumeUsesOverwriteArgument(t *testing.T) {
	var got string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/api_version":
			_, _ = w.Write([]byte(`{"version":["2.46"]}`))
		case "/api/2.46/login":
			w.Header().Set("x-auth-token", "session")
		case "/api/2.46/volumes":
			got = r.URL.Query().Get("overwrite")
			_, _ = w.Write([]byte(`{"items":[{"name":"volume"}]}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	client, err := NewFlashClient(server.URL, "token")
	if err != nil {
		t.Fatal(err)
	}
	post := VolumePost{Source: &Source{FixedReference: FixedReference{Id: "snapshot"}}, Overwrite: new(false)}
	if _, err := client.RestoreVolume(context.Background(), "volume", true, post); err != nil {
		t.Fatal(err)
	}
	if got != "true" {
		t.Fatalf("overwrite = %q, want true", got)
	}
	if _, err := client.RestoreVolume(context.Background(), "volume", true, VolumePost{}); err == nil {
		t.Fatal("restore accepted a missing source")
	}
}
