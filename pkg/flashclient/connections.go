package flashclient

import (
	"context"
	"fmt"
	"strings"
)

type ProtocolEndpoint struct {
	Id   string `json:"id"`
	Name string `json:"name"`
}

type Connection struct {
	Host             HostShort        `json:"host"`
	HostGroup        HostGroupShort   `json:"host_group"`
	Lun              *int64           `json:"lun"`
	NSID             *int64           `json:"nsid"`
	ProtocolEndpoint ProtocolEndpoint `json:"protocol_endpoint"`
	Volume           VolumeShort      `json:"volume"`
}

type ConnectionPostBody struct {
	Lun              *int64            `json:"lun,omitempty"`
	ProtocolEndpoint *ProtocolEndpoint `json:"protocol_endpoint,omitempty"`
}

func (fa *FlashClient) GetConnections(ctx context.Context) ([]Connection, error) {
	err := fa.RefreshSession(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to refresh session: %w", err)
	}

	uri := "/connections"
	result := Results[Connection]{}
	res, err := fa.RestClient.R().SetContext(ctx).
		SetResult(&result).
		Get(uri)
	if err != nil {
		return nil, fmt.Errorf("failed to get connections: %v", err)
	} else if res.IsError() {
		if PureErrorResponse, ok := res.Error().(*PureErrorResponse); ok {
			return nil, fmt.Errorf("failed to get connections: %w", PureErrorResponse)
		}
		return nil, fmt.Errorf("failed to get connections, got status code %d", res.StatusCode())
	}

	return collectPages(fa, res, result)
}

func (fa *FlashClient) GetConnectionsWithFilter(ctx context.Context, filter ...Filter) ([]Connection, error) {
	err := fa.RefreshSession(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to refresh session: %w", err)
	}

	uri := "/connections"
	result := Results[Connection]{}
	req := fa.RestClient.R().SetContext(ctx).
		SetResult(&result)
	if len(filter) > 0 {
		f := &QueryParams{}
		for _, opt := range filter {
			opt(f)
		}
		for _, param := range *f.GetAllowedParam([]string{"host_names", "host_group_names", "volume_ids", "volume_names"}) {
			req.SetQueryParam(param.Key, strings.Join(param.Values, ","))
		}
	}
	res, err := req.Get(uri)
	if err != nil {
		return nil, fmt.Errorf("failed to get connections: %v", err)
	} else if res.IsError() {
		if PureErrorResponse, ok := res.Error().(*PureErrorResponse); ok {
			return nil, fmt.Errorf("failed to get connections: %w", PureErrorResponse)
		}
		return nil, fmt.Errorf("failed to get connections, got status code %d", res.StatusCode())
	}

	return collectPages(fa, res, result)
}

func (fa *FlashClient) CreateHostConnections(ctx context.Context, hostNames []string, volumeIds []string, post ConnectionPostBody) ([]Connection, error) {
	err := fa.RefreshSession(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to refresh session: %w", err)
	}

	uri := "/connections"
	result := Results[Connection]{}
	res, err := fa.RestClient.R().SetContext(ctx).
		SetBody(post).
		SetQueryParam("host_names", strings.Join(hostNames, ",")).
		SetQueryParam("volume_ids", strings.Join(volumeIds, ",")).
		SetResult(&result).
		Post(uri)
	if err != nil {
		return nil, fmt.Errorf("failed to create connection: %v", err)
	} else if res.IsError() {
		if PureErrorResponse, ok := res.Error().(*PureErrorResponse); ok {
			return nil, fmt.Errorf("failed to create connection: %w", PureErrorResponse)
		}
		return nil, fmt.Errorf("failed to create connection, got status code %d", res.StatusCode())
	}

	return result.Items, nil
}

func (fa *FlashClient) CreateHostGroupConnections(ctx context.Context, hostGroupNames []string, volumeIds []string, post ConnectionPostBody) ([]Connection, error) {
	err := fa.RefreshSession(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to refresh session: %w", err)
	}

	uri := "/connections"
	result := Results[Connection]{}
	res, err := fa.RestClient.R().SetContext(ctx).
		SetBody(post).
		SetQueryParam("host_group_names", strings.Join(hostGroupNames, ",")).
		SetQueryParam("volume_ids", strings.Join(volumeIds, ",")).
		SetResult(&result).
		Post(uri)
	if err != nil {
		return nil, fmt.Errorf("failed to create connection: %v", err)
	} else if res.IsError() {
		if PureErrorResponse, ok := res.Error().(*PureErrorResponse); ok {
			return nil, fmt.Errorf("failed to create connection: %w", PureErrorResponse)
		}
		return nil, fmt.Errorf("failed to create connection, got status code %d", res.StatusCode())
	}

	return result.Items, nil
}

func (fa *FlashClient) DeleteHostConnections(ctx context.Context, hostNames []string, volumeIds []string) error {
	err := fa.RefreshSession(ctx)
	if err != nil {
		return fmt.Errorf("failed to refresh session: %w", err)
	}

	uri := "/connections"
	res, err := fa.RestClient.R().SetContext(ctx).
		SetQueryParam("host_names", strings.Join(hostNames, ",")).
		SetQueryParam("volume_ids", strings.Join(volumeIds, ",")).
		Delete(uri)
	if err != nil {
		return fmt.Errorf("failed to delete connection: %v", err)
	} else if res.IsError() {
		if PureErrorResponse, ok := res.Error().(*PureErrorResponse); ok {
			return fmt.Errorf("failed to delete connection: %w", PureErrorResponse)
		}
		return fmt.Errorf("failed to delete connection, got status code %d", res.StatusCode())
	}

	return nil
}

func (fa *FlashClient) DeleteHostGroupConnections(ctx context.Context, hostGroupNames []string, volumeIds []string) error {
	err := fa.RefreshSession(ctx)
	if err != nil {
		return fmt.Errorf("failed to refresh session: %w", err)
	}

	uri := "/connections"
	res, err := fa.RestClient.R().SetContext(ctx).
		SetQueryParam("host_group_names", strings.Join(hostGroupNames, ",")).
		SetQueryParam("volume_ids", strings.Join(volumeIds, ",")).
		Delete(uri)
	if err != nil {
		return fmt.Errorf("failed to delete connection: %v", err)
	} else if res.IsError() {
		if PureErrorResponse, ok := res.Error().(*PureErrorResponse); ok {
			return fmt.Errorf("failed to delete connection: %w", PureErrorResponse)
		}
		return fmt.Errorf("failed to delete connection, got status code %d", res.StatusCode())
	}

	return nil
}
