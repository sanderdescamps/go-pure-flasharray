package flashclient_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/sanderdescamps/go-pure-flasharray/pkg/flashclient"
)

func TestSingleResourceGettersPreserveAPIError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/api_version":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"version":["2.46"]}`))
		case "/api/2.46/login":
			w.Header().Set("x-auth-token", "session-token")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"items":[{"username":"test"}]}`))
		case "/api/2.46/logout":
			w.WriteHeader(http.StatusOK)
		default:
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"errors":[{"message":"simulated API failure"}]}`))
		}
	}))
	t.Cleanup(server.Close)

	client, err := flashclient.NewFlashClient(server.URL, "api-token", flashclient.ClientConfig{ApiVersion: "2.46"})
	if err != nil {
		t.Fatalf("NewFlashClient() error: %v", err)
	}
	t.Cleanup(func() {
		if err := client.Close(context.Background()); err != nil {
			t.Errorf("Close() error: %v", err)
		}
	})

	getters := []struct {
		name string
		call func() error
	}{
		{"volume by name", func() error { _, err := client.GetVolumeByName(context.Background(), "volume"); return err }},
		{"host by name", func() error { _, err := client.GetHost(context.Background(), "host"); return err }},
		{"host group by name", func() error { _, err := client.GetHostGroup(context.Background(), "host-group"); return err }},
		{"host group with filter", func() error { _, err := client.GetHostGroupWithFilter(context.Background()); return err }},
		{"pod by ID", func() error { _, err := client.GetPod(context.Background(), "pod-id"); return err }},
		{"pod by name", func() error { _, err := client.GetPodByName(context.Background(), "pod"); return err }},
		{"volume group by ID", func() error { _, err := client.GetVolumeGroup(context.Background(), "volume-group-id"); return err }},
		{"volume group by name", func() error { _, err := client.GetVolumeGroupByName(context.Background(), "volume-group"); return err }},
		{"protection group by ID", func() error {
			_, err := client.GetProtectionGroup(context.Background(), "protection-group-id")
			return err
		}},
		{"protection group by name", func() error {
			_, err := client.GetProtectionGroupByName(context.Background(), "protection-group")
			return err
		}},
		{"protection group snapshot by ID", func() error {
			_, err := client.GetProtectionGroupSnapshot(context.Background(), "snapshot-id")
			return err
		}},
		{"protection group snapshot by name", func() error {
			_, err := client.GetProtectionGroupSnapshotByName(context.Background(), "snapshot")
			return err
		}},
	}

	for _, getter := range getters {
		t.Run(getter.name, func(t *testing.T) {
			err := getter.call()
			if err == nil {
				t.Fatal("expected API error, got nil")
			}
			if errors.Is(err, flashclient.ErrNotFound) {
				t.Fatalf("API error was reported as not found: %v", err)
			}
			if !strings.Contains(err.Error(), "simulated API failure") {
				t.Errorf("API error detail was lost: %v", err)
			}
		})
	}
}

