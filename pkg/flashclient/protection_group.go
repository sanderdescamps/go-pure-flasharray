package flashclient

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

// ProtectionGroup represents a protection group element with properties for
// data protection, replication, and retention management.
type ProtectionGroup struct {
	ProtectionGroupShort
	DestroyableReference

	Context Context `json:"context,omitempty"`

	// EradicationConfig contains the eradication settings for the protection group.
	EradicationConfig *ProtectionGroupEradicationConfig `json:"eradication_config,omitempty"`

	// HostCount is the number of hosts in this protection group (read-only).
	HostCount int64 `json:"host_count,omitempty"`

	// HostGroupCount is the number of host groups in this protection group (read-only).
	HostGroupCount int64 `json:"host_group_count,omitempty"`

	// IsLocal indicates if the protection group belongs to the local array (true)
	// or remote array (false). Read-only.
	IsLocal *bool `json:"is_local,omitempty"`

	// Pod references the pod in which the protection group resides.
	Pod *PodShort `json:"pod,omitempty"`

	// ReplicationSchedule contains the schedule settings for asynchronous replication.
	ReplicationSchedule *ReplicationSchedule `json:"replication_schedule,omitempty"`

	// RetentionLock specifies SafeMode restrictions: "ratcheted" or "unlocked".
	// Defaults to "unlocked" for newly created protection groups.
	RetentionLock *string `json:"retention_lock,omitempty"`

	// SnapshotSchedule contains the schedule settings for protection group snapshots.
	SnapshotSchedule *SnapshotSchedule `json:"snapshot_schedule,omitempty"`

	// Source references the array or pod on which the protection group was created.
	Source *Source `json:"source,omitempty"`

	// SourceRetention is the retention policy for the source array of the protection group.
	SourceRetention *RetentionPolicy `json:"source_retention,omitempty"`

	// Space displays provisioned size and physical storage consumption data
	// for the protection group.
	Space *Space `json:"space,omitempty"`

	// TargetCount is the number of targets to which this protection group replicates (read-only).
	TargetCount int64 `json:"target_count,omitempty"`

	// TargetRetention is the retention policy for the target(s) of the protection group.
	TargetRetention *RetentionPolicy `json:"target_retention,omitempty"`

	// VolumeCount is the number of volumes in the protection group (read-only).
	VolumeCount int64 `json:"volume_count,omitempty"`
}

type ProtectionGroupPatchBody struct {
	Name                *string                           `json:"name,omitempty"`
	Destroyed           *bool                             `json:"destroyed,omitempty"`
	EradicationConfig   *ProtectionGroupEradicationConfig `json:"eradication_config,omitempty"`
	Pod                 *PodShort                         `json:"pod,omitempty"`
	ReplicationSchedule *ReplicationSchedule              `json:"replication_schedule,omitempty"`
	RetentionLock       *string                           `json:"retention_lock,omitempty"`
	SnapshotSchedule    *SnapshotSchedule                 `json:"snapshot_schedule,omitempty"`
	Source              *Source                           `json:"source,omitempty"`
	SourceRetention     *RetentionPolicy                  `json:"source_retention,omitempty"`
	TargetRetention     *RetentionPolicy                  `json:"target_retention,omitempty"`
}

type ProtectionGroupShort struct {
	FixedReference
}

// Placeholder types for referenced schemas
type ProtectionGroupEradicationConfig struct {
	ManualEradication string `json:"manual_eradication,omitempty"`
}

type ReplicationSchedule struct {
	SnapshotSchedule
	// The range of time when to suspend replication.
	// To clear the blackout period, set to an empty string ("").
	Blackout *TimeWindow `json:"blackout,omitempty"`
}

type TimeWindow struct {
	// Clear requests the API's empty-string representation for the entire window.
	Clear bool `json:"-"`
	//The window start time. Measured in milliseconds since midnight. The time must be set on the hour. (e.g., `18000000`, which is equal to 5:00 AM).
	Start *ClearableInt64 `json:"start,omitempty"`
	// The window end time. Measured in milliseconds since midnight. The time must be set on the hour. (e.g., `28800000`, which is equal to 8:00 AM).
	End *ClearableInt64 `json:"end,omitempty"`
}

