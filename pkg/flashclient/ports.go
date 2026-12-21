package flashclient

import (
	"context"
	"fmt"
)

type Port struct {
	Name     string `json:"name"`
	Iqn      string `json:"iqn"`
	Nqn      string `json:"nqn"`
	Portal   string `json:"portal"`
	Wwn      string `json:"wwn"`
	Failover string `json:"failover"`
}

func (fa *FlashClient) GetPorts(ctx context.Context) ([]Port, error) {
	err := fa.RefreshSession(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to refresh session: %w", err)
	}

	uri := "/ports"
	result := Results[Port]{}
	res, err := fa.RestClient.R().SetContext(ctx).
		SetResult(&result).
		Get(uri)
	if err != nil {
		return nil, err
	} else if res.IsError() {
		if PureErrorResponse, ok := res.Error().(*PureErrorResponse); ok {
			return nil, fmt.Errorf("failed to get ports: %w", PureErrorResponse)
		}
		return nil, fmt.Errorf("failed to get ports, got status code %d", res.StatusCode())
	}
	return collectPages(fa, res, result)
}
