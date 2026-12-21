package flashclient

import (
	"context"
	"crypto/tls"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/go-resty/resty/v2"
)

var UserAgentVersion string = "development"

var FARestUserAgentBase string = "Dev_Pure_FA_OpenMetrics_exporter"

var FARestUserAgent string = FARestUserAgentBase + "/" + UserAgentVersion

type FlashClient struct {
	apiToken   string
	RestClient *resty.Client

	endPoint   string
	apiVersion string
	insecure   bool
	xAuthToken *Token
	xRequestID string
	tokenLock  sync.Mutex
}

type Token struct {
	Token   string    `json:"token"`
	Expires time.Time `json:"expires"`
}

func (t *Token) IsExpired() bool {
	return time.Until(t.Expires) < 0
}

func (t *Token) ExpiresSoon() bool {
	return time.Until(t.Expires) < 30*time.Second
}

func (fa *FlashClient) RefreshSession(ctx context.Context) error {
	fa.tokenLock.Lock()
	defer fa.tokenLock.Unlock()
	if fa.xAuthToken == nil || (!fa.xAuthToken.Expires.IsZero() && fa.xAuthToken.ExpiresSoon()) {
		// Get new token
		res, err := resty.New().
			SetBaseURL(fa.endPoint + "/api/" + fa.apiVersion).
			SetTransport(&http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: fa.insecure}}).
			R().
			SetContext(ctx).
			SetHeaders(map[string]string{
				"Content-Type": "application/json",
				"Accept":       "application/json",
				"X-Request-ID": fa.xRequestID,
				"api-token":    fa.apiToken,
			}).
			// SetResult(&result).
			Post("/login")
		if err != nil {
			if res != nil {
				return fmt.Errorf("failed to login, error: %w, response: %s", err, res.String())
			}
			return fmt.Errorf("failed to login, error: %w", err)
		} else if res.IsError() {
			return fmt.Errorf("failed to login, status code: %d, response: %s", res.StatusCode(), res.String())
		}

		xAuthToken := res.Header().Get("x-auth-token")
		if xAuthToken == "" {
			return fmt.Errorf("login response missing x-auth-token header")
		}

		fa.xAuthToken = &Token{Token: xAuthToken}
	}
	return nil
}

func (fa *FlashClient) requestAuthToken(ctx context.Context) (string, error) {
	if err := fa.RefreshSession(ctx); err != nil {
		return "", err
	}

	fa.tokenLock.Lock()
	defer fa.tokenLock.Unlock()
	if fa.xAuthToken == nil {
		return "", fmt.Errorf("session token is unavailable after refresh")
	}
	return fa.xAuthToken.Token, nil
}

func (fa *FlashClient) invalidateSessionToken(token string) {
	if token == "" {
		return
	}

	fa.tokenLock.Lock()
	defer fa.tokenLock.Unlock()
	if fa.xAuthToken != nil && fa.xAuthToken.Token == token {
		fa.xAuthToken = nil
	}
}

func GetAPISupportedVersions(ctx context.Context, endpoint string, insecure bool) (ApiVersions, error) {
	endpoint = CleanURI(endpoint)

	type ResponseBody struct {
		Versions []string `json:"version"`
	}

	client := resty.New().SetTLSClientConfig(&tls.Config{InsecureSkipVerify: insecure})

	result := new(ResponseBody)
	res, err := client.R().
		SetContext(ctx).
		SetResult(&result).
		Get(endpoint + "/api/api_version")
	if err != nil {
		return nil, err
	} else if res.IsError() {
		return nil, fmt.Errorf("not a valid FlashArray REST API server, status code: %d, response: %s", res.StatusCode(), res.String())
	} else if len(result.Versions) == 0 {
		return nil, fmt.Errorf("not a valid FlashArray REST API version: %v", result.Versions)
	}
	return result.Versions, nil
}

func (fa *FlashClient) GetVersions(ctx context.Context) (ApiVersions, error) {
	return GetAPISupportedVersions(ctx, fa.endPoint, fa.insecure)
}

type ClientConfig struct {
	ApiVersion string
	UserAgent  string
	RequestID  string
	Debug      bool
	Insecure   bool
}

