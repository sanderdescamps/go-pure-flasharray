# AGENTS.md — notes for AI coding sessions

Go client library for the **Pure Storage FlashArray REST API v2** plus an in-memory **HTTP mock** of the array.
Module: `github.com/sanderdescamps/go-pure-flasharray` (Go 1.26 — code uses `new(expr)`, e.g. `new(true)`).
Status: pre-1.0, under active development, being validated against a physical array (`tests/gi-export-san20010`).

## Layout

| Path | Purpose |
|------|---------|
| `pkg/flashclient/` | The API client (`FlashClient`). One file per resource + `_test.go` integration tests. |
| `pkg/mock/` | HTTP mock server (gorilla/mux). One `*_router.go` per resource; wraps `internal/fakearray`. |
| `internal/fakearray/` | In-memory array model + business rules/validation used by the mock. Has a few unit tests. |
| `pkg/testdata/` | `//go:embed *.json` test data used by `fakearray.NewArrayWithTestData()` / `--test-data`. |
| `cmd/mock/` | Cobra CLI `go-purefa-mock`: `run` (start mock) and `export` (dump a real array to JSON dir). |
| `tests/gi-export-san20010/` | JSON export from a real array (usable via `run --data-dir`). |
| `_openapi/pure-openapi.json` | Official OpenAPI spec (v2.46). Use it to verify field names/types. Git-ignored. |
| `gi-scripts/` | Local scripts/env for a physical test array. Git-ignored; **may contain credentials — never read out or commit**. |

`.gitignore` ignores every file **without an extension** (`*` + `!*.*`), so binaries like `pure-mock` never get committed.

## Client architecture (`pkg/flashclient`)

- Constructor: `NewFlashClient(ctx, endpoint, apiToken, ...ClientConfig)` (README wrongly calls it `NewRestClient`).
  Every client method takes `ctx context.Context` as its first argument, and each request calls `.SetContext(ctx)`.
  Callers control cancellation and timeouts through `ctx`; the client sets no default timeout.
  - `CleanURI` adds `https://` if no scheme.
  - Calls `GET /api/api_version` (unauthenticated) and picks `Latest()` when `ApiVersion` is `""`/`"latest"`; rejects < 2.0.
  - Base URL becomes `{endpoint}/api/{version}`; `client.SetError(PureErrorResponse{})`.
- Auth: methods call `RefreshSession(ctx)` and an `OnBeforeRequest` hook (using `request.Context()`) sets the token on each request. If no token or it
  expires within 30s, the client does `POST /login` with header `api-token`, reads `x-auth-token`, and assumes 5 min
  validity. API requests retry once after a 401, refreshing the rejected token. `Close()` logs out and clears the cached
  token after success.
- Every method follows the same copy-pasted pattern:
  ```go
  if err := fa.RefreshSession(ctx); err != nil { ... }
  result := Results[T]{}
  res, err := fa.RestClient.R().SetQueryParam("ids"|"names", x).SetBody(&body).SetResult(&result).<Verb>("/resource")
  if err != nil {...} else if res.IsError() { if pe, ok := res.Error().(*PureErrorResponse); ok { return fmt.Errorf("...: %w", pe) } ... }
  return &result.Items[0] / result.Items
  ```
  Single-get methods return `ErrNotFound` (wrapped) when the requested resource is missing.
- Naming conventions:
  - `Get<X>s` / `Get<X>(id)` / `Get<X>ByName(name)` / `Create<X>(name, Post)` / `Update<X>(id, Patch)`.
  - `Destroy<X>(id)` = PATCH `destroyed=true` (soft delete). `Eradicate<X>(id)` = DELETE (must be destroyed first).
  - Hosts and host groups have **no ID** in the API (`NoIdReference`), so their methods take a **name** and use `Delete<X>` instead of destroy/eradicate.
- Shared models: `FixedReference{Name,Id}`, `NoIdReference{Name}`, `DestroyableReference{Destroyed,TimeRemaining}`,
  `Results[T]` (items/continuation_token/total_item_count), `Space`, `Tag`, `Qos`.
- `Qos` has custom JSON: a **negative** limit marshals to `""` (= remove limit on the array). On unmarshal, `""` becomes `-1`.
- Volumes in a volume group are named `vgroup/volume`.
- Filters: `Filter func(*QueryParams)` + helpers `WithHostNames`, `WithVolumeIDs`, ... Only used by the `*WithFilter` methods,
  which whitelist the allowed keys via `GetAllowedParam`.
