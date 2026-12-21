package flashclient

import (
	"context"
	"fmt"
	"net/http"
)

type Chap struct {
	HostPassword   string `json:"host_password"`
	HostUser       string `json:"host_user"`
	TargetPassword string `json:"target_password"`
	TargetUser     string `json:"target_user"`
}

type PortConnectivity struct {
	Details string `json:"details"`
	Status  string `json:"status"`
}

type HostShort struct {
	NoIdReference
}

type Host struct {
	HostShort
	DestroyableReference
	CHAP             Chap             `json:"chap"`
	ConnectionCount  int              `json:"connection_count"`
	HostGroup        HostGroupShort   `json:"host_group"`
	IQNs             []string         `json:"iqns"`
	NQNs             []string         `json:"nqns"`
	Personality      HostPersonality  `json:"personality"`
	PortConnectivity PortConnectivity `json:"port_connectivity"`
	PreferredArrays  []ArrayShort     `json:"preferred_arrays"`
	Space            Space            `json:"space"`
	VLAN             string           `json:"vlan,omitempty"`
	WWNs             []string         `json:"wwns"`
	IsLocal          bool             `json:"is_local"`
}

type HostPersonality string

const (
	None           HostPersonality = ""
	AIX            HostPersonality = "aix"
	ESXi           HostPersonality = "esxi"
	HitachiVSP     HostPersonality = "hitachi-vsp"
	HPUX           HostPersonality = "hpux"
	OracleVMServer HostPersonality = "oracle-vm-server"
	Solaris        HostPersonality = "solaris"
	VMS            HostPersonality = "vms"
)

type HostPostBody struct {
	CHAP        *Chap            `json:"chap,omitempty"`
	IQNs        []string         `json:"iqns,omitempty"`
	NQNs        []string         `json:"nqns,omitempty"`
	Personality *HostPersonality `json:"personality,omitempty"`
	VLAN        *string          `json:"vlan,omitempty"`
	WWNs        []string         `json:"wwns,omitempty"`
}

type HostPatchBody struct {
	Name *string `json:"name,omitempty"`
	// AddIQNs adds iSCSI Qualified Names to the host
	AddIQNs []string `json:"add_iqns,omitempty"`

	// AddNQNs adds NVMe Qualified Names to the host
	AddNQNs []string `json:"add_nqns,omitempty"`

	// AddWWNs adds Fibre Channel World Wide Names to the host
	AddWWNs []string `json:"add_wwns,omitempty"`

	// CHAP configuration for iSCSI authentication
	CHAP *Chap `json:"chap,omitempty"`

	// HostGroup associates the host with a host group
	HostGroup *HostGroupShort `json:"host_group,omitempty"`

	// IQNs are iSCSI Qualified Names associated with the host
	IQNs []string `json:"iqns,omitempty"`

	// NQNs are NVMe Qualified Names associated with the host
	NQNs []string `json:"nqns,omitempty"`

	// Personality tunes the array for specific host OS/hypervisor
	// Valid values: aix, esxi, hitachi-vsp, hpux, oracle-vm-server, solaris, vms
	Personality *HostPersonality `json:"personality,omitempty"`

	// RemoveIQNs disassociates iSCSI Qualified Names from the host
	RemoveIQNs []string `json:"remove_iqns,omitempty"`

	// RemoveNQNs disassociates NVMe Qualified Names from the host
	RemoveNQNs []string `json:"remove_nqns,omitempty"`

	// RemoveWWNs disassociates Fibre Channel World Wide Names from the host
	RemoveWWNs []string `json:"remove_wwns,omitempty"`

	// VLAN ID for host access (1-4094, "any", or "untagged")
	VLAN *string `json:"vlan,omitempty"`

	// WWNs are Fibre Channel World Wide Names associated with the host
	WWNs []string `json:"wwns,omitempty"`
}