func (window TimeWindow) MarshalJSON() ([]byte, error) {
	if window.Clear {
		if window.Start != nil || window.End != nil {
			return nil, fmt.Errorf("a cleared time window cannot specify start or end")
		}
		return []byte(`""`), nil
	}
	type timeWindow TimeWindow
	return json.Marshal(timeWindow(window))
}

func (window *TimeWindow) UnmarshalJSON(data []byte) error {
	if bytes.Equal(data, []byte(`""`)) {
		*window = TimeWindow{Clear: true}
		return nil
	}
	type timeWindow TimeWindow
	var parsed timeWindow
	if err := json.Unmarshal(data, &parsed); err != nil {
		return err
	}
	*window = TimeWindow(parsed)
	return nil
}

type SnapshotSchedule struct {
	// The time of day the snapshot is scheduled to be taken and retained on the local array or immediately replicated to the target(s).
	// Measured in seconds since midnight.
	// The `at` value is only used if the `frequency` parameter is in days
	// (e.g., `259200000`, which is equal to 3 days).
	At *int64 `json:"at,omitempty"`
	// If set to `true`, the policy is enabled.
	Enabled *bool `json:"enabled,omitempty"`
	// The frequency of the scheduled action. Measured in milliseconds.
	Frequency *int64 `json:"frequency,omitempty"`
}

type RetentionPolicy struct {
	// The length of time to keep the specified snapshots. Measured in seconds.
	// Prior to 6.8.2 the range of 60 to 34560000 is accepted.
	// In 6.8.2 and onwards the range of 60 to 2147483647 is accepted.
	AllForSec int32 `json:"all_for_sec"`
	//The number of days to keep the snapshots after the `all_for_sec` period has passed.
	// Prior to 6.6.4 the range of 0 to 4000 is accepted.
	// In 6.6.4 and onwards the range of 0 to 2147483647 is accepted.
	Days int32 `json:"days,omitempty"`
	// The number of snapshots to keep per day after the `all_for_sec` period has passed.
	// Prior to 6.8.2 the range of 0 to 1440 is accepted.
	// In 6.8.2 and onwards the range of 0 to 2147483647 is accepted.
	PerDay int32 `json:"per_day,omitempty"`
	// The number of snapshots to keep per period_length_ms after the `all_for_sec` period
	// has passed. The range of 0 to 2147483647 is accepted.
	PerPeriod int32 `json:"per_period"`
	// The length of time `per_period` should cover. Measured in milliseconds. Must be a multiple
	// of 86400000 to represent a whole number of days. A minimum of 86400000, 1 day, is
	// accepted.
	PeriodLengthMs int64 `json:"period_length_ms,omitempty"`
}

type ProtectionGroupHostMember struct {
	Context Context              `json:"context,omitempty"`
	Group   ProtectionGroupShort `json:"group"`
	Member  HostShort            `json:"member"`
}

type ProtectionGroupHostGroupMember struct {
	Context Context              `json:"context,omitempty"`
	Group   ProtectionGroupShort `json:"group"`
	Member  HostGroupShort       `json:"member"`
}

type ProtectionGroupVolumeMember struct {
	Context Context              `json:"context,omitempty"`
	Group   ProtectionGroupShort `json:"group"`
	Member  VolumeShort          `json:"member"`
}

func (fa *FlashClient) GetProtectionGroups(ctx context.Context) ([]ProtectionGroup, error) {
	err := fa.RefreshSession(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to refresh session: %w", err)
	}

	uri := "/protection-groups"
	result := Results[ProtectionGroup]{}
	res, err := fa.RestClient.R().SetContext(ctx).
		SetResult(&result).
		Get(uri)
	if err != nil {
		return nil, err
	} else if res.IsError() {
		if PureErrorResponse, ok := res.Error().(*PureErrorResponse); ok {
			return nil, fmt.Errorf("failed to get protection groups: %w", PureErrorResponse)
		}
		return nil, fmt.Errorf("failed to get protection groups, got status code %d", res.StatusCode())
	}

	return collectPages(fa, res, result)
}

