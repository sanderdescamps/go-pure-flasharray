package flashclient

import (
	"context"
	"fmt"
	"net/http"
	"strings"
)

type HostGroup struct {
	HostGroupShort
	DestroyableReference

	// ConnectionCount is the number of volumes connected to the host group
	ConnectionCount int64 `json:"connection_count,omitempty"`

	// HostCount is the number of hosts in the host group
	HostCount int64 `json:"host_count,omitempty"`

	// IsLocal indicates if the host group belongs to the current array (true)
	// or a remote array (false)
	IsLocal bool `json:"is_local,omitempty"`

	// Space displays provisioned and physical storage consumption information
	Space *Space `json:"space,omitempty"`
}

type HostGroupShort struct {
	NoIdReference
}

type HostGroupPatchBody struct {
	// A user-specified name. The name must be locally unique and can be changed.
	Name string `json:"name,omitempty"`
}

type HostGroupMember struct {
	Group  HostGroupShort `json:"group,omitempty"`
	Member HostShort      `json:"member"`
}

func (fa *FlashClient) GetHostGroups(ctx context.Context) ([]HostGroup, error) {
	err := fa.RefreshSession(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to refresh session: %w", err)
	}

	uri := "/host-groups"
	result := Results[HostGroup]{}
	res, err := fa.RestClient.R().SetContext(ctx).
		SetResult(&result).
		Get(uri)
	if err != nil {
		return nil, err
	} else if res.IsError() {
		if PureErrorResponse, ok := res.Error().(*PureErrorResponse); ok {
			return nil, fmt.Errorf("failed to get host groups: %w", PureErrorResponse)
		}
		return nil, fmt.Errorf("failed to get host groups, got status code %d", res.StatusCode())
	}

	return collectPages(fa, res, result)
}

func (fa *FlashClient) GetHostGroup(ctx context.Context, name string) (*HostGroup, error) {
	err := fa.RefreshSession(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to refresh session: %w", err)
	}

	uri := "/host-groups"
	result := Results[HostGroup]{}
	res, err := fa.RestClient.R().SetContext(ctx).
		SetQueryParam("names", name).
		SetResult(&result).
		Get(uri)
	if err != nil {
		return nil, err
	} else if res.StatusCode() == http.StatusNotFound {
		return nil, fmt.Errorf("host group with name %s not found: %w", name, ErrNotFound)
	} else if res.IsError() {
		if PureErrorResponse, ok := res.Error().(*PureErrorResponse); ok {
			return nil, fmt.Errorf("failed to get host groups: %w", PureErrorResponse)
		}
		return nil, fmt.Errorf("failed to get host groups, got status code %d", res.StatusCode())
	} else if len(result.Items) < 1 {
		return nil, fmt.Errorf("host group with name %s not found: %w", name, ErrNotFound)
	}

	return &result.Items[0], nil
}

func (fa *FlashClient) GetHostGroupWithFilter(ctx context.Context, filter ...Filter) (*HostGroup, error) {
	err := fa.RefreshSession(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to refresh session: %w", err)
	}

	uri := "/host-groups"
	result := Results[HostGroup]{}
	req := fa.RestClient.R().SetContext(ctx).
		SetResult(&result)

	if len(filter) > 0 {
		f := &QueryParams{}
		for _, opt := range filter {
			opt(f)
		}
		for _, param := range *f.GetAllowedParam([]string{"names", "destroyed"}) {
			req.SetQueryParam(param.Key, strings.Join(param.Values, ","))
		}
	}

	res, err := req.Get(uri)
	if err != nil {
		return nil, err
	} else if res.StatusCode() == http.StatusNotFound {
		return nil, fmt.Errorf("host group not found: %w", ErrNotFound)
	} else if res.IsError() {
		if PureErrorResponse, ok := res.Error().(*PureErrorResponse); ok {
			return nil, fmt.Errorf("failed to get host groups: %w", PureErrorResponse)
		}
		return nil, fmt.Errorf("failed to get host groups, got status code %d", res.StatusCode())
	} else if len(result.Items) < 1 {
		return nil, fmt.Errorf("host group not found: %w", ErrNotFound)
	}

	return &result.Items[0], nil
}

func (fa *FlashClient) CreateHostGroup(ctx context.Context, name string) (*HostGroup, error) {
	err := fa.RefreshSession(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to refresh session: %w", err)
	}

	uri := "/host-groups"
	result := Results[HostGroup]{}
	res, err := fa.RestClient.R().SetContext(ctx).
		SetQueryParam("names", name).
		SetResult(&result).
		Post(uri)
	if err != nil {
		return nil, err
	} else if res.IsError() {
		if PureErrorResponse, ok := res.Error().(*PureErrorResponse); ok {
			return nil, fmt.Errorf("failed to create host group %s: %w", name, PureErrorResponse)
		}
		return nil, fmt.Errorf("failed to create host group %s, got status code %d", name, res.StatusCode())
	}
	if len(result.Items) == 0 {
		return nil, fmt.Errorf("failed to create host group, no host group returned")
	}

	return &result.Items[0], nil
}

