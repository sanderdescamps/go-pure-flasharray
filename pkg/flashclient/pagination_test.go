package flashclient

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestListPagination(t *testing.T) {
	for _, mode := range []string{"body", "header", "missing", "repeated", "error"} {
		t.Run(mode, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				switch r.URL.Path {
				case "/api/api_version":
					_, _ = w.Write([]byte(`{"version":["2.46"]}`))
				case "/api/2.46/login":
					w.Header().Set("x-auth-token", "session")
				case "/api/2.46/connections":
					if r.URL.Query().Get("host_names") != "host1" {
						t.Errorf("filter was not preserved: %s", r.URL.RawQuery)
					}
					if r.URL.Query().Get("continuation_token") == "" {
						switch mode {
						case "header":
							w.Header().Set("x-next-token", "next")
							_, _ = w.Write([]byte(`{"items":[{"host":{"name":"first"}}]}`))
						case "missing":
							_, _ = w.Write([]byte(`{"items":[],"more_items_remaining":true}`))
						default:
							_, _ = w.Write([]byte(`{"items":[{"host":{"name":"first"}}],"continuation_token":"next","more_items_remaining":true}`))
						}
					} else if mode == "error" {
						w.WriteHeader(http.StatusBadRequest)
						_, _ = w.Write([]byte(`{"errors":[{"message":"second page failed"}]}`))
					} else if mode == "repeated" {
						_, _ = w.Write([]byte(`{"items":[],"continuation_token":"next"}`))
					} else {
						_, _ = w.Write([]byte(`{"items":[{"host":{"name":"second"}}]}`))
					}
				default:
					http.NotFound(w, r)
				}
			}))
			defer server.Close()
			client, err := NewFlashClient(server.URL, "api-token")
			if err != nil {
				t.Fatal(err)
			}
			items, err := client.GetConnectionsWithFilter(context.Background(), WithHostNames("host1"))
			if mode == "missing" || mode == "repeated" || mode == "error" {
				if err == nil || items != nil {
					t.Fatalf("expected pagination error, got %v, %v", items, err)
				}
			} else if err != nil || len(items) != 2 || items[0].Host.Name != "first" || items[1].Host.Name != "second" {
				t.Fatalf("items = %+v, error = %v", items, err)
			}
		})
	}
}