func DefaultClientConfig() ClientConfig {
	return ClientConfig{
		ApiVersion: "latest",
		UserAgent:  FARestUserAgent,
		RequestID:  "",
		Debug:      false,
		Insecure:   false,
	}
}

func NewFlashClient(endpoint string, apitoken string, config ...ClientConfig) (*FlashClient, error) {
	var cfg ClientConfig
	if len(config) == 0 {
		cfg = DefaultClientConfig()
	} else if len(config) > 1 {
		return nil, fmt.Errorf("only one ClientConfig can be provided")
	} else {
		cfg = config[0]
	}

	endpoint = CleanURI(endpoint)

	apiVersion := ""
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	apiVersions, err := GetAPISupportedVersions(ctx, endpoint, cfg.Insecure)
	if err != nil {
		return nil, fmt.Errorf("failed to get supported API versions: %w", err)
	}
	latest, err := apiVersions.Latest()
	if err != nil {
		return nil, fmt.Errorf("invalid supported API versions: %w", err)
	}
	if strings.EqualFold(cfg.ApiVersion, "latest") || cfg.ApiVersion == "" {
		apiVersion = latest
	} else {
		for _, version := range apiVersions {
			equal, err := VersionEqual(version, cfg.ApiVersion)
			if err != nil {
				return nil, fmt.Errorf("invalid requested API version: %w", err)
			}
			if equal {
				apiVersion = version
				break
			}
		}
		if apiVersion == "" {
			return nil, fmt.Errorf("API version %s is not supported by the FlashArray, supported versions are: %v", cfg.ApiVersion, apiVersions)
		}
	}

	if less, err := VersionLessThan(apiVersion, "2.0"); err != nil {
		return nil, fmt.Errorf("invalid API version: %w", err)
	} else if less {
		return nil, fmt.Errorf("API version %s is not supported by the FlashArray, minimum supported version is 2.0", apiVersion)
	}

	client := resty.New()
	client.SetBaseURL(endpoint + "/api/" + apiVersion)
	client.SetTLSClientConfig(&tls.Config{InsecureSkipVerify: cfg.Insecure})
	client.SetHeaders(map[string]string{
		"Content-Type": "application/json",
		"Accept":       "application/json",
		"X-Request-ID": cfg.RequestID,
		"User-Agent":   FARestUserAgent + " (" + cfg.UserAgent + ")",
	})
	client.SetError(PureErrorResponse{})

	if cfg.Debug {
		client.SetDebug(true)
	}

	fa := &FlashClient{
		endPoint:   endpoint,
		apiToken:   apitoken,
		apiVersion: apiVersion,
		xRequestID: cfg.RequestID,
		RestClient: client,
		insecure:   cfg.Insecure,
	}
	client.OnBeforeRequest(func(_ *resty.Client, request *resty.Request) error {
		token, err := fa.requestAuthToken(request.Context())
		if err != nil {
			return fmt.Errorf("failed to refresh session: %w", err)
		}
		request.SetHeader("x-auth-token", token)
		return nil
	})
	client.SetRetryCount(1).
		SetRetryWaitTime(0).
		AddRetryCondition(func(response *resty.Response, err error) bool {
			return err == nil && response != nil && response.StatusCode() == http.StatusUnauthorized
		}).
		AddRetryHook(func(response *resty.Response, _ error) {
			if response != nil && response.Request != nil {
				fa.invalidateSessionToken(response.Request.Header.Get("x-auth-token"))
			}
		})

	return fa, nil
}

func (fa *FlashClient) Close(ctx context.Context) error {
	fa.tokenLock.Lock()
	if fa.xAuthToken == nil {
		fa.tokenLock.Unlock()
		return nil
	}
	fa.tokenLock.Unlock()

	resp, err := fa.RestClient.R().SetContext(ctx).Post("/logout")
	if err != nil {
		return fmt.Errorf("failed to logout: %w", err)
	}
	if resp.StatusCode() != http.StatusOK {
		return fmt.Errorf("failed to logout, status code: %d, response: %s", resp.StatusCode(), resp.String())
	}
	fa.invalidateSessionToken(resp.Request.Header.Get("x-auth-token"))
	return nil
}

func (fa *FlashClient) GetAPIVersion() string {
	return fa.apiVersion
}