func (fa *FlashClient) GetProtectionGroup(ctx context.Context, id string) (*ProtectionGroup, error) {
	err := fa.RefreshSession(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to refresh session: %w", err)
	}

	uri := "/protection-groups"
	result := Results[ProtectionGroup]{}
	res, err := fa.RestClient.R().SetContext(ctx).
		SetResult(&result).
		SetQueryParam("ids", id).
		Get(uri)
	if err != nil {
		return nil, err
	} else if res.StatusCode() == http.StatusNotFound {
		return nil, fmt.Errorf("protection group with id %s not found: %w", id, ErrNotFound)
	} else if res.IsError() {
		if PureErrorResponse, ok := res.Error().(*PureErrorResponse); ok {
			return nil, fmt.Errorf("failed to get protection groups: %w", PureErrorResponse)
		}
		return nil, fmt.Errorf("failed to get protection groups, got status code %d", res.StatusCode())
	} else if len(result.Items) < 1 {
		return nil, fmt.Errorf("protection group with id %s not found: %w", id, ErrNotFound)
	}

	return &result.Items[0], nil
}

func (fa *FlashClient) GetProtectionGroupByName(ctx context.Context, name string) (*ProtectionGroup, error) {
	err := fa.RefreshSession(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to refresh session: %w", err)
	}

	uri := "/protection-groups"
	result := Results[ProtectionGroup]{}
	res, err := fa.RestClient.R().SetContext(ctx).
		SetResult(&result).
		SetQueryParam("names", name).
		Get(uri)
	if err != nil {
		return nil, err
	} else if res.StatusCode() == http.StatusNotFound {
		return nil, fmt.Errorf("protection group with name %s not found: %w", name, ErrNotFound)
	} else if res.IsError() {
		if PureErrorResponse, ok := res.Error().(*PureErrorResponse); ok {
			return nil, fmt.Errorf("failed to get protection groups: %w", PureErrorResponse)
		}
		return nil, fmt.Errorf("failed to get protection groups, got status code %d", res.StatusCode())
	} else if len(result.Items) < 1 {
		return nil, fmt.Errorf("protection group with name %s not found: %w", name, ErrNotFound)
	}

	return &result.Items[0], nil
}

func (fa *FlashClient) CreateProtectionGroup(ctx context.Context, name string) (*ProtectionGroup, error) {
	err := fa.RefreshSession(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to refresh session: %w", err)
	}

	uri := "/protection-groups"
	result := Results[ProtectionGroup]{}
	res, err := fa.RestClient.R().SetContext(ctx).
		SetQueryParam("names", name).
		SetResult(&result).
		Post(uri)
	if err != nil {
		return nil, err
	} else if res.IsError() {
		if PureErrorResponse, ok := res.Error().(*PureErrorResponse); ok {
			return nil, fmt.Errorf("failed to create protection group: %w", PureErrorResponse)
		}
		return nil, fmt.Errorf("failed to create protection group, got status code %d", res.StatusCode())
	}
	if len(result.Items) == 0 {
		return nil, fmt.Errorf("failed to create protection group, no result returned")
	}

	return &result.Items[0], nil
}

func (fa *FlashClient) UpdateProtectionGroup(ctx context.Context, id string, patch ProtectionGroupPatchBody) (*ProtectionGroup, error) {
	err := fa.RefreshSession(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to refresh session: %w", err)
	}

	uri := "/protection-groups"
	result := Results[ProtectionGroup]{}
	res, err := fa.RestClient.R().SetContext(ctx).
		SetBody(patch).
		SetQueryParam("ids", id).
		SetResult(&result).
		Patch(uri)
	if err != nil {
		return nil, err
	} else if res.IsError() {
		if PureErrorResponse, ok := res.Error().(*PureErrorResponse); ok {
			return nil, fmt.Errorf("failed to update protection group: %w", PureErrorResponse)
		}
		return nil, fmt.Errorf("failed to update protection group, got status code %d", res.StatusCode())
	}
	if len(result.Items) == 0 {
		return nil, fmt.Errorf("failed to update protection group, no result returned")
	}

	return &result.Items[0], nil
}

