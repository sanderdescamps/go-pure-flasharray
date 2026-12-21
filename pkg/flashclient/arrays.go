package flashclient

import (
	"context"
	"fmt"
)

type Array struct {
	Id                string            `json:"id"`
	Name              string            `json:"name"`
	Banner            string            `json:"banner"`
	Capacity          float64           `json:"capacity"`
	ConsoleLock       bool              `json:"console_lock_enabled"`
	Encryption        Encryption        `json:"encryption"`
	EradicationConfig EradicationConfig `json:"eradication_config"`
	IdleTimeout       int               `json:"idle_timeout"`
	NtpServers        []string          `json:"ntp_servers"`
	Os                string            `json:"os"`
	Parity            float64           `json:"parity"`
	SCSITimeout       int               `json:"scsi_timeout"`
	Space             Space             `json:"space"`
	Version           string            `json:"version"`
}

type ArrayShort struct {
	Id             string  `json:"id"`
	Name           string  `json:"name"`
	FrozenAt       int     `json:"frozen_at"`
	MediatorStatus string  `json:"mediator_status"`
	PreElected     bool    `json:"pre_elected"`
	Progress       float64 `json:"progress"`
	Status         string  `json:"status"`
}

type ArrayTiny struct {
	FixedReference
}

type Context struct {
	FixedReference
}

type Encryption struct {
	DataAtRest    DataAtRest `json:"data_at_rest"`
	ModuleVersion string     `json:"module_version"`
}

type DataAtRest struct {
	Algorithm string `json:"algorithm"`
	Enabled   bool   `json:"enabled"`
}

type EradicationConfig struct {
	EradicationDelay  *int    `json:"eradication_delay,omitempty"`
	ManualEradication *string `json:"manual_eradication"`
}

func (fa *FlashClient) GetArrays(ctx context.Context) ([]Array, error) {
	err := fa.RefreshSession(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to refresh session: %w", err)
	}

	uri := "/arrays"
	result := Results[Array]{}
	res, err := fa.RestClient.R().SetContext(ctx).
		SetResult(&result).
		Get(uri)
	if err != nil {
		return nil, fmt.Errorf("failed to get arrays: %v", err)
	} else if res.IsError() {
		if PureErrorResponse, ok := res.Error().(*PureErrorResponse); ok {
			return nil, fmt.Errorf("failed to get arrays: %w", PureErrorResponse)
		}
		return nil, fmt.Errorf("failed to get arrays, got status code %d", res.StatusCode())
	}

	return collectPages(fa, res, result)
}

func (fa *FlashClient) GetArray(ctx context.Context) (*Array, error) {
	arrays, err := fa.GetArrays(ctx)
	if err != nil {
		return nil, err
	} else if len(arrays) == 0 {
		return nil, ErrNotFound
	}
	return &arrays[0], nil
}