- No pagination (continuation tokens ignored). Requests retry once on HTTP 401 only; there are no
  retries for transport failures. Timeouts come only from the caller's `ctx`.

### Implemented resources
arrays, alerts, controllers, drives, hardware, network-interfaces, ports (read-only); volumes, volume-groups (+members),
volume-snapshots, hosts, host-groups (+members), connections (host / host-group), pods, protection-groups
(+hosts/host-groups/volumes members), protection-group-snapshots.

## Mock (`pkg/mock` + `internal/fakearray`)

- `mock.NewMock(array *fakearray.Array, ...MockOption)` → `*Mock` (embeds `*http.Server`). `Start(host, port)`/`Stop()`.
  `NewMockWithTestData(apiToken)` is the convenience constructor.
- Default credentials: API token `fake-auth-token`. The username is `fake-auth-user` in `NewMock` but `pureuser` in the CLI.
  The mock validates `x-auth-token` session tokens unless `DisableAuth`. The version middleware rejects unknown `{api_version}`.
- Routers parse `ids`/`names`/`*_names`/`*_ids` query params, call `fakearray` methods and respond with `flashclient.NewResults(...)`.
  Errors use `httpJsonError` (Pure-style `{"errors":[{"message":...}]}`). "Not found" returns **404**.
  A real array usually returns **400** with an error message instead.
- `fakearray.Array` holds `[]*flashclient.X` slices and reuses the client's model structs, so a model change affects both sides.
  Load data with `NewArray()`, `NewArrayWithTestData()`, `NewArrayFromDir(dir)` or `NewArrayFromClient(client)` (used by `export`).
- When adding an endpoint, add it in 3 places: the client method in `pkg/flashclient`, the array logic in `internal/fakearray`,
  and the route in `pkg/mock/<x>_router.go` (registered in `NewMock`).

## Building & testing

```bash
go build ./... && go vet ./...
make test            # builds ./pure-mock, starts it on :8080 with --test-data, runs go test ./..., kills it
```
- The client tests (`pkg/flashclient/*_test.go`) are **integration tests**. They talk to `PUREFA_TEST_ENDPOINT` (default
  `http://localhost:8080`) with `PUREFA_TEST_API_TOKEN` (default `fake-auth-token`), so **a mock must already be running**.
  The tests do not start one. Other env vars: `PUREFA_TEST_INSECURE`, `PUREFA_TEST_API_VERSION`, `PUREFA_TEST_DEBUG`,
  `PUREFA_TEST_USER_AGENT`, `PUREFA_TEST_REQUEST_ID`.
- To avoid port clashes, run the mock on another port:
  `go run ./cmd/mock run --test-data -p 18089 &` then `PUREFA_TEST_ENDPOINT=http://localhost:18089 go test ./...`.
- Tests share one client via `setupTestClient(t)` (ref-counted singleton) and create/clean up their own resources,
  so they can also run against a physical array.
- For real-array validation, source `gi-scripts/gi-env.env` from the repository root in the test shell, then run
  `go test -count=1 ./...` directly. Do not print the environment file; it contains the API token. Do not use
  `make test` for this, since it starts the mock. Keep `PUREFA_TEST_DEBUG=false` to avoid verbose request logging.
- Verified 2026-11-17 after the `context.Context` change, against the configured physical array (API v2.46) and the
  embedded-data mock (`make test`, latest advertised v2.15): `go test ./...` passes in both runs, including
  `pkg/flashclient`, `pkg/mock` and `internal/fakearray`.
- CI: `.github/workflows/ci.yml` runs the same flow and builds multi-platform mock binaries on `v*` tags.

## Known bugs / issues

Status after the `context.Context` change: `go build`, `go vet` and `gofmt` are clean. `go test -count=1 ./...` passes against
both the physical array and the mock (`pkg/flashclient`, `pkg/mock`, `internal/fakearray`). The earlier
`internal/fakearray/TestValidateVolumeName/slash` failure (`vol/a` returned "volume group name mismatch") did not reproduce in these runs.

### Client (`pkg/flashclient`)
1. **RESOLVED 2026-11-17:** Single-resource getters now check API error status before interpreting an empty result as not-found.
2. **RESOLVED 2026-11-17:** Single-resource volume and volume-snapshot getters wrap `ErrNotFound` for empty results and
   HTTP 404 responses. Errors from session refresh and snapshot/protection-group destroy wrappers preserve their cause.