func (fa *FlashClient) DestroyProtectionGroup(ctx context.Context, id string) error {
	_, err := fa.UpdateProtectionGroup(ctx, id, ProtectionGroupPatchBody{Destroyed: toPtr(true)})
	if err != nil {
		return fmt.Errorf("failed to destroy protection group: %w", err)
	}

	return nil
}

func (fa *FlashClient) EradicateProtectionGroup(ctx context.Context, id string) error {
	err := fa.RefreshSession(ctx)
	if err != nil {
		return fmt.Errorf("failed to refresh session: %w", err)
	}

	uri := "/protection-groups"
	res, err := fa.RestClient.R().SetContext(ctx).
		SetQueryParam("ids", id).
		Delete(uri)
	if err != nil {
		return err
	} else if res.IsError() {
		if PureErrorResponse, ok := res.Error().(*PureErrorResponse); ok {
			return fmt.Errorf("failed to eradicate protection group with ID %s: %w", id, PureErrorResponse)
		}
		return fmt.Errorf("failed to eradicate protection group with ID %s, got status code %d", id, res.StatusCode())
	}

	return nil
}

func (fa *FlashClient) GetAllProtectionGroupHostMembers(ctx context.Context) ([]ProtectionGroupHostMember, error) {
	err := fa.RefreshSession(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to refresh session: %w", err)
	}

	uri := "/protection-groups/hosts"
	result := Results[ProtectionGroupHostMember]{}
	res, err := fa.RestClient.R().SetContext(ctx).
		SetResult(&result).
		Get(uri)
	if err != nil {
		return nil, err
	} else if res.IsError() {
		if PureErrorResponse, ok := res.Error().(*PureErrorResponse); ok {
			return nil, fmt.Errorf("failed to get protection group host members: %w", PureErrorResponse)
		}
		return nil, fmt.Errorf("failed to get protection group host members, got status code %d", res.StatusCode())
	}

	return collectPages(fa, res, result)
}

func (fa *FlashClient) GetProtectionGroupHostMembers(ctx context.Context, pgId string) ([]ProtectionGroupHostMember, error) {
	err := fa.RefreshSession(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to refresh session: %w", err)
	}

	uri := "/protection-groups/hosts"
	result := Results[ProtectionGroupHostMember]{}
	res, err := fa.RestClient.R().SetContext(ctx).
		SetResult(&result).
		SetQueryParam("group_ids", pgId).
		Get(uri)
	if err != nil {
		return nil, err
	} else if res.IsError() {
		if PureErrorResponse, ok := res.Error().(*PureErrorResponse); ok {
			return nil, fmt.Errorf("failed to get protection group host members: %w", PureErrorResponse)
		}
		return nil, fmt.Errorf("failed to get protection group host members, got status code %d", res.StatusCode())
	}

	return collectPages(fa, res, result)
}

func (fa *FlashClient) AddHostToProtectionGroup(ctx context.Context, pgId string, hostName string) error {
	err := fa.RefreshSession(ctx)
	if err != nil {
		return fmt.Errorf("failed to refresh session: %w", err)
	}

	uri := "/protection-groups/hosts"
	res, err := fa.RestClient.R().SetContext(ctx).
		SetQueryParam("group_ids", pgId).
		SetQueryParam("member_names", hostName).
		Post(uri)
	if err != nil {
		return err
	} else if res.IsError() {
		if PureErrorResponse, ok := res.Error().(*PureErrorResponse); ok {
			return fmt.Errorf("failed to add host to protection group: %w", PureErrorResponse)
		}
		return fmt.Errorf("failed to add host to protection group, got status code %d", res.StatusCode())
	}

	return nil
}

