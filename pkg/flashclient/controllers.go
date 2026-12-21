package flashclient

import (
	"context"
	"fmt"
)

type Controller struct {
	Name      string `json:"name"`
	Mode      string `json:"mode"`
	Model     string `json:"model"`
	Status    string `json:"status"`
	Type      string `json:"type"`
	Version   string `json:"version"`
	ModeSince int64  `json:"mode_since"`
}

func (fa *FlashClient) GetControllers(ctx context.Context) ([]Controller, error) {
	err := fa.RefreshSession(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to refresh session: %w", err)
	}
	uri := "/controllers"
	result := Results[Controller]{}
	res, err := fa.RestClient.R().SetContext(ctx).
		SetResult(&result).
		Get(uri)
	if err != nil {
		return nil, err
	} else if res.IsError() {
		if PureErrorResponse, ok := res.Error().(*PureErrorResponse); ok {
			return nil, fmt.Errorf("failed to get controllers: %w", PureErrorResponse)
		}
		return nil, fmt.Errorf("failed to get controllers, got status code %d", res.StatusCode())
	}
	return collectPages(fa, res, result)
}
