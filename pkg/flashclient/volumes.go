package flashclient

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
)

type Qos struct {
	// BandwidthLimit specifies the maximum allowed bandwidth for the volume. Negative values result in no limit.
	BandwidthLimit *int64 `json:"bandwidth_limit"`
	// IopsLimit specifies the maximum allowed IOPS for the volume. Negative values result in no limit.
	IopsLimit *int64 `json:"iops_limit"`
}

// Custom JSON marshal is required to encode negative limits as empty strings. This allows to disable the limit by setting a negative value.
func (qos Qos) MarshalJSON() ([]byte, error) {
	encodeLimit := func(limit *int64) any {
		if limit == nil {
			return nil
		}
		if *limit < 0 {
			return ""
		}
		return *limit
	}

	return json.Marshal(struct {
		BandwidthLimit any `json:"bandwidth_limit,omitempty"`
		IopsLimit      any `json:"iops_limit,omitempty"`
	}{
		BandwidthLimit: encodeLimit(qos.BandwidthLimit),
		IopsLimit:      encodeLimit(qos.IopsLimit),
	})
}

func (qos *Qos) UnmarshalJSON(data []byte) error {
	var encoded struct {
		BandwidthLimit json.RawMessage `json:"bandwidth_limit"`
		IopsLimit      json.RawMessage `json:"iops_limit"`
	}
	if err := json.Unmarshal(data, &encoded); err != nil {
		return err
	}

	decodeLimit := func(data json.RawMessage, current *int64) (*int64, error) {
		if len(data) == 0 {
			return current, nil
		}
		if string(data) == `""` {
			unlimited := int64(-1)
			return &unlimited, nil
		}
		var limit *int64
		if err := json.Unmarshal(data, &limit); err != nil {
			return nil, err
		}
		return limit, nil
	}

	updated := *qos
	var err error
	if updated.BandwidthLimit, err = decodeLimit(encoded.BandwidthLimit, qos.BandwidthLimit); err != nil {
		return fmt.Errorf("invalid bandwidth_limit: %w", err)
	}
	if updated.IopsLimit, err = decodeLimit(encoded.IopsLimit, qos.IopsLimit); err != nil {
		return fmt.Errorf("invalid iops_limit: %w", err)
	}
	*qos = updated
	return nil
}

func NewQosDefault() Qos {
	return Qos{
		BandwidthLimit: nil,
		IopsLimit:      nil,
	}
}

func NewPriorityAdjustmentDefault() PriorityAdjustment {
	return PriorityAdjustment{
		PriorityAdjustmentOperator: "+",
		PriorityAdjustmentValue:    0,
	}
}

type PriorityAdjustment struct {
	PriorityAdjustmentOperator string `json:"priority_adjustment_operator"`
	PriorityAdjustmentValue    int32  `json:"priority_adjustment_value"`
}

type Source struct {
	FixedReference
}

type VolumeShort struct {
	FixedReference
}

type Volume struct {
	VolumeShort
	DestroyableReference
	Context         Context `json:"context"`
	ConnectionCount int     `json:"connection_count"`
	// The volume creation time, measured in milliseconds since the UNIX epoch.
	Created                 int64              `json:"created"`
	HostEncryptionKeyStatus string             `json:"host_encryption_key_status"`
	PriorityAdjustment      PriorityAdjustment `json:"priority_adjustment"`
	Provisioned             int64              `json:"provisioned"`
	QoS                     Qos                `json:"qos"`
	Serial                  string             `json:"serial"`
	Space                   Space              `json:"space"`
	Pod                     *PodShort          `json:"pod"`
	Source                  *Source            `json:"source"`
	Subtype                 string             `json:"subtype"`
	VolumeGroup             VolumeGroupShort   `json:"volume_group"`
	RequestedPromotionState string             `json:"requested_promotion_state"`
	PromotionStatus         string             `json:"promotion_status"`
	Priority                int                `json:"priority"`
}

type VolumePatch struct {
	Destroyed               *bool                   `json:"destroyed,omitempty"`
	Name                    *string                 `json:"name,omitempty"`
	Pod                     *PodShort               `json:"pod,omitempty"`
	PriorityAdjustment      *PriorityAdjustment     `json:"priority_adjustment,omitempty"`
	Provisioned             *int64                  `json:"provisioned,omitempty"`
	QoS                     *Qos                    `json:"qos,omitempty"`
	RequestedPromotionState *string                 `json:"requested_promotion_state,omitempty"`
	VolumeGroup             *VolumePatchVolumeGroup `json:"volume_group,omitempty"`
}

