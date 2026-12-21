package flashclient_test

import (
	"context"
	"fmt"
	"net/http/httptest"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/sanderdescamps/go-pure-flasharray/pkg/flashclient"
	"github.com/sanderdescamps/go-pure-flasharray/pkg/mock"
)

const (
	DEFAULT_API_ENDPOINT = "http://localhost:8080"
	DEFAULT_API_TOKEN    = "fake-auth-token"
)

func TestMain(m *testing.M) {
	if os.Getenv("PUREFA_TEST_ENDPOINT") == "" && os.Getenv("PUREFA_TEST_API_TOKEN") == "" {
		server := httptest.NewServer(mock.NewMock(nil).Handler)
		os.Setenv("PUREFA_TEST_ENDPOINT", server.URL)
		os.Setenv("PUREFA_TEST_API_TOKEN", DEFAULT_API_TOKEN)
		code := m.Run()
		server.Close()
		os.Exit(code)
	}
	os.Exit(m.Run())
}

func readEnvs(t *testing.T) (string, string, flashclient.ClientConfig) {
	endpoint := os.Getenv("PUREFA_TEST_ENDPOINT")
	apiToken := os.Getenv("PUREFA_TEST_API_TOKEN")
	if endpoint == "" || apiToken == "" {
		t.Fatalf("PUREFA_TEST_ENDPOINT or PUREFA_TEST_API_TOKEN not set, skipping test")
	}

	cfg := flashclient.DefaultClientConfig()

	if insecure, err := strconv.ParseBool(os.Getenv("PUREFA_TEST_INSECURE")); err == nil && insecure {
		cfg.Insecure = true
	}

	if apiVersion := os.Getenv("PUREFA_TEST_API_VERSION"); apiVersion != "" {
		cfg.ApiVersion = apiVersion
	}

	if debug, err := strconv.ParseBool(os.Getenv("PUREFA_TEST_DEBUG")); err == nil && debug {
		cfg.Debug = true
	} else {
		cfg.Debug = false
	}

	if userAgent := os.Getenv("PUREFA_TEST_USER_AGENT"); userAgent != "" {
		cfg.UserAgent = userAgent
	}

	if requestID := os.Getenv("PUREFA_TEST_REQUEST_ID"); requestID != "" {
		cfg.RequestID = requestID
	}

	return endpoint, apiToken, cfg
}

func parseEndpoint(endpoint string) (string, int, error) {
	parsedURL, err := url.Parse(endpoint)
	if err != nil {
		return "", 0, err
	}

	host := parsedURL.Hostname()
	port := parsedURL.Port()

	if host == "" {
		return "", 0, fmt.Errorf("invalid endpoint: %s", endpoint)
	}

	if port == "" {
		if parsedURL.Scheme == "https" {
			port = "443"
		} else {
			port = "80"
		}
	}

	portInt, err := strconv.Atoi(port)
	if err != nil {
		return "", 0, err
	}
	return host, portInt, nil
}

func newTestClient(t *testing.T) *flashclient.FlashClient {
	endpoint, apiToken, cfg := readEnvs(t)

	client, err := flashclient.NewFlashClient(endpoint, apiToken, cfg)
	if err != nil {
		t.Fatalf("Failed to create new REST client: %v", err)
	}

	return client
}

var testClientSingleton = ClientSingleton{
	lock: &sync.Mutex{},
}

type ClientSingleton struct {
	client  *flashclient.FlashClient
	counter int
	lock    *sync.Mutex
}

func (cs *ClientSingleton) GetClient(t *testing.T) (*flashclient.FlashClient, func(t *testing.T)) {
	cs.lock.Lock()
	defer cs.lock.Unlock()

	if cs.client == nil {
		cs.client = newTestClient(t)
	}
	cs.counter++
	return cs.client, func(t2 *testing.T) {
		cs.lock.Lock()
		defer cs.lock.Unlock()

		if cs.counter > 0 {
			cs.counter--
		}

		if cs.counter == 0 && cs.client != nil {
			err := cs.client.Close(context.Background())
			if err != nil {
				t2.Fatalf("Failed to close client, got %v\n", err)
			}
			cs.client = nil
		}
	}
}

func setupTestClient(t *testing.T) (*flashclient.FlashClient, func(t *testing.T)) {
	return testClientSingleton.GetClient(t)
}

func TestNewRestClient(t *testing.T) {
	t.Run("login", func(t *testing.T) {
		endpoint, apiToken, cfg := readEnvs(t)
		client, err := flashclient.NewFlashClient(endpoint, apiToken, cfg)
		if err != nil {
			t.Fatalf("Failed to create new REST client, got %v", err)
		}

		err = client.RefreshSession(context.Background())
		if err != nil {
			t.Fatalf("Failed to refresh session, got %v", err)
		}

		versions, err := client.GetVersions(context.Background())
		if err != nil {
			t.Fatalf("Failed to get client version, got %v", err)
		} else if len(versions) == 0 {
			t.Fatalf("Expected at least one version, got 0")
		}
		t.Logf("Client versions: %s", strings.Join(versions, ", "))

		latest, err := versions.Latest()
		if err != nil {
			t.Fatalf("Invalid API versions: %v", err)
		}
		if latest == "" {
			t.Fatalf("Expected latest version to be non-empty")
		}
		t.Logf("Latest client version: %s", latest)

		err = client.Close(context.Background())
		if err != nil {
			t.Fatalf("Failed to close client, got %v", err)
		}
	})

	t.Run("latest-version", func(t *testing.T) {
		endpoint, _, cfg := readEnvs(t)
		versions, err := flashclient.GetAPISupportedVersions(context.Background(), endpoint, cfg.Insecure)
		if err != nil {
			t.Fatalf("Failed to get API supported versions, got %v", err)
		}
		latest, err := versions.Latest()
		if err != nil {
			t.Fatalf("Invalid API versions: %v", err)
		}
		if latest == "" {
			t.Errorf("Expected a non-empty latest version")
		} else {
			t.Logf("latest api version: %s", latest)
		}

	})
}