func (fa *FlashClient) RemoveHostFromProtectionGroup(ctx context.Context, pgId string, hostName string) error {
	err := fa.RefreshSession(ctx)
	if err != nil {
		return fmt.Errorf("failed to refresh session: %w", err)
	}

	uri := "/protection-groups/hosts"
	res, err := fa.RestClient.R().SetContext(ctx).
		SetQueryParam("group_ids", pgId).
		SetQueryParam("member_names", hostName).
		Delete(uri)
	if err != nil {
		return err
	} else if res.IsError() {
		if PureErrorResponse, ok := res.Error().(*PureErrorResponse); ok {
			return fmt.Errorf("failed to remove host from protection group: %w", PureErrorResponse)
		}
		return fmt.Errorf("failed to remove host from protection group, got status code %d", res.StatusCode())
	}

	return nil
}

func (fa *FlashClient) GetAllProtectionGroupHostGroupMembers(ctx context.Context) ([]ProtectionGroupHostGroupMember, error) {
	err := fa.RefreshSession(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to refresh session: %w", err)
	}

	uri := "/protection-groups/host-groups"
	result := Results[ProtectionGroupHostGroupMember]{}
	res, err := fa.RestClient.R().SetContext(ctx).
		SetResult(&result).
		Get(uri)
	if err != nil {
		return nil, err
	} else if res.IsError() {
		if PureErrorResponse, ok := res.Error().(*PureErrorResponse); ok {
			return nil, fmt.Errorf("failed to get protection group host group members: %w", PureErrorResponse)
		}
		return nil, fmt.Errorf("failed to get protection group host group members, got status code %d", res.StatusCode())
	}

	return collectPages(fa, res, result)
}

func (fa *FlashClient) GetProtectionGroupHostGroupMembers(ctx context.Context, pgId string) ([]ProtectionGroupHostGroupMember, error) {
	err := fa.RefreshSession(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to refresh session: %w", err)
	}

	uri := "/protection-groups/host-groups"
	result := Results[ProtectionGroupHostGroupMember]{}
	res, err := fa.RestClient.R().SetContext(ctx).
		SetResult(&result).
		SetQueryParam("group_ids", pgId).
		Get(uri)
	if err != nil {
		return nil, err
	} else if res.IsError() {
		if PureErrorResponse, ok := res.Error().(*PureErrorResponse); ok {
			return nil, fmt.Errorf("failed to get protection group host group members: %w", PureErrorResponse)
		}
		return nil, fmt.Errorf("failed to get protection group host group members, got status code %d", res.StatusCode())
	}

	return collectPages(fa, res, result)
}

func (fa *FlashClient) AddHostGroupToProtectionGroup(ctx context.Context, pgId string, hostGroupName string) error {
	err := fa.RefreshSession(ctx)
	if err != nil {
		return fmt.Errorf("failed to refresh session: %w", err)
	}

	uri := "/protection-groups/host-groups"
	res, err := fa.RestClient.R().SetContext(ctx).
		SetQueryParam("group_ids", pgId).
		SetQueryParam("member_names", hostGroupName).
		Post(uri)
	if err != nil {
		return err
	} else if res.IsError() {
		if PureErrorResponse, ok := res.Error().(*PureErrorResponse); ok {
			return fmt.Errorf("failed to add host group to protection group: %w", PureErrorResponse)
		}
		return fmt.Errorf("failed to add host group to protection group, got status code %d", res.StatusCode())
	}

	return nil
}