func TestVolumeAndSnapshotGettersWrapErrNotFound(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/api_version":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"version":["2.46"]}`))
		case "/api/2.46/login":
			w.Header().Set("x-auth-token", "session-token")
			w.WriteHeader(http.StatusOK)
		case "/api/2.46/logout":
			w.WriteHeader(http.StatusOK)
		case "/api/2.46/volumes", "/api/2.46/volume-snapshots":
			query := r.URL.Query()
			if strings.Contains(query.Get("ids")+query.Get("names"), "404") {
				w.WriteHeader(http.StatusNotFound)
				_, _ = w.Write([]byte(`{"errors":[{"message":"not found"}]}`))
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"items":[]}`))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)

	client, err := flashclient.NewFlashClient(server.URL, "api-token", flashclient.ClientConfig{ApiVersion: "2.46"})
	if err != nil {
		t.Fatalf("NewFlashClient() error: %v", err)
	}
	t.Cleanup(func() {
		if err := client.Close(context.Background()); err != nil {
			t.Errorf("Close() error: %v", err)
		}
	})

	getters := []struct {
		name string
		call func(string) error
	}{
		{"volume by ID", func(id string) error { _, err := client.GetVolume(context.Background(), id); return err }},
		{"volume snapshot by ID", func(id string) error { _, err := client.GetVolumeSnapshot(context.Background(), id); return err }},
		{"volume snapshot by name", func(name string) error {
			_, err := client.GetVolumeSnapshotByName(context.Background(), name)
			return err
		}},
	}
	for _, getter := range getters {
		for _, id := range []string{"empty-result", "missing-404"} {
			t.Run(getter.name+"/"+id, func(t *testing.T) {
				err := getter.call(id)
				if !errors.Is(err, flashclient.ErrNotFound) {
					t.Fatalf("error = %v, want ErrNotFound", err)
				}
			})
		}
	}
}

func TestHostGroupFilterDropsUnsupportedVolumeNames(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/api_version":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"version":["2.46"]}`))
		case "/api/2.46/login":
			w.Header().Set("x-auth-token", "session-token")
			w.WriteHeader(http.StatusOK)
		case "/api/2.46/logout":
			w.WriteHeader(http.StatusOK)
		case "/api/2.46/host-groups":
			if got := r.URL.Query().Get("names"); got != "group" {
				t.Errorf("names query = %q, want %q", got, "group")
			}
			if got := r.URL.Query().Get("ids"); got != "" {
				t.Errorf("unsupported ids query = %q, want empty", got)
			}
			if got := r.URL.Query().Get("volume_names"); got != "" {
				t.Errorf("unsupported volume_names query = %q, want empty", got)
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"items":[{"name":"group"}]}`))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)

	client, err := flashclient.NewFlashClient(server.URL, "api-token", flashclient.ClientConfig{ApiVersion: "2.46"})
	if err != nil {
		t.Fatalf("NewFlashClient() error: %v", err)
	}
	t.Cleanup(func() {
		if err := client.Close(context.Background()); err != nil {
			t.Errorf("Close() error: %v", err)
		}
	})

	if _, err := client.GetHostGroupWithFilter(
		context.Background(), flashclient.WithOption("names", "group"),
		flashclient.WithOption("ids", "id"),
		flashclient.WithVolumeNames("volume"),
	); err != nil {
		t.Fatalf("GetHostGroupWithFilter() error: %v", err)
	}
}

func TestHostCreateAndUpdateWrapErrNotFound(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/api_version":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"version":["2.46"]}`))
		case "/api/2.46/login":
			w.Header().Set("x-auth-token", "session-token")
			w.WriteHeader(http.StatusOK)
		case "/api/2.46/logout":
			w.WriteHeader(http.StatusOK)
		case "/api/2.46/hosts":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"items":[]}`))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)

	client, err := flashclient.NewFlashClient(server.URL, "api-token", flashclient.ClientConfig{ApiVersion: "2.46"})
	if err != nil {
		t.Fatalf("NewFlashClient() error: %v", err)
	}
	t.Cleanup(func() {
		if err := client.Close(context.Background()); err != nil {
			t.Errorf("Close() error: %v", err)
		}
	})

	t.Run("create", func(t *testing.T) {
		_, err := client.CreateHost(context.Background(), "host", flashclient.HostPostBody{})
		if !errors.Is(err, flashclient.ErrNotFound) {
			t.Fatalf("CreateHost() error = %v, want ErrNotFound", err)
		}
	})
	t.Run("update", func(t *testing.T) {
		_, err := client.UpdateHost(context.Background(), "host", flashclient.HostPatchBody{})
		if !errors.Is(err, flashclient.ErrNotFound) {
			t.Fatalf("UpdateHost() error = %v, want ErrNotFound", err)
		}
	})
}
