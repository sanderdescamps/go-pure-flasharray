package flashclient

import (
	"context"
	"fmt"
)

type Hardware struct {
	NoIdReference
	Details         string `json:"details"`
	IdentityEnabled bool   `json:"identity_enabled"`
	Index           int    `json:"index"`
	Model           string `json:"model"`
	Serial          string `json:"serial"`
	Slot            int    `json:"slot"`
	Speed           int    `json:"speed"`
	Status          string `json:"status"`
	Temperature     int    `json:"temperature"`
	Type            string `json:"type"`
	Voltage         int    `json:"voltage"`
}

func (fa *FlashClient) GetHardware(ctx context.Context) ([]Hardware, error) {
	err := fa.RefreshSession(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to refresh session: %w", err)
	}

	uri := "/hardware"
	result := Results[Hardware]{}
	res, err := fa.RestClient.R().SetContext(ctx).
		SetResult(&result).
		Get(uri)
	if err != nil {
		return nil, err
	} else if res.IsError() {
		if PureErrorResponse, ok := res.Error().(*PureErrorResponse); ok {
			return nil, fmt.Errorf("failed to get hardware: %w", PureErrorResponse)
		}
		return nil, fmt.Errorf("failed to get hardware, got status code %d", res.StatusCode())
	}
	return collectPages(fa, res, result)
}
