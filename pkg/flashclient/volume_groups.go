package flashclient

import (
	"context"
	"fmt"
	"net/http"
)

type VolumeGroup struct {
	VolumeGroupShort
	DestroyableReference
	QoS                Qos                `json:"qos"`
	Pod                PodShort           `json:"pod"`
	PriorityAdjustment PriorityAdjustment `json:"priority_adjustment"`
	Space              Space              `json:"space"`
}

type VolumeGroupShort struct {
	FixedReference
}

type VolumeGroupPost struct {
	PriorityAdjustment *PriorityAdjustment `json:"priority_adjustment,omitempty"`
	QoS                *Qos                `json:"qos,omitempty"`
}

type VolumeGroupPatch struct {
	Name               *string             `json:"name,omitempty"`
	Destroyed          *bool               `json:"destroyed,omitempty"`
	PriorityAdjustment *PriorityAdjustment `json:"priority_adjustment,omitempty"`
	QoS                *Qos                `json:"qos,omitempty"`
}

type VolumeGroupMember struct {
	Group  VolumeGroupShort `json:"group"`
	Member VolumeShort      `json:"member"`
}

func (fa *FlashClient) GetVolumeGroups(ctx context.Context) ([]VolumeGroup, error) {
	err := fa.RefreshSession(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to refresh session: %w", err)
	}

	uri := "/volume-groups"
	result := Results[VolumeGroup]{}
	res, err := fa.RestClient.R().SetContext(ctx).
		SetResult(&result).
		Get(uri)
	if err != nil {
		return nil, err
	} else if res.IsError() {
		if PureErrorResponse, ok := res.Error().(*PureErrorResponse); ok {
			return nil, fmt.Errorf("failed to get volume groups: %w", PureErrorResponse)
		}
		return nil, fmt.Errorf("failed to get volume groups, got status code %d", res.StatusCode())
	}
	return collectPages(fa, res, result)
}

func (fa *FlashClient) GetVolumeGroup(ctx context.Context, id string) (*VolumeGroup, error) {
	err := fa.RefreshSession(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to refresh session: %w", err)
	}

	uri := "/volume-groups"
	result := Results[VolumeGroup]{}
	res, err := fa.RestClient.R().SetContext(ctx).
		SetQueryParam("ids", id).
		SetResult(&result).
		Get(uri)
	if err != nil {
		return nil, err
	} else if res.StatusCode() == http.StatusNotFound {
		return nil, fmt.Errorf("volume group with ID %s not found: %w", id, ErrNotFound)
	} else if res.IsError() {
		if PureErrorResponse, ok := res.Error().(*PureErrorResponse); ok {
			return nil, fmt.Errorf("failed to get volume groups: %w", PureErrorResponse)
		}
		return nil, fmt.Errorf("failed to get volume groups, got status code %d", res.StatusCode())
	} else if len(result.Items) < 1 {
		return nil, fmt.Errorf("volume group with ID %s not found: %w", id, ErrNotFound)
	}
	return &result.Items[0], nil
}

func (fa *FlashClient) GetVolumeGroupByName(ctx context.Context, name string) (*VolumeGroup, error) {
	err := fa.RefreshSession(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to refresh session: %w", err)
	}

	uri := "/volume-groups"
	result := Results[VolumeGroup]{}
	res, err := fa.RestClient.R().SetContext(ctx).
		SetQueryParam("names", name).
		SetResult(&result).
		Get(uri)
	if err != nil {
		return nil, err
	} else if res.StatusCode() == http.StatusNotFound {
		return nil, fmt.Errorf("volume group with name %s not found: %w", name, ErrNotFound)
	} else if res.IsError() {
		if PureErrorResponse, ok := res.Error().(*PureErrorResponse); ok {
			return nil, fmt.Errorf("failed to get volume groups: %w", PureErrorResponse)
		}
		return nil, fmt.Errorf("failed to get volume groups, got status code %d", res.StatusCode())
	} else if len(result.Items) < 1 {
		return nil, fmt.Errorf("volume group with name %s not found: %w", name, ErrNotFound)
	}

	return &result.Items[0], nil
}

