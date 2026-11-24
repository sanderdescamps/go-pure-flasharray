package mock_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/sanderdescamps/go-pure-flasharray/internal/fakearray"
	"github.com/sanderdescamps/go-pure-flasharray/pkg/mock"
)

func TestMock(t *testing.T) {

	array, err := fakearray.NewArrayWithTestData()
	if err != nil {
		t.Fatalf("Failed to load mock array from directory: %v", err)
	}

	t.Run("list-versions", func(t *testing.T) {
		t.Logf("array versions: %s", strings.Join(array.GetVersions(), ", "))
	})

	t.Run("start-mock", func(t *testing.T) {
		server := mock.NewMock(array)
		errCh := make(chan error)
		go func() {
			errCh <- server.Start("localhost", 8081)
		}()
		time.Sleep(5 * time.Second) // Give the server a moment to start
		server.Stop()
		if err := <-errCh; err != nil {
			t.Fatalf("Failed to start mock server: %v", err)
		}
	})

}

func TestMockConcurrentHostGroupRequests(t *testing.T) {
	array := fakearray.NewArray()
	server := mock.NewMock(array, mock.WithInsecure())
	httpServer := httptest.NewServer(server.Handler)
	defer httpServer.Close()

	const requestCount = 20
	var wg sync.WaitGroup
	errs := make(chan error, requestCount*3)
	client := httpServer.Client()
	for i := 0; i < requestCount; i++ {
		name := fmt.Sprintf("concurrent-group-%d", i)
		wg.Add(1)
		go func() {
			defer wg.Done()
			baseURL := httpServer.URL + "/api/2.46/host-groups"
			for _, request := range []struct {
				method string
				url    string
			}{
				{http.MethodPost, baseURL + "?names=" + name},
				{http.MethodGet, baseURL},
				{http.MethodDelete, baseURL + "?names=" + name},
			} {
				req, err := http.NewRequest(request.method, request.url, nil)
				if err != nil {
					errs <- err
					return
				}
				resp, err := client.Do(req)
				if err != nil {
					errs <- err
					return
				}
				resp.Body.Close()
				if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
					errs <- fmt.Errorf("%s %s returned status %d", request.method, request.url, resp.StatusCode)
					return
				}
			}
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Error(err)
	}
}
