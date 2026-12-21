package flashclient

import (
	"context"
	"fmt"
	"net/http"
)

type ProtectionGroupSnapshot struct {
	FixedReference
	DestroyableReference

	// The context in which the operation was performed. Valid values include a reference to any array which is a member of the same fleet. If the array is not a member of a fleet, `context` will always implicitly be set to the array that received the request.  Other parameters provided with the request, such as names of volumes or snapshots, are resolved relative to the provided `context`.
	Context Context `json:"context,omitempty"`

	// The snapshot creation time of the original snapshot source. Measured in milliseconds since the UNIX epoch.
	Created int64 `json:"created,omitempty"`

	EradicationConfig ProtectionGroupEradicationConfig `json:"eradication_config,omitempty"`

	// The pod in which the protection group of the protection group snapshot resides.
	Pod FixedReference `json:"pod,omitempty"`

	// The original protection group from which this snapshot was taken. For a replicated protection group snapshot being viewed on the target side, the `source` is the replica protection group.
	Source Source `json:"source,omitempty"`

	// Displays provisioned size and physical storage consumption data for each protection group.
	Space Space `json:"space,omitempty"`

	// The name suffix appended to the protection group name to make up the full protection group snapshot name in the form `PGROUP.SUFFIX`. If `suffix` is not specified, the protection group name is in the form `PGROUP.NNN`, where `NNN` is a unique monotonically increasing number. If multiple protection group snapshots are created at a time, the suffix name is appended to those snapshots.
	Suffix string `json:"suffix,omitempty"`
}

type ProtectionGroupSnapshotPostBody struct {
	EradicationConfig ProtectionGroupEradicationConfig `json:"eradication_config,omitempty"`

	// The name suffix appended to the protection group name to make up the full protection group snapshot name in the form `PGROUP.SUFFIX`. If `suffix` is not specified, the protection group name is in the form `PGROUP.NNN`, where `NNN` is a unique monotonically increasing number. If multiple protection group snapshots are created at a time, the suffix name is appended to those snapshots.
	Suffix *string `json:"suffix,omitempty"`

	// The list of tags to be upserted with the object.
	Tags []Tag `json:"tags,omitempty"`
}

type ProtectionGroupSnapshotPatchBody struct {
	// The new name of the protection group snapshot. The name must be locally unique and can be changed.
	Name *string `json:"name,omitempty"`

	// Returns a value of `true` if the protection group snapshot has been destroyed and is pending eradication. The `time_remaining` value displays the amount of time left until the destroyed snapshot is permanently eradicated. Before the `time_remaining` period has elapsed, the destroyed snapshot can be recovered by setting `destroyed=false`. Once the `time_remaining` period has elapsed, the snapshot is permanently eradicated and can no longer be recovered.
	Destroyed *bool `json:"destroyed,omitempty"`

	EradicationConfig *ProtectionGroupEradicationConfig `json:"eradication_config,omitempty"`
}

func (fa *FlashClient) GetProtectionGroupSnapshots(ctx context.Context) ([]ProtectionGroupSnapshot, error) {
	err := fa.RefreshSession(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to refresh session: %w", err)
	}

	uri := "/protection-group-snapshots"
	result := Results[ProtectionGroupSnapshot]{}
	res, err := fa.RestClient.R().SetContext(ctx).
		SetResult(&result).
		Get(uri)
	if err != nil {
		return nil, err
	} else if res.IsError() {
		if PureErrorResponse, ok := res.Error().(*PureErrorResponse); ok {
			return nil, fmt.Errorf("failed to get protection group snapshots: %w", PureErrorResponse)
		}
		return nil, fmt.Errorf("failed to get protection group snapshots, got status code %d", res.StatusCode())
	}

	return collectPages(fa, res, result)
}

func (fa *FlashClient) GetProtectionGroupSnapshot(ctx context.Context, id string) (*ProtectionGroupSnapshot, error) {
	err := fa.RefreshSession(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to refresh session: %w", err)
	}

	uri := "/protection-group-snapshots"
	result := Results[ProtectionGroupSnapshot]{}
	res, err := fa.RestClient.R().SetContext(ctx).
		SetResult(&result).
		SetQueryParam("ids", id).
		Get(uri)
	if err != nil {
		return nil, err
	} else if res.StatusCode() == http.StatusNotFound {
		return nil, fmt.Errorf("protection group snapshot with ID %s not found: %w", id, ErrNotFound)
	} else if res.IsError() {
		if PureErrorResponse, ok := res.Error().(*PureErrorResponse); ok {
			return nil, fmt.Errorf("failed to get protection group snapshot with ID %s: %w", id, PureErrorResponse)
		}
		return nil, fmt.Errorf("failed to get protection group snapshot with ID %s, got status code %d", id, res.StatusCode())
	} else if len(result.Items) < 1 {
		return nil, fmt.Errorf("protection group snapshot with ID %s not found: %w", id, ErrNotFound)
	}

	return &result.Items[0], nil
}