3. **`TimeWindow.Start/End` are `string`**, but the API uses `int64` ms. Unmarshalling a protection group with a real
   replication blackout window fails (only works today because the values are `null`). Also, `ReplicationSchedule.Blackout`
   is non-pointer and `SnapshotSchedule` fields have no `omitempty`, so a partial PATCH of a schedule sends `at:0, enabled:false, frequency:0`.
4. **`VolumePost.AddToPromotionGroups`** is sent in the body as `add_to_promotion_group`. That field does not exist. The API uses
   the query params `add_to_protection_group_names` / `add_to_protection_group_ids`, so the option is silently ignored.
5. **RESOLVED 2026-11-17:** `Qos.MarshalJSON` omits unset limits so patching one QoS limit does not send `null` for the other.
6. **RESOLVED 2026-11-17:** `PodShort` omits empty ID/name fields, avoiding an empty `"id": ""` in references.
7. **RESOLVED 2026-11-17:** The client now refreshes auth in a request hook and sets `x-auth-token` on that request,
   rather than mutating resty's shared header map. `fakearray.Array` access through mock HTTP handlers is serialized by
   request-level read/write locking; direct concurrent calls to `fakearray` methods are still not synchronized.
8. **Partially resolved 2026-11-17:** The client retries once after an API 401 and clears its cached token after successful
   logout. Token lifetime is still assumed to be 5 min; verify the array's session-expiration behavior before replacing it.
9. **RESOLVED (context support):** All methods accept `ctx`. A cancelled or expired context aborts login, the version probe and API calls (`errors.Is(err, context.DeadlineExceeded)` works). Callers that pass `context.Background()` still have no timeout, so a hung array blocks them forever.
10. **`VersionLessThan`/`VersionEqual` `panic`** on non-numeric version parts. The input comes from the server
    (`GetAPISupportedVersions` → `Latest()`), so a library should return an error instead. `Latest()` also sorts the caller's slice in place.
11. **No pagination**: `continuation_token`/`more_items_remaining` are ignored, so lists may be truncated if the array ever pages.
12. **RESOLVED 2026-11-17:** `GetHostGroupWithFilter` now allows only the documented `names` and `destroyed` query
    parameters (not `ids` or `volume_names`); the unused `GetParam` argument was removed.
13. Default User-Agent is `Dev_Pure_FA_OpenMetrics_exporter/development (...)`, copy-pasted from Pure's OpenMetrics exporter.
    With an empty `UserAgent` it becomes `... ()`.
14. **PARTIALLY RESOLVED 2026-11-17:** Protection-group-snapshot list errors now refer to snapshots. The login request
    still uses a separate resty client without the user-agent/debug settings.

### Mock (`pkg/mock`, `internal/fakearray`)
15. **RESOLVED 2026-11-17:** Mock HTTP handlers lock the array for each request, including response encoding. Direct
    concurrent calls to `fakearray` methods remain unsupported.
16. `PatchVolumeHandler` (`volume_router.go`, branch without `ids`/`names`): `httpJsonError(...)` is not followed by `return`.
    It goes on to decode the body and writes a second response.
17. **The public API exposes an internal type**: `mock.NewMock(*fakearray.Array)` takes a type from `internal/`, so external
    modules cannot build a custom array (only `NewMockWithTestData` is usable). The README example importing
    `internal/fakearray` does not compile outside this module.
18. The mock returns 404 for unknown ids/names, while a real array returns 400. The client preserves both responses, but tests do not cover real-array error semantics.
19. `DeleteConnectionsHandler` compares `err == fakearray.ErrNotFound` instead of using `errors.Is`, so wrapped errors become 500.
20. Mock username default differs: `fake-auth-user` (`NewMock`) vs `pureuser` (CLI).
21. The mock advertises API versions only through 2.15, while the configured physical array supports 2.46. Pinning
    the client tests to 2.46 fails at mock client construction; using the mock's latest version (2.15) lets the
    `pkg/flashclient` tests pass. Passing tests at those different API versions is useful coverage, not exhaustive
    parity validation. The differing unknown-resource status codes (mock 404 vs array 400, item 18) also remain
    outside the current integration-test assertions.

### Docs
22. The README is out of date: it uses `NewRestClient` (actual: `NewFlashClient`), and `DeleteVolume`, `DeletePod`,
    `GetHostByName`, `DeleteConnections` and `GetVolumeGroups`-only listings do not match the real method set
    (`Destroy*/Eradicate*`, `GetHost(name)`, `DeleteHostConnections`/`DeleteHostGroupConnections`, ...).