func (fa *FlashClient) UpdateHostGroup(ctx context.Context, name string, patch HostGroupPatchBody) (*HostGroup, error) {
	err := fa.RefreshSession(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to refresh session: %w", err)
	}

	uri := "/host-groups"
	result := Results[HostGroup]{}
	res, err := fa.RestClient.R().SetContext(ctx).
		SetQueryParam("names", name).
		SetBody(&patch).
		SetResult(&result).
		Patch(uri)
	if err != nil {
		return nil, err
	} else if res.IsError() {
		if PureErrorResponse, ok := res.Error().(*PureErrorResponse); ok {
			return nil, fmt.Errorf("failed to update host group %s: %w", name, PureErrorResponse)
		}
		return nil, fmt.Errorf("failed to update host group %s, got status code %d", name, res.StatusCode())
	}
	if len(result.Items) == 0 {
		return nil, fmt.Errorf("failed to update host group, no host group returned")
	}

	return &result.Items[0], nil
}

func (fa *FlashClient) DeleteHostGroup(ctx context.Context, name string) error {
	err := fa.RefreshSession(ctx)
	if err != nil {
		return fmt.Errorf("failed to refresh session: %w", err)
	}

	uri := "/host-groups"
	res, err := fa.RestClient.R().SetContext(ctx).
		SetQueryParam("names", name).
		Delete(uri)
	if err != nil {
		return err
	} else if res.IsError() {
		if PureErrorResponse, ok := res.Error().(*PureErrorResponse); ok {
			return fmt.Errorf("failed to delete host group %s: %w", name, PureErrorResponse)
		}
		return fmt.Errorf("failed to delete host group %s, got status code %d", name, res.StatusCode())
	}

	return nil
}

// GetHostGroupMembers returns all the HostGroupsMembers for a certain host group.
func (fa *FlashClient) GetHostGroupMembers(ctx context.Context, hostGroupName string) ([]HostGroupMember, error) {
	return fa.GetHostGroupMembersWithFilter(
		ctx, WithGroupNames(hostGroupName),
	)
}

func (fa *FlashClient) GetHostGroupMembersWithFilter(ctx context.Context, filter ...Filter) ([]HostGroupMember, error) {
	err := fa.RefreshSession(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to refresh session: %w", err)
	}

	uri := "/host-groups/hosts"
	result := Results[HostGroupMember]{}
	req := fa.RestClient.R().SetContext(ctx).
		SetResult(&result)

	if len(filter) > 0 {
		f := &QueryParams{}
		for _, opt := range filter {
			opt(f)
		}
		for _, param := range *f.GetAllowedParam([]string{"group_names", "member_names"}) {
			req.SetQueryParam(param.Key, strings.Join(param.Values, ","))
		}
	}

	res, err := req.Get(uri)
	if err != nil {
		return nil, err
	} else if res.IsError() {
		if PureErrorResponse, ok := res.Error().(*PureErrorResponse); ok {
			return nil, fmt.Errorf("failed to get host group members: %w", PureErrorResponse)
		}
		return nil, fmt.Errorf("failed to get host group members, got status code %d", res.StatusCode())
	}

	return collectPages(fa, res, result)
}

// AddHostGroupMembers adds members to a host group. It returns the added members.
func (fa *FlashClient) AddHostGroupMembers(ctx context.Context, hostGroupName string, hostNames []string) ([]HostGroupMember, error) {
	err := fa.RefreshSession(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to refresh session: %w", err)
	}

	uri := "/host-groups/hosts"
	result := Results[HostGroupMember]{}
	res, err := fa.RestClient.R().SetContext(ctx).
		SetQueryParam("group_names", hostGroupName).
		SetQueryParam("member_names", strings.Join(hostNames, ",")).
		SetResult(&result).
		Post(uri)
	if err != nil {
		return nil, err
	} else if res.IsError() {
		if PureErrorResponse, ok := res.Error().(*PureErrorResponse); ok {
			return nil, fmt.Errorf("failed to add members to host group %s: %w", hostGroupName, PureErrorResponse)
		}
		return nil, fmt.Errorf("failed to add members to host group %s, got status code %d", hostGroupName, res.StatusCode())
	}

	return result.Items, nil
}

// DeleteHostGroupMembers removes members from a host group.
func (fa *FlashClient) DeleteHostGroupMembers(ctx context.Context, hostGroupName string, hostNames []string) error {
	err := fa.RefreshSession(ctx)
	if err != nil {
		return fmt.Errorf("failed to refresh session: %w", err)
	}

	uri := "/host-groups/hosts"
	res, err := fa.RestClient.R().SetContext(ctx).
		SetQueryParam("group_names", hostGroupName).
		SetQueryParam("member_names", strings.Join(hostNames, ",")).
		Delete(uri)
	if err != nil {
		return err
	} else if res.IsError() {
		if PureErrorResponse, ok := res.Error().(*PureErrorResponse); ok {
			return fmt.Errorf("failed to delete members from host group %s: %w", hostGroupName, PureErrorResponse)
		}
		return fmt.Errorf("failed to delete members from host group %s, got status code %d", hostGroupName, res.StatusCode())
	}

	return nil
}