func (fa *FlashClient) GetHosts(ctx context.Context) ([]Host, error) {
	err := fa.RefreshSession(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to refresh session: %w", err)
	}

	uri := "/hosts"
	result := Results[Host]{}
	res, err := fa.RestClient.R().SetContext(ctx).
		SetResult(&result).
		Get(uri)
	if err != nil {
		return nil, err
	} else if res.IsError() {
		if PureErrorResponse, ok := res.Error().(*PureErrorResponse); ok {
			return nil, fmt.Errorf("failed to get hosts: %w", PureErrorResponse)
		}
		return nil, fmt.Errorf("failed to get hosts, got status code %d", res.StatusCode())
	}

	return collectPages(fa, res, result)
}

func (fa *FlashClient) GetHost(ctx context.Context, name string) (*Host, error) {
	err := fa.RefreshSession(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to refresh session: %w", err)
	}

	uri := "/hosts"
	result := Results[Host]{}
	res, err := fa.RestClient.R().SetContext(ctx).
		SetResult(&result).
		SetQueryParam("names", name).
		Get(uri)
	if err != nil {
		return nil, err
	} else if res.StatusCode() == http.StatusNotFound {
		return nil, fmt.Errorf("host with name %s not found: %w", name, ErrNotFound)
	} else if res.IsError() {
		if PureErrorResponse, ok := res.Error().(*PureErrorResponse); ok {
			return nil, fmt.Errorf("failed to get hosts: %w", PureErrorResponse)
		}
		return nil, fmt.Errorf("failed to get hosts, got status code %d", res.StatusCode())
	} else if len(result.Items) < 1 {
		return nil, fmt.Errorf("host with name %s not found: %w", name, ErrNotFound)
	}

	return &result.Items[0], nil
}

func (fa *FlashClient) CreateHost(ctx context.Context, name string, body HostPostBody) (*Host, error) {
	err := fa.RefreshSession(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to refresh session: %w", err)
	}

	result := Results[Host]{}
	res, err := fa.RestClient.R().SetContext(ctx).
		SetBody(body).
		SetResult(&result).
		SetQueryParam("names", name).
		Post("/hosts")
	if err != nil {
		return nil, err
	} else if res.IsError() {
		if PureErrorResponse, ok := res.Error().(*PureErrorResponse); ok {
			return nil, fmt.Errorf("failed to create host %s: %w", name, PureErrorResponse)
		}
		return nil, fmt.Errorf("failed to create host %s, got status code %d", name, res.StatusCode())
	}

	if len(result.Items) == 0 {
		return nil, fmt.Errorf("host %s not found after creation: %w", name, ErrNotFound)
	}

	return &result.Items[0], nil
}

func (fa *FlashClient) DeleteHost(ctx context.Context, name string) error {
	err := fa.RefreshSession(ctx)
	if err != nil {
		return fmt.Errorf("failed to refresh session: %w", err)
	}

	res, err := fa.RestClient.R().SetContext(ctx).
		SetQueryParam("names", name).
		Delete("/hosts")
	if err != nil {
		return err
	} else if res.IsError() {
		if PureErrorResponse, ok := res.Error().(*PureErrorResponse); ok {
			return fmt.Errorf("failed to delete host %s: %w", name, PureErrorResponse)
		}
		return fmt.Errorf("failed to delete host %s, got status code %d", name, res.StatusCode())
	}

	return nil
}

func (fa *FlashClient) UpdateHost(ctx context.Context, name string, body HostPatchBody) (*Host, error) {
	err := fa.RefreshSession(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to refresh session: %w", err)
	}

	result := Results[Host]{}
	res, err := fa.RestClient.R().SetContext(ctx).
		SetBody(body).
		SetResult(&result).
		SetQueryParam("names", name).
		Patch("/hosts")
	if err != nil {
		return nil, err
	} else if res.IsError() {
		if PureErrorResponse, ok := res.Error().(*PureErrorResponse); ok {
			return nil, fmt.Errorf("failed to update host %s: %w", name, PureErrorResponse)
		}
		return nil, fmt.Errorf("failed to update host %s, got status code %d", name, res.StatusCode())
	}

	if len(result.Items) == 0 {
		return nil, fmt.Errorf("host %s not found after update: %w", name, ErrNotFound)
	}

	return &result.Items[0], nil
}