type VolumePatchVolumeGroup struct {
	Name *string `json:"name,omitempty"`
	Id   *string `json:"id,omitempty"`
}

type VolumePost struct {
	Destroyed          *bool               `json:"destroyed,omitempty"`
	PriorityAdjustment *PriorityAdjustment `json:"priority_adjustment,omitempty"`
	Provisioned        int64               `json:"provisioned,omitempty"`
	QoS                *Qos                `json:"qos,omitempty"`
	// The type of volume. Values include `protocol_endpoint` and `regular`.
	Source    *Source `json:"source,omitempty"`
	Overwrite *bool   `json:"-"`
	SubType   string  `json:"subtype,omitempty"`
	Tags      []*Tag  `json:"tags,omitempty"`
}

func (fa *FlashClient) GetVolumes(ctx context.Context) ([]Volume, error) {
	err := fa.RefreshSession(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to refresh session: %w", err)
	}

	uri := "/volumes"
	result := Results[Volume]{}
	res, err := fa.RestClient.R().SetContext(ctx).
		SetResult(&result).
		Get(uri)
	if err != nil {
		return nil, err
	} else if res.IsError() {
		if PureErrorResponse, ok := res.Error().(*PureErrorResponse); ok {
			return nil, fmt.Errorf("failed to get volumes: %w", PureErrorResponse)
		}
		return nil, fmt.Errorf("failed to get volumes, got status code %d", res.StatusCode())
	}

	return result.Items, nil
}

func (fa *FlashClient) GetVolume(ctx context.Context, id string) (*Volume, error) {
	err := fa.RefreshSession(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to refresh session: %w", err)
	}

	uri := "/volumes"
	result := Results[Volume]{}
	res, err := fa.RestClient.R().SetContext(ctx).
		SetQueryParam("ids", id).
		SetResult(&result).
		Get(uri)
	if err != nil {
		return nil, err
	} else if res.StatusCode() == http.StatusNotFound {
		return nil, fmt.Errorf("volume with ID %s not found: %w", id, ErrNotFound)
	} else if res.IsError() {
		if PureErrorResponse, ok := res.Error().(*PureErrorResponse); ok {
			return nil, fmt.Errorf("failed to get volumes: %w", PureErrorResponse)
		}
		return nil, fmt.Errorf("failed to get volumes, got status code %d", res.StatusCode())
	}

	if len(result.Items) == 0 {
		return nil, fmt.Errorf("volume with ID %s not found: %w", id, ErrNotFound)
	}
	return &result.Items[0], nil
}

func (fa *FlashClient) GetVolumeByName(ctx context.Context, name string) (*Volume, error) {
	err := fa.RefreshSession(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to refresh session: %w", err)
	}

	uri := "/volumes"
	result := Results[Volume]{}
	res, err := fa.RestClient.R().SetContext(ctx).
		SetQueryParam("names", name).
		SetResult(&result).
		Get(uri)
	if err != nil {
		return nil, err
	} else if res.StatusCode() == http.StatusNotFound {
		return nil, fmt.Errorf("volume with name %s not found: %w", name, ErrNotFound)
	} else if res.IsError() {
		if PureErrorResponse, ok := res.Error().(*PureErrorResponse); ok {
			return nil, fmt.Errorf("failed to get volumes: %w", PureErrorResponse)
		}
		return nil, fmt.Errorf("failed to get volumes, got status code %d", res.StatusCode())
	} else if len(result.Items) < 1 {
		return nil, fmt.Errorf("volume with name %s not found: %w", name, ErrNotFound)
	}

	return &result.Items[0], nil
}

