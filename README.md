# go-pure-flasharray

A Go client for the Pure Storage FlashArray REST API v2, with an in-memory HTTP mock.
The project is pre-1.0; APIs may change.

## Installation

Requires Go 1.26.5 or later:

```sh
go get github.com/sanderdescamps/go-pure-flasharray/pkg/flashclient
```

## Client

```go
package main

import (
	"context"
	"log"
	"os"
	"time"

	"github.com/sanderdescamps/go-pure-flasharray/pkg/flashclient"
)

func main() {
	client, err := flashclient.NewFlashClient(os.Getenv("PUREFA_ENDPOINT"), os.Getenv("PUREFA_API_TOKEN"))
	if err != nil {
		log.Fatal(err)
	}
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := client.Close(ctx); err != nil {
			log.Print(err)
		}
	}()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	volumes, err := client.GetVolumes(ctx)
	if err != nil {
		log.Fatal(err)
	}
	for _, volume := range volumes {
		log.Printf("%s: %d bytes", volume.Name, volume.Provisioned)
	}
}
```

`NewFlashClient` negotiates the latest advertised version using a five-second
timeout. Pass a `ClientConfig` to pin `ApiVersion` or configure `RequestID`,
`UserAgent`, `Debug`, or `Insecure`. TLS verification is enabled by default;
set `Insecure` only for trusted test environments. Requests and `Close` accept
a context; callers should supply appropriate deadlines. Authentication sessions
are refreshed after an unauthorized response.

List methods follow continuation tokens. Individual getters wrap
`flashclient.ErrNotFound` for HTTP 404 and empty successful results; other
array errors are returned as `*flashclient.PureErrorResponse` when available.
Real arrays may report missing resources as HTTP 400 instead.

The client supports arrays, alerts, controllers, drives, hardware, network
interfaces and ports (read-only), plus volumes, volume groups, snapshots,
hosts, host groups, connections, pods and protection groups. Resource methods
take a context first. `Destroy*` marks a resource destroyed; `Eradicate*`
permanently removes it. Hosts and host groups are addressed by name and use
`Delete*` methods.

Version comparison helpers (`VersionLessThan`, `VersionEqual`, `Latest`, and
`Contains`) return errors for invalid versions; `Latest` does not reorder its
input.

## Mock server

`mock.NewMock` starts with an **empty** array. There is no bundled test data.
Populate it through API calls. For in-process tests, use its HTTP handler with
`httptest`:

```go
package myapp_test

import (
	"context"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/sanderdescamps/go-pure-flasharray/pkg/flashclient"
	"github.com/sanderdescamps/go-pure-flasharray/pkg/mock"
)

func TestWithMock(t *testing.T) {
	server := httptest.NewServer(mock.NewMock(nil).Handler)
	t.Cleanup(server.Close)

	client, err := flashclient.NewFlashClient(server.URL, "fake-auth-token")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := client.Close(ctx); err != nil {
			t.Error(err)
		}
	})

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	volume, err := client.CreateVolume(ctx, "test-volume", flashclient.VolumePost{
		Provisioned: 1024 * 1024,
	})
	if err != nil {
		t.Fatal(err)
	}
	got, err := client.GetVolume(ctx, volume.Id)
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "test-volume" {
		t.Fatalf("got volume %q", got.Name)
	}
}
```

To load an exported directory instead, construct the handler with:

```go
arrayMock, err := mock.NewMockFromExport("/path/to/export", nil,
	mock.WithAPIToken("my-test-token"))
if err != nil {
	t.Fatal(err)
}
server := httptest.NewServer(arrayMock.Handler)
t.Cleanup(server.Close)
```

Pass the same token to `NewFlashClient`. Both constructors accept a logger
(`nil` discards logs) and options such as `WithAPIToken`, `WithUsername`,
`WithAddr`, and `WithDisableAuth`. The default API token is `fake-auth-token`;
the library's default username is `fake-auth-user`. `WithDisableAuth` bypasses
resource request authentication, but the login endpoint still checks the API
token.

The mock implements a subset of the API and is not a substitute for testing
against an array; in particular, some error status codes differ.

### Standalone server

```sh
go build -o go-purefa-mock ./cmd/mock

# Start an empty mock with the default credentials.
./go-purefa-mock run

# Load an export and choose the listen address and port.
./go-purefa-mock run --data-dir /path/to/export --address 127.0.0.1 --port 8080

# Configure credentials for an isolated test environment.
./go-purefa-mock run --username test-user --api-token my-test-token --port 9090
```

| Run flag | Default | Description |
|----------|---------|-------------|
| `--address`, `-a` | `127.0.0.1` | Listen address |
| `--port`, `-p` | `8080` | Listen port |
| `--username`, `-u` | `pureuser` | Username returned by login |
| `--api-token`, `-t` | `fake-auth-token` | API token checked by login |
| `--data-dir`, `-d` | empty | Load data from an export directory |
| `--disable-auth`, `-s` | false | Bypass resource authentication |
| `--log`, `-l` | `info` | Global log level: `debug`, `info`, `warn`, or `error` |

Use `--disable-auth` only for isolated testing. Login still requires the
configured API token. Run `./go-purefa-mock run --help` for current options.

### Export

```sh
./go-purefa-mock export --endpoint https://array.example.com \
  --api-token "$PUREFA_API_TOKEN" --export-dir ./array-export
```

The exporter requests a defined set of endpoints, which may depend on the
array version and permissions. It reports an error if any request or write
fails; an unsuccessful export can leave partial files in the destination.
Use `--version` to pin the API version and `--insecure` only for a trusted
test environment when TLS verification cannot be used. Run
`./go-purefa-mock export --help` for all options. Exported data may contain
sensitive configuration; protect the directory.

## Tests

```sh
go test ./...
go vet ./...
```

Without environment variables, client integration tests use an ephemeral,
empty in-process mock. To run them against an existing array, set both
`PUREFA_TEST_ENDPOINT` and `PUREFA_TEST_API_TOKEN`; optional settings are
`PUREFA_TEST_INSECURE`, `PUREFA_TEST_API_VERSION`, `PUREFA_TEST_DEBUG`,
`PUREFA_TEST_USER_AGENT`, and `PUREFA_TEST_REQUEST_ID`. These tests create,
modify, and delete resources: use only an appropriate test array.

## License

See [LICENSE](LICENSE).
