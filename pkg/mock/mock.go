package mock

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"slices"
	"sync"

	"github.com/sanderdescamps/go-pure-flasharray/internal/fakearray"
	"github.com/sanderdescamps/go-pure-flasharray/pkg/flashclient"

	"github.com/gorilla/mux"
)

type Mock struct {
	*http.Server
	apiToken          string
	username          string
	lockSessionTokens sync.Mutex
	sessionTokens     []string
	disableAuth       bool
}

type MockOption func(*Mock)

func WithUsername(username string) MockOption {
	return func(m *Mock) {
		m.SetUsername(username)
	}
}

func WithAddr(host string, port int) MockOption {
	return func(m *Mock) {
		m.Server.Addr = fmt.Sprintf("%s:%d", host, port)
	}
}

func WithAPIToken(apiToken string) MockOption {
	return func(m *Mock) {
		m.SetAPIToken(apiToken)
	}
}

func WithDisableAuth() MockOption {
	return func(m *Mock) {
		m.disableAuth = true
	}
}

func initMock(array *fakearray.Array, logger *slog.Logger, options ...MockOption) *Mock {
	m := &Mock{
		Server:      &http.Server{},
		username:    "fake-auth-user",
		apiToken:    "fake-auth-token",
		disableAuth: false,
	}

	for _, option := range options {
		option(m)
	}

	if logger != nil {
		m.Server.ErrorLog = slog.NewLogLogger(logger.Handler(), slog.LevelInfo)
	}

	if logger == nil {
		logger = slog.New(slog.DiscardHandler)
	}

	router := mux.NewRouter()
	router.Use(m.logMiddleware(logger))

	router.Methods("GET").Path("/api/api_version").HandlerFunc(GetVersionHandler(array))

	authRouter := router.NewRoute().Subrouter()
	authRouter.Use(m.versionMiddleware(array.GetVersions()))
	authRouter.Methods("POST").Path("/api/{api_version}/login").HandlerFunc(m.loginHandler)
	authRouter.Methods("POST").Path("/api/{api_version}/logout").HandlerFunc(m.logoutHandler)

	pathRouter := router.NewRoute().Subrouter()
	pathRouter.Use(m.authMiddleware, m.versionMiddleware(array.GetVersions()), arrayLockMiddleware(array))

	InitConnectionRouter(pathRouter, array, logger)
	InitHostRouter(pathRouter, array, logger)
	InitHostGroupRouter(pathRouter, array, logger)
	InitProtectionGroupRouter(pathRouter, array, logger)
	InitPodRouter(pathRouter, array, logger)
	InitVolumeRouter(pathRouter, array, logger)
	InitVolumeGroupRouter(pathRouter, array, logger)
	InitVolumeSnapshotRouter(pathRouter, array, logger)
	InitMiscRouter(pathRouter, array, logger)

	m.Server.Handler = router

	return m
}

func (m *Mock) ListenAndServe() error {
	return m.Server.ListenAndServe()
}

func NewMock(logger *slog.Logger, options ...MockOption) *Mock {
	opts := []fakearray.ArrayOption{}
	if logger != nil {
		opts = append(opts, fakearray.WithLogger(logger.With("component", "fakearray")))
	}

	array := fakearray.NewArray(opts...)
	array.Arrays = append(array.Arrays, &flashclient.Array{
		Name:     "fakearray",
		Banner:   "This is a mock of the Pure FlashArray API",
		Capacity: float64(30 * fakearray.BYTES_IN_TIB), // Set a default capacity value
	})

	return initMock(array, logger, options...)
}

func NewMockFromExport(exportDir string, logger *slog.Logger, options ...MockOption) (*Mock, error) {
	opts := []fakearray.ArrayOption{}
	if logger != nil {
		opts = append(opts, fakearray.WithLogger(logger.With("component", "fakearray")))
	}
	array, err := fakearray.NewArrayFromDir(exportDir, opts...)
	if err != nil {
		return nil, err
	}

	return initMock(array, logger, options...), nil
}

func arrayLockMiddleware(array *fakearray.Array) mux.MiddlewareFunc {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			unlock := array.LockForRequest(r.Method == http.MethodGet)
			defer unlock()
			next.ServeHTTP(w, r)
		})
	}
}

