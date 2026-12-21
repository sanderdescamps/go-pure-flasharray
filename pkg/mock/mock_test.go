package mock_test

import (
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/sanderdescamps/go-pure-flasharray/pkg/mock"
)

func TestMock(t *testing.T) {
	t.Run("start-mock", func(t *testing.T) {
		server := mock.NewMock(nil, mock.WithDisableAuth())
		listener, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		errCh := make(chan error, 1)
		go func() {
			errCh <- server.Serve(listener)
		}()
		if err := server.Shutdown(t.Context()); err != nil {
			t.Fatal(err)
		}
		if err := <-errCh; !errors.Is(err, http.ErrServerClosed) {
			t.Fatalf("Failed to start mock server: %v", err)
		}
	})

}

func TestMockConcurrentHostGroupRequests(t *testing.T) {
	server := mock.NewMock(nil, mock.WithDisableAuth())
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
