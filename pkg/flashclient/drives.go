package flashclient

import (
	"context"
	"fmt"
)

type Drive struct {
	NoIdReference
	Details  string  `json:"details"`
	Capacity float64 `json:"capacity"`
	Protocol string  `json:"protocol"`
	Status   string  `json:"status"`
	Type     string  `json:"type"`
}

func (fa *FlashClient) GetDrives(ctx context.Context) ([]Drive, error) {
	err := fa.RefreshSession(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to refresh session: %w", err)
	}

	uri := "/drives"
	result := Results[Drive]{}
	res, err := fa.RestClient.R().SetContext(ctx).
		SetResult(&result).
		Get(uri)
	if err != nil {
		return nil, err
	} else if res.IsError() {
		if PureErrorResponse, ok := res.Error().(*PureErrorResponse); ok {
			return nil, fmt.Errorf("failed to get drives: %w", PureErrorResponse)
		}
		return nil, fmt.Errorf("failed to get drives, got status code %d", res.StatusCode())
	}

	return collectPages(fa, res, result)
}
