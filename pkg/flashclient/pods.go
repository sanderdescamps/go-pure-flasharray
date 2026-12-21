package flashclient

import (
	"context"
	"fmt"
	"net/http"
)

type Pod struct {
	FixedReference
	DestroyableReference
	Arrays                  []ArrayShort      `json:"arrays"`
	FailoverPreferences     []ArrayTiny       `json:"failover_preferences"`
	Footprint               int               `json:"footprint"`
	Mediator                *string           `json:"mediator"`
	MediatorVersion         *string           `json:"mediator_version"`
	Source                  Source            `json:"source"`
	Space                   Space             `json:"space"`
	RequestedPromotionState *string           `json:"requested_promotion_state"`
	PromotionStatus         *string           `json:"promotion_status"`
	QuotaLimit              *int64            `json:"quota_limit"`
	LinkSourceCount         *int              `json:"link_source_count"`
	LinkTargetCount         *int              `json:"link_target_count"`
	ArrayCount              *int              `json:"array_count"`
	EradicationConfig       EradicationConfig `json:"eradication_config"`
}

type PodPostBody struct {
	FailoverPreferences []ArrayTiny `json:"failover_preferences,omitempty"`
	QuotaLimit          *int64      `json:"quota_limit,omitempty"`
	Source              *Source     `json:"source,omitempty"`
}

type PodPatchBody struct {
	Name                    *string     `json:"name,omitempty"`
	Destroyed               *bool       `json:"destroyed,omitempty"`
	FailoverPreferences     []ArrayTiny `json:"failover_preferences,omitempty"`
	IgnoreUsage             *bool       `json:"ignore_usage,omitempty"`
	Mediator                *string     `json:"mediator,omitempty"`
	QuotaLimit              *int64      `json:"quota_limit,omitempty"`
	Source                  *Source     `json:"source,omitempty"`
	RequestedPromotionState *string     `json:"requested_promotion_state,omitempty"`
}

type PodShort struct {
	Id   string `json:"id,omitempty"`
	Name string `json:"name,omitempty"`
}

func (fa *FlashClient) GetPods(ctx context.Context) ([]Pod, error) {
	err := fa.RefreshSession(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to refresh session: %w", err)
	}

	uri := "/pods"
	result := Results[Pod]{}
	res, err := fa.RestClient.R().SetContext(ctx).
		SetResult(&result).
		Get(uri)
	if err != nil {
		return nil, err
	} else if res.IsError() {
		if PureErrorResponse, ok := res.Error().(*PureErrorResponse); ok {
			return nil, fmt.Errorf("failed to get pods: %w", PureErrorResponse)
		}
		return nil, fmt.Errorf("failed to get pods, got status code %d", res.StatusCode())
	}

	return collectPages(fa, res, result)
}

func (fa *FlashClient) GetPod(ctx context.Context, id string) (*Pod, error) {
	err := fa.RefreshSession(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to refresh session: %w", err)
	}

	uri := "/pods"
	result := Results[Pod]{}
	res, err := fa.RestClient.R().SetContext(ctx).
		SetQueryParam("ids", id).
		SetResult(&result).
		Get(uri)
	if err != nil {
		return nil, err
	} else if res.StatusCode() == http.StatusNotFound {
		return nil, fmt.Errorf("pod with ID %s not found: %w", id, ErrNotFound)
	} else if res.IsError() {
		if PureErrorResponse, ok := res.Error().(*PureErrorResponse); ok {
			return nil, fmt.Errorf("failed to get pod with ID %s: %w", id, PureErrorResponse)
		}
		return nil, fmt.Errorf("failed to get pod with ID %s, got status code %d", id, res.StatusCode())
	} else if len(result.Items) < 1 {
		return nil, fmt.Errorf("pod with ID %s not found: %w", id, ErrNotFound)
	}

	return &result.Items[0], nil
}