func (fa *FlashClient) GetProtectionGroupSnapshotByName(ctx context.Context, name string) (*ProtectionGroupSnapshot, error) {
	err := fa.RefreshSession(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to refresh session: %w", err)
	}

	uri := "/protection-group-snapshots"
	result := Results[ProtectionGroupSnapshot]{}
	res, err := fa.RestClient.R().SetContext(ctx).
		SetResult(&result).
		SetQueryParam("names", name).
		Get(uri)
	if err != nil {
		return nil, err
	} else if res.StatusCode() == http.StatusNotFound {
		return nil, fmt.Errorf("protection group snapshot with name %s not found: %w", name, ErrNotFound)
	} else if res.IsError() {
		if PureErrorResponse, ok := res.Error().(*PureErrorResponse); ok {
			return nil, fmt.Errorf("failed to get protection group snapshot with name %s: %w", name, PureErrorResponse)
		}
		return nil, fmt.Errorf("failed to get protection group snapshot with name %s, got status code %d", name, res.StatusCode())
	} else if len(result.Items) < 1 {
		return nil, fmt.Errorf("protection group snapshot with name %s not found: %w", name, ErrNotFound)
	}

	return &result.Items[0], nil
}

func (fa *FlashClient) GetProtectionGroupSnapshotsForSource(ctx context.Context, pgId string) ([]ProtectionGroupSnapshot, error) {
	err := fa.RefreshSession(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to refresh session: %w", err)
	}

	uri := "/protection-group-snapshots"
	result := Results[ProtectionGroupSnapshot]{}
	res, err := fa.RestClient.R().SetContext(ctx).
		SetResult(&result).
		SetQueryParam("source_ids", pgId).
		Get(uri)
	if err != nil {
		return nil, err
	} else if res.IsError() {
		if PureErrorResponse, ok := res.Error().(*PureErrorResponse); ok {
			return nil, fmt.Errorf("failed to get protection group snapshots: %w", PureErrorResponse)
		}
		return nil, fmt.Errorf("failed to get protection group snapshots, got status code %d", res.StatusCode())
	}

	return collectPages(fa, res, result)
}

func (fa *FlashClient) CreateProtectionGroupSnapshot(ctx context.Context, pgId string, body ProtectionGroupSnapshotPostBody) (*ProtectionGroupSnapshot, error) {
	err := fa.RefreshSession(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to refresh session: %w", err)
	}

	uri := "/protection-group-snapshots"
	result := Results[ProtectionGroupSnapshot]{}
	res, err := fa.RestClient.R().SetContext(ctx).
		SetResult(&result).
		SetQueryParam("source_ids", pgId).
		SetBody(body).
		Post(uri)
	if err != nil {
		return nil, err
	} else if res.IsError() {
		if PureErrorResponse, ok := res.Error().(*PureErrorResponse); ok {
			return nil, fmt.Errorf("failed to create protection group snapshot: %w", PureErrorResponse)
		}
		return nil, fmt.Errorf("failed to create protection group snapshot, got status code %d", res.StatusCode())
	}

	if len(result.Items) == 0 {
		return nil, fmt.Errorf("no protection group snapshot returned after creation")
	}

	return &result.Items[0], nil
}

func (fa *FlashClient) UpdateProtectionGroupSnapshot(ctx context.Context, snapId string, body ProtectionGroupSnapshotPatchBody) (*ProtectionGroupSnapshot, error) {
	err := fa.RefreshSession(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to refresh session: %w", err)
	}

	uri := "/protection-group-snapshots"
	result := Results[ProtectionGroupSnapshot]{}
	res, err := fa.RestClient.R().SetContext(ctx).
		SetResult(&result).
		SetQueryParam("ids", snapId).
		SetBody(body).
		Patch(uri)
	if err != nil {
		return nil, err
	} else if res.IsError() {
		if PureErrorResponse, ok := res.Error().(*PureErrorResponse); ok {
			return nil, fmt.Errorf("failed to patch protection group snapshot: %w", PureErrorResponse)
		}
		return nil, fmt.Errorf("failed to patch protection group snapshot, got status code %d", res.StatusCode())
	}

	if len(result.Items) == 0 {
		return nil, fmt.Errorf("no protection group snapshot returned after patch")
	}

	return &result.Items[0], nil
}

func (fa *FlashClient) DestroyProtectionGroupSnapshot(ctx context.Context, snapId string) error {
	_, err := fa.UpdateProtectionGroupSnapshot(ctx, snapId, ProtectionGroupSnapshotPatchBody{Destroyed: toPtr(true)})
	if err != nil {
		return fmt.Errorf("failed to destroy protection group snapshot: %w", err)
	}

	return nil
}

func (fa *FlashClient) EradicateProtectionGroupSnapshot(ctx context.Context, snapId string) error {
	err := fa.RefreshSession(ctx)
	if err != nil {
		return fmt.Errorf("failed to refresh session: %w", err)
	}

	uri := "/protection-group-snapshots"
	res, err := fa.RestClient.R().SetContext(ctx).
		SetQueryParam("ids", snapId).
		Delete(uri)
	if err != nil {
		return err
	} else if res.IsError() {
		if PureErrorResponse, ok := res.Error().(*PureErrorResponse); ok {
			return fmt.Errorf("failed to eradicate protection group snapshot: %w", PureErrorResponse)
		}
		return fmt.Errorf("failed to eradicate protection group snapshot, got status code %d", res.StatusCode())
	}

	return nil
}
