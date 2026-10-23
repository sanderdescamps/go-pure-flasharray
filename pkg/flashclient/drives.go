package flashclient

import (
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

func (fa *FlashClient) GetDrives() ([]Drive, error) {
	err := fa.RefreshSession()
	if err != nil {
		return nil, fmt.Errorf("failed to refresh session: %v", err)
	}

	uri := "/drives"
	result := Results[Drive]{}
	res, err := fa.RestClient.R().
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

	return result.Items, nil
}