func (fa *FlashClient) CreateVolumeGroup(ctx context.Context, name string, vGroupPost VolumeGroupPost) (*VolumeGroup, error) {
	err := fa.RefreshSession(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to refresh session: %w", err)
	}

	uri := "/volume-groups"
	result := Results[VolumeGroup]{}
	res, err := fa.RestClient.R().SetContext(ctx).
		SetQueryParam("names", name).
		SetBody(&vGroupPost).
		SetResult(&result).
		Post(uri)
	if err != nil {
		return nil, err
	} else if res.IsError() {
		if PureErrorResponse, ok := res.Error().(*PureErrorResponse); ok {
			return nil, fmt.Errorf("failed to create volume group: %w", PureErrorResponse)
		}
		return nil, fmt.Errorf("failed to create volume group, got status code %d", res.StatusCode())
	}

	if len(result.Items) == 0 {
		return nil, fmt.Errorf("failed to create volume group, no volume group returned")
	}
	return &result.Items[0], nil
}

func (fa *FlashClient) UpdateVolumeGroup(ctx context.Context, id string, vGroupPatch VolumeGroupPatch) (*VolumeGroup, error) {
	err := fa.RefreshSession(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to refresh session: %w", err)
	}

	uri := "/volume-groups"
	result := Results[VolumeGroup]{}
	res, err := fa.RestClient.R().SetContext(ctx).
		SetQueryParam("ids", id).
		SetBody(&vGroupPatch).
		SetResult(&result).
		Patch(uri)
	if err != nil {
		return nil, err
	} else if res.IsError() {
		if PureErrorResponse, ok := res.Error().(*PureErrorResponse); ok {
			return nil, fmt.Errorf("failed to update volume group: %w", PureErrorResponse)
		}
		return nil, fmt.Errorf("failed to update volume group, got status code %d", res.StatusCode())
	}
	if len(result.Items) == 0 {
		return nil, fmt.Errorf("failed to update volume group, no volume group returned")
	}

	return &result.Items[0], nil
}

func (fa *FlashClient) DestroyVolumeGroup(ctx context.Context, id string) error {
	_, err := fa.UpdateVolumeGroup(ctx, id, VolumeGroupPatch{
		Destroyed: toPtr(true),
	})
	return err
}

func (fa *FlashClient) EradicateVolumeGroup(ctx context.Context, id string) error {
	err := fa.RefreshSession(ctx)
	if err != nil {
		return fmt.Errorf("failed to refresh session: %w", err)
	}

	uri := "/volume-groups"
	res, err := fa.RestClient.R().SetContext(ctx).
		SetQueryParam("ids", id).
		Delete(uri)
	if err != nil {
		return err
	} else if res.IsError() {
		if PureErrorResponse, ok := res.Error().(*PureErrorResponse); ok {
			return fmt.Errorf("failed to eradicate volume group: %w", PureErrorResponse)
		}
		return fmt.Errorf("failed to eradicate volume group, got status code %d", res.StatusCode())
	}
	return nil
}

func (fa *FlashClient) GetVolumeGroupMembers(ctx context.Context, id string) ([]VolumeGroupMember, error) {
	err := fa.RefreshSession(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to refresh session: %w", err)
	}

	uri := "/volume-groups/volumes"
	result := Results[VolumeGroupMember]{}
	res, err := fa.RestClient.R().SetContext(ctx).
		SetQueryParam("group_ids", id).
		SetResult(&result).
		Get(uri)
	if err != nil {
		return nil, err
	} else if res.IsError() {
		if PureErrorResponse, ok := res.Error().(*PureErrorResponse); ok {
			return nil, fmt.Errorf("failed to get volume group members: %w", PureErrorResponse)
		}
		return nil, fmt.Errorf("failed to get volume group members, got status code %d", res.StatusCode())
	}
	return collectPages(fa, res, result)
}
