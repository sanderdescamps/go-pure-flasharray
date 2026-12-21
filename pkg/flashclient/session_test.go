package flashclient

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync/atomic"
	"testing"
	"time"
)

func TestSessionTokenIsSetPerRequest(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/api_version":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"version":["2.46"]}`))
		case "/api/2.46/login":
			w.Header().Set("x-auth-token", "session-token")
			w.WriteHeader(http.StatusOK)
		case "/api/2.46/volumes":
			if got := r.Header.Get("x-auth-token"); got != "session-token" {
				t.Errorf("x-auth-token header = %q, want %q", got, "session-token")
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"items":[]}`))
		case "/api/2.46/logout":
			w.WriteHeader(http.StatusOK)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	client, err := NewFlashClient(server.URL, "api-token", ClientConfig{ApiVersion: "2.46"})
	if err != nil {
		t.Fatalf("NewFlashClient() error: %v", err)
	}
	defer func() {
		if err := client.Close(context.Background()); err != nil {
			t.Errorf("Close() error: %v", err)
		}
	}()

	if err := client.RefreshSession(context.Background()); err != nil {
		t.Fatalf("RefreshSession() error: %v", err)
	}
	if got := client.RestClient.Header.Get("x-auth-token"); got != "" {
		t.Fatalf("shared client x-auth-token header = %q, want empty", got)
	}
	if _, err := client.GetVolumes(context.Background()); err != nil {
		t.Fatalf("GetVolumes() error: %v", err)
	}
}

func TestSessionRefreshesAfterUnauthorizedAndCloseClearsToken(t *testing.T) {
	var loginCount atomic.Int32
	var volumeCount atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/api_version":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"version":["2.46"]}`))
		case "/api/2.46/login":
			token := loginCount.Add(1)
			w.Header().Set("x-auth-token", "session-"+strconv.Itoa(int(token)))
			w.WriteHeader(http.StatusOK)
		case "/api/2.46/volumes":
			attempt := volumeCount.Add(1)
			if attempt == 1 {
				w.WriteHeader(http.StatusUnauthorized)
				_, _ = w.Write([]byte(`{"errors":[{"message":"session expired"}]}`))
				return
			}
			want := "session-2"
			if attempt > 2 {
				want = "session-3"
			}
			if got := r.Header.Get("x-auth-token"); got != want {
				t.Errorf("volume request %d x-auth-token = %q, want %q", attempt, got, want)
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"items":[]}`))
		case "/api/2.46/logout":
			w.WriteHeader(http.StatusOK)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	client, err := NewFlashClient(server.URL, "api-token", ClientConfig{ApiVersion: "2.46"})
	if err != nil {
		t.Fatalf("NewFlashClient() error: %v", err)
	}

	if _, err := client.GetVolumes(context.Background()); err != nil {
		t.Fatalf("GetVolumes() after expired session error: %v", err)
	}
	if got := loginCount.Load(); got != 2 {
		t.Fatalf("login calls = %d, want 2", got)
	}
	if got := volumeCount.Load(); got != 2 {
		t.Fatalf("volume calls = %d, want 2", got)
	}

	if err := client.Close(context.Background()); err != nil {
		t.Fatalf("Close() error: %v", err)
	}
	client.tokenLock.Lock()
	token := client.xAuthToken
	client.tokenLock.Unlock()
	if token != nil {
		t.Fatal("Close() retained the session token")
	}

	if _, err := client.GetVolumes(context.Background()); err != nil {
		t.Fatalf("GetVolumes() after Close() error: %v", err)
	}
	if got := loginCount.Load(); got != 3 {
		t.Fatalf("login calls after reuse = %d, want 3", got)
	}
	if err := client.Close(context.Background()); err != nil {
		t.Fatalf("second Close() error: %v", err)
	}
}

func TestGetVolumesDeadlineAbortsBlockedLogin(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/api_version":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"version":["2.46"]}`))
		case "/api/2.46/login":
			select {
			case <-r.Context().Done():
			case <-time.After(5 * time.Second):
			}
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	client, err := NewFlashClient(server.URL, "api-token", ClientConfig{ApiVersion: "2.46"})
	if err != nil {
		t.Fatalf("NewFlashClient() error: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	start := time.Now()
	_, err = client.GetVolumes(ctx)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("GetVolumes() error = %v, want context.DeadlineExceeded", err)
	}
	if elapsed := time.Since(start); elapsed > 5*time.Second {
		t.Fatalf("GetVolumes() took %v after deadline, want prompt return", elapsed)
	}
}