func (m *Mock) SetUsername(username string) {
	m.username = username
}

func (m *Mock) SetAPIToken(apiToken string) {
	m.apiToken = apiToken
}

func (m *Mock) GenerateNewSessionToken() string {
	m.lockSessionTokens.Lock()
	defer m.lockSessionTokens.Unlock()
	newToken := NewRandomString(32)
	m.sessionTokens = append(m.sessionTokens, newToken)

	return newToken
}

func (m *Mock) ValidateSessionToken(token string) bool {
	m.lockSessionTokens.Lock()
	defer m.lockSessionTokens.Unlock()
	return slices.Contains(m.sessionTokens, token)
}

func (m *Mock) InvalidateSessionToken(token string) {
	m.lockSessionTokens.Lock()
	defer m.lockSessionTokens.Unlock()
	m.sessionTokens = slices.DeleteFunc(m.sessionTokens, func(t string) bool { return t == token })
}

// func (m *Mock) Start(host string, port int) error {
// 	m.Addr = fmt.Sprintf("%s:%d", host, port)
// 	fmt.Printf("Starting mock server on %s\n", m.Addr)
// 	if err := m.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
// 		return err
// 	}
// 	return nil
// }

// func (m *Mock) Stop() {
// 	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
// 	defer cancel()
// 	_ = m.Shutdown(ctx)
// }

func (m *Mock) logMiddleware(logger *slog.Logger) mux.MiddlewareFunc {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if logger != nil {
				logger.InfoContext(r.Context(), fmt.Sprintf(
					"%s %s %s",
					r.Method,
					r.URL.Path,
					r.URL.Query().Encode(),
				))
			}
			next.ServeHTTP(w, r)
		})
	}
}

func (m *Mock) authMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if xAuthToken := r.Header.Get("x-auth-token"); !m.disableAuth && xAuthToken == "" {
			httpJsonError(w, "Missing x-auth-token header", http.StatusUnauthorized)
			return
		} else if !m.disableAuth && !m.ValidateSessionToken(xAuthToken) {
			httpJsonError(w, "Unauthorized: invalid x-auth-token", http.StatusUnauthorized)
			return
		}
		// Extract claims and pass to next handler
		next.ServeHTTP(w, r)
	})
}

func (m *Mock) versionMiddleware(supportedVersions flashclient.ApiVersions) mux.MiddlewareFunc {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			muxVars := mux.Vars(r)
			apiVersion, ok := muxVars["api_version"]
			if !ok {
				httpJsonError(w, "Missing api_version in URL", http.StatusBadRequest)
				return
			}
			if !slices.Contains(supportedVersions, apiVersion) {
				fmt.Printf("Unsupported API version: %s\n", apiVersion)
				httpJsonError(w, "Unsupported API version", http.StatusBadRequest)
				return
			}
			// Extract claims and pass to next handler
			next.ServeHTTP(w, r)
		})
	}
}

func (m *Mock) loginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		httpJsonError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	apiToken := r.Header.Get("api-token")

	if apiToken == "" {
		httpJsonError(w, "Missing api-token header", http.StatusBadRequest)
		return
	} else if apiToken != m.apiToken {
		httpJsonError(w, "Unauthorized: invalid api-token", http.StatusUnauthorized)
		return
	}

	sessionToken := m.GenerateNewSessionToken()
	w.Header().Set("x-auth-token", sessionToken)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	body := map[string]interface{}{
		"items": []map[string]string{
			{"username": m.username},
		},
	}
	json.NewEncoder(w).Encode(body)
}

func (m *Mock) logoutHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		httpJsonError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	sessionToken := r.Header.Get("x-auth-token")

	if m.ValidateSessionToken(sessionToken) {
		m.InvalidateSessionToken(sessionToken)
	} else {
		httpJsonError(w, "Unauthorized: invalid x-auth-token", http.StatusUnauthorized)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func GetVersionHandler(array *fakearray.Array) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		data := map[string][]string{
			"version": array.Versions,
		}
		json.NewEncoder(w).Encode(data)
	}
}

func GetEmptyHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		data := flashclient.NewResults([]any{})
		json.NewEncoder(w).Encode(data)
	}
}