func (fa *FlashClient) UpdateVolume(ctx context.Context, id string, volumePatch VolumePatch) (*Volume, error) {
	err := fa.RefreshSession(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to refresh session: %w", err)
	}

	uri := "/volumes"
	result := Results[Volume]{}
	res, err := fa.RestClient.R().SetContext(ctx).
		SetQueryParam("ids", id).
		SetBody(&volumePatch).
		SetResult(&result).
		Patch(uri)
	if err != nil {
		return nil, err
	} else if res.IsError() {
		if PureErrorResponse, ok := res.Error().(*PureErrorResponse); ok {
			return nil, fmt.Errorf("failed to update volume: %w", PureErrorResponse)
		}
		return nil, fmt.Errorf("failed to update volume, got status code %d", res.StatusCode())
	}
	if len(result.Items) == 0 {
		return nil, fmt.Errorf("failed to update volume, no volume returned")
	}

	return &result.Items[0], nil
}

// CreateVolume creates a new volume with the specified name and properties.
//
// To add the volume to a volume group, use "{volume-group}/{volume}" as the name, where {volume-group} is the name of
// the volume group and {volume} the name of the new volume. Make sure the volume group already exists before creating the volume.
func (fa *FlashClient) CreateVolume(ctx context.Context, name string, volumePost VolumePost) (*Volume, error) {
	err := fa.RefreshSession(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to refresh session: %w", err)
	}

	uri := "/volumes"
	result := Results[Volume]{}
	req := fa.RestClient.R().SetContext(ctx).
		SetQueryParam("names", name).
		SetBody(&volumePost).
		SetResult(&result)
	if volumePost.Source != nil {
		if volumePost.Overwrite != nil {
			req.SetQueryParam("overwrite", strconv.FormatBool(*volumePost.Overwrite))
		} else {
			return nil, fmt.Errorf("overwrite must be specified when source is provided")
		}
	}

	res, err := req.Post(uri)
	if err != nil {
		return nil, err
	} else if res.IsError() {
		if PureErrorResponse, ok := res.Error().(*PureErrorResponse); ok {
			return nil, fmt.Errorf("failed to create volume: %w", PureErrorResponse)
		}
		return nil, fmt.Errorf("failed to create volume, got status code %d body: %v", res.StatusCode(), res.String())
	}

	if len(result.Items) == 0 {
		return nil, fmt.Errorf("failed to create volume, no volume returned")
	}
	return &result.Items[0], nil
}

// RestoreVolume restores a volume from a snapshot or another source.
// The 'overwrite' parameter must be specified when the source is provided.
func (fa *FlashClient) RestoreVolume(ctx context.Context, name string, overwrite bool, volumePost VolumePost) (*Volume, error) {
	err := fa.RefreshSession(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to refresh session: %w", err)
	}

	uri := "/volumes"
	result := Results[Volume]{}
	req := fa.RestClient.R().SetContext(ctx).
		SetQueryParam("names", name).
		SetBody(&volumePost).
		SetResult(&result)
	if volumePost.Source != nil {
		if volumePost.Overwrite != nil {
			req.SetQueryParam("overwrite", strconv.FormatBool(*volumePost.Overwrite))
		} else {
			return nil, fmt.Errorf("overwrite must be specified when source is provided")
		}
	}

	res, err := req.Post(uri)
	if err != nil {
		return nil, err
	} else if res.IsError() {
		if PureErrorResponse, ok := res.Error().(*PureErrorResponse); ok {
			return nil, fmt.Errorf("failed to create volume: %w", PureErrorResponse)
		}
		return nil, fmt.Errorf("failed to create volume, got status code %d body: %v", res.StatusCode(), res.String())
	}

	if len(result.Items) == 0 {
		return nil, fmt.Errorf("failed to create volume, no volume returned")
	}
	return &result.Items[0], nil
}

func (fa *FlashClient) EradicateVolume(ctx context.Context, id string) error {
	err := fa.RefreshSession(ctx)
	if err != nil {
		return fmt.Errorf("failed to refresh session: %w", err)
	}

	uri := "/volumes"
	res, err := fa.RestClient.R().SetContext(ctx).
		SetQueryParam("ids", id).
		Delete(uri)
	if err != nil {
		return err
	} else if res.IsError() {
		if PureErrorResponse, ok := res.Error().(*PureErrorResponse); ok {
			return fmt.Errorf("failed to eradicate volume: %w", PureErrorResponse)
		}
		return fmt.Errorf("failed to eradicate volume, got status code %d", res.StatusCode())
	}

	return nil
}

func (fa *FlashClient) DestroyVolume(ctx context.Context, id string) error {
	_, err := fa.UpdateVolume(ctx, id, VolumePatch{
		Destroyed: new(true),
	})

	return err
}