func (fa *FlashClient) RemoveHostGroupFromProtectionGroup(ctx context.Context, pgId string, hostGroupName string) error {
	err := fa.RefreshSession(ctx)
	if err != nil {
		return fmt.Errorf("failed to refresh session: %w", err)
	}

	uri := "/protection-groups/host-groups"
	res, err := fa.RestClient.R().SetContext(ctx).
		SetQueryParam("group_ids", pgId).
		SetQueryParam("member_names", hostGroupName).
		Delete(uri)
	if err != nil {
		return err
	} else if res.IsError() {
		if PureErrorResponse, ok := res.Error().(*PureErrorResponse); ok {
			return fmt.Errorf("failed to remove host group from protection group: %w", PureErrorResponse)
		}
		return fmt.Errorf("failed to remove host group from protection group, got status code %d", res.StatusCode())
	}

	return nil
}

func (fa *FlashClient) GetAllProtectionGroupVolumeMembers(ctx context.Context) ([]ProtectionGroupVolumeMember, error) {
	err := fa.RefreshSession(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to refresh session: %w", err)
	}

	uri := "/protection-groups/volumes"
	result := Results[ProtectionGroupVolumeMember]{}
	res, err := fa.RestClient.R().SetContext(ctx).
		SetResult(&result).
		Get(uri)
	if err != nil {
		return nil, err
	} else if res.IsError() {
		if PureErrorResponse, ok := res.Error().(*PureErrorResponse); ok {
			return nil, fmt.Errorf("failed to get protection group volume members: %w", PureErrorResponse)
		}
		return nil, fmt.Errorf("failed to get protection group volume members, got status code %d", res.StatusCode())
	}

	return collectPages(fa, res, result)
}

func (fa *FlashClient) GetProtectionGroupVolumeMembers(ctx context.Context, pgId string) ([]ProtectionGroupVolumeMember, error) {
	err := fa.RefreshSession(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to refresh session: %w", err)
	}

	uri := "/protection-groups/volumes"
	result := Results[ProtectionGroupVolumeMember]{}
	res, err := fa.RestClient.R().SetContext(ctx).
		SetResult(&result).
		SetQueryParam("group_ids", pgId).
		Get(uri)
	if err != nil {
		return nil, err
	} else if res.IsError() {
		if PureErrorResponse, ok := res.Error().(*PureErrorResponse); ok {
			return nil, fmt.Errorf("failed to get protection group volume members: %w", PureErrorResponse)
		}
		return nil, fmt.Errorf("failed to get protection group volume members, got status code %d", res.StatusCode())
	}

	return collectPages(fa, res, result)
}

func (fa *FlashClient) AddVolumeToProtectionGroup(ctx context.Context, pgId string, volumeId string) error {
	err := fa.RefreshSession(ctx)
	if err != nil {
		return fmt.Errorf("failed to refresh session: %w", err)
	}

	uri := "/protection-groups/volumes"
	res, err := fa.RestClient.R().SetContext(ctx).
		SetQueryParam("group_ids", pgId).
		SetQueryParam("member_ids", volumeId).
		Post(uri)
	if err != nil {
		return err
	} else if res.IsError() {
		if PureErrorResponse, ok := res.Error().(*PureErrorResponse); ok {
			return fmt.Errorf("failed to add volume to protection group: %w", PureErrorResponse)
		}
		return fmt.Errorf("failed to add volume to protection group, got status code %d", res.StatusCode())
	}

	return nil
}

func (fa *FlashClient) RemoveVolumeFromProtectionGroup(ctx context.Context, pgId string, volumeId string) error {
	err := fa.RefreshSession(ctx)
	if err != nil {
		return fmt.Errorf("failed to refresh session: %w", err)
	}

	uri := "/protection-groups/volumes"
	res, err := fa.RestClient.R().SetContext(ctx).
		SetQueryParam("group_ids", pgId).
		SetQueryParam("member_ids", volumeId).
		Delete(uri)
	if err != nil {
		return err
	} else if res.IsError() {
		if PureErrorResponse, ok := res.Error().(*PureErrorResponse); ok {
			return fmt.Errorf("failed to remove volume from protection group: %w", PureErrorResponse)
		}
		return fmt.Errorf("failed to remove volume from protection group, got status code %d", res.StatusCode())
	}

	return nil
}