func (fa *FlashClient) GetPodByName(ctx context.Context, name string) (*Pod, error) {
	err := fa.RefreshSession(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to refresh session: %w", err)
	}

	uri := "/pods"
	result := Results[Pod]{}
	res, err := fa.RestClient.R().SetContext(ctx).
		SetQueryParam("names", name).
		SetResult(&result).
		Get(uri)
	if err != nil {
		return nil, err
	} else if res.StatusCode() == http.StatusNotFound {
		return nil, fmt.Errorf("pod with name %s not found: %w", name, ErrNotFound)
	} else if res.IsError() {
		if PureErrorResponse, ok := res.Error().(*PureErrorResponse); ok {
			return nil, fmt.Errorf("failed to get pod with name %s: %w", name, PureErrorResponse)
		}
		return nil, fmt.Errorf("failed to get pod with name %s, got status code %d", name, res.StatusCode())
	} else if len(result.Items) < 1 {
		return nil, fmt.Errorf("pod with name %s not found: %w", name, ErrNotFound)
	}

	return &result.Items[0], nil
}

func (fa *FlashClient) CreatePod(ctx context.Context, name string, podPost PodPostBody) (*Pod, error) {
	err := fa.RefreshSession(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to refresh session: %w", err)
	}

	uri := "/pods"
	result := Results[Pod]{}
	res, err := fa.RestClient.R().SetContext(ctx).
		SetQueryParam("names", name).
		SetBody(podPost).
		SetResult(&result).
		Post(uri)
	if err != nil {
		return nil, err
	} else if res.IsError() {
		if PureErrorResponse, ok := res.Error().(*PureErrorResponse); ok {
			return nil, fmt.Errorf("failed to create pod with name %s: %w", name, PureErrorResponse)
		}
		return nil, fmt.Errorf("failed to create pod with name %s, got status code %d", name, res.StatusCode())
	}
	if len(result.Items) == 0 {
		return nil, fmt.Errorf("failed to create pod, no pod returned")
	}

	return &result.Items[0], nil
}

func (fa *FlashClient) UpdatePod(ctx context.Context, id string, podPatch PodPatchBody) (*Pod, error) {
	err := fa.RefreshSession(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to refresh session: %w", err)
	}

	uri := "/pods"
	result := Results[Pod]{}
	res, err := fa.RestClient.R().SetContext(ctx).
		SetQueryParam("ids", id).
		SetBody(podPatch).
		SetResult(&result).
		Patch(uri)
	if err != nil {
		return nil, err
	} else if res.IsError() {
		if PureErrorResponse, ok := res.Error().(*PureErrorResponse); ok {
			return nil, fmt.Errorf("failed to update pod with ID %s: %w", id, PureErrorResponse)
		}
		return nil, fmt.Errorf("failed to update pod with ID %s, got status code %d", id, res.StatusCode())
	}
	if len(result.Items) == 0 {
		return nil, fmt.Errorf("failed to update pod, no pod returned")
	}

	return &result.Items[0], nil
}

func (fa *FlashClient) DestroyPod(ctx context.Context, id string) error {
	_, err := fa.UpdatePod(ctx, id, PodPatchBody{
		Destroyed: toPtr(true),
	})
	return err
}

func (fa *FlashClient) EradicatePod(ctx context.Context, id string) error {
	err := fa.RefreshSession(ctx)
	if err != nil {
		return fmt.Errorf("failed to refresh session: %w", err)
	}

	uri := "/pods"
	res, err := fa.RestClient.R().SetContext(ctx).
		SetQueryParam("ids", id).
		Delete(uri)
	if err != nil {
		return err
	} else if res.IsError() {
		if PureErrorResponse, ok := res.Error().(*PureErrorResponse); ok {
			return fmt.Errorf("failed to eradicate pod with ID %s: %w", id, PureErrorResponse)
		}
		return fmt.Errorf("failed to eradicate pod with ID %s, got status code %d", id, res.StatusCode())
	}

	return nil
}
