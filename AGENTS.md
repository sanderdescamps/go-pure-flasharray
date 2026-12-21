# Project notes

Go client library for the Pure Storage FlashArray REST API v2 and an in-memory
HTTP mock. Module: `github.com/sanderdescamps/go-pure-flasharray`. It requires
Go 1.26.5 or later and is pre-1.0.

## Layout

- `pkg/flashclient`: client, shared models, and resource-oriented integration
  tests. Most resources have a corresponding source and test file.
- `pkg/mock`: HTTP mock, middleware, and resource routers.
- `internal/fakearray`: in-memory array model, validation, and export.
- `cmd/mock`: Cobra-based standalone mock server (`run`) and exporter (`export`).
- `_openapi/pure-openapi.json`: locally available, ignored API specification;
  use it to check API fields and query parameters when available.
- `gi-scripts/`: ignored local scripts and environment; may contain credentials.
  Never read out or commit these files.

## Client architecture

- `NewFlashClient(endpoint, apiToken, ...ClientConfig)` calls the unauthenticated
  `/api/api_version` endpoint with a five-second timeout, selects the latest
  advertised version unless one is configured, and requires version 2.0 or
  later. `CleanURI` adds `https://` if no scheme is provided.
- Resource methods take `context.Context` and have no default request timeout.
  Login uses `api-token` and caches the returned `x-auth-token`; a Resty request
  hook applies it per request. A 401 invalidates the rejected token and causes
  one retry. `Close(ctx)` logs out and clears the cached token on success.
- Single-resource getters wrap `ErrNotFound` on HTTP 404 or empty successful
  results. Other API errors are preserved as `PureErrorResponse` when available.
  A physical array may instead return HTTP 400 for a missing object, so do not
  equate every HTTP 400 with not-found.
- List methods use `Results[T]` and `collectPages` to follow continuation
  tokens; propagate errors rather than returning an incomplete list. Filter
  helpers populate query parameters and individual filtered methods whitelist
  their supported keys.
- Shared models include `FixedReference`, `NoIdReference`,
  `DestroyableReference`, `Space`, and `Tag`. Version comparison helpers return
  errors for invalid versions; `ApiVersions.Latest` does not reorder its input.

Client methods follow resource-oriented naming (`Get*`, `Create*`, `Update*`,
`Destroy*`, `Eradicate*`); host and host-group methods use names rather than
IDs. `Destroy*` marks a resource destroyed, while `Eradicate*` removes it.
Volume-group member names use `group/volume`.

Implemented resources include arrays, alerts, controllers, drives, hardware,
network interfaces and ports (read-only), as well as volumes, volume groups,
volume snapshots, hosts, host groups, connections, pods, protection groups and
protection-group snapshots.

### Clearing numeric settings

`ClearableInt64` marshals any negative value as `""` and unmarshals `""` as
`-1`. Protection-group blackout window start/end fields are pointers to this
type, distinguishing omitted fields, zero, and clear requests. `Qos` retains
`*int64` fields but uses the same encoding; nil limits are omitted on marshal.
Schedule fields are pointers so partial patches do not overwrite unspecified
values. Set `TimeWindow.Clear` to encode the entire blackout window as `""`;
it cannot be combined with start or end.

## Mock and export

- `mock.NewMock(logger, ...options)` constructs an empty mock; there is no
  embedded test data. `mock.NewMockFromExport(dir, logger, ...options)` loads an
  export. `Mock` embeds `*http.Server`, and its `Handler` can be used with
  `httptest`. Options configure address, API token, username, or disabled
  resource authentication.
- The default API token is `fake-auth-token`. The library's default username
  is `fake-auth-user`; the CLI uses `pureuser`. Login still checks the API
  token when resource authentication is disabled.
- Routers parse query parameters, call `fakearray` methods, and encode results
  using client models. Array handlers hold a request-level read/write lock
  through response encoding; direct concurrent fake-array calls are not
  synchronized. Several missing resources return 404 in the mock, unlike the
  400 seen on some physical arrays.
- For a new endpoint, keep the client, fake-array logic, and mock router in
  sync and register the router in `pkg/mock/mock.go`.
- The `filter` query parameter is not generally supported. `GET
  /volume-snapshots` accepts only `name='<pattern>'` (`*` is a wildcard) and
  returns 400 for any other filter; do not let handlers silently ignore filters.
- Creating a protection-group snapshot also creates a member volume snapshot
  `<pg>.<suffix>.<volume>` for every volume member, as a real array does;
  destroying or eradicating the protection-group snapshot applies to them too.
- The exporter fetches a defined set of endpoints and follows continuation
  tokens. It returns errors for failed requests or writes and may leave partial
  files. Export directories may contain sensitive data.

## Validation

```sh
go build ./...
go vet ./...
go test ./...
```

Client integration tests start an ephemeral empty mock if neither
`PUREFA_TEST_ENDPOINT` nor `PUREFA_TEST_API_TOKEN` is set. When both are set,
tests use the supplied endpoint and perform resource mutations. Do not run
them against production. Optional variables are `PUREFA_TEST_INSECURE`,
`PUREFA_TEST_API_VERSION`, `PUREFA_TEST_DEBUG`, `PUREFA_TEST_USER_AGENT`, and
`PUREFA_TEST_REQUEST_ID`. Tests using `setupTestClient(t)` share a ref-counted
client and are responsible for cleaning up their own resources.

`make test` runs `go test ./...`; `.github/workflows/ci.yml` builds and tests,
then builds release binaries for version tags after tests pass.
