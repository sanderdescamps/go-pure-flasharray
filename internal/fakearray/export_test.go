package fakearray

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sanderdescamps/go-pure-flasharray/pkg/flashclient"
)

func TestExportPaginationAndFailure(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/api_version":
			_, _ = w.Write([]byte(`{"version":["2.46"]}`))
		case "/api/2.46/login":
			w.Header().Set("x-auth-token", "session")
		case "/api/2.46/volumes":
			if r.URL.Query().Get("continuation_token") == "" {
				_, _ = w.Write([]byte(`{"items":[{"size":9007199254740993}],"continuation_token":"next","more_items_remaining":true}`))
			} else {
				_, _ = w.Write([]byte(`{"items":[{"size":2}],"more_items_remaining":false}`))
			}
		default:
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"errors":[{"message":"failure"}]}`))
		}
	}))
	defer server.Close()
	client, err := flashclient.NewFlashClient(server.URL, "token")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := ApiPathExporterFunc(context.Background(), client, "/volumes", "volumes.json")(dir); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(dir, "volumes.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "9007199254740993") || !strings.Contains(string(data), `"size": 2`) || strings.Contains(string(data), "continuation_token") {
		t.Fatalf("unexpected exported data: %s", data)
	}
	if err := ExportArrayToDir(context.Background(), client, dir); err == nil {
		t.Fatal("export reported success despite failed endpoints")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := ExportArrayToDir(ctx, client, dir); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled export error = %v", err)
	}
}
