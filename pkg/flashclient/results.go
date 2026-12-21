package flashclient

import (
	"fmt"

	"github.com/go-resty/resty/v2"
)

type Results[T any] struct {
	ContinuationToken  *string `json:"continuation_token,omitempty"`
	Items              []T     `json:"items"`
	TotalItemCount     int     `json:"total_item_count"`
	MoreItemsRemaining bool    `json:"more_items_remaining,omitempty"`
}

func NewResults[T any](items []T) Results[T] {
	return Results[T]{
		Items:              items,
		TotalItemCount:     len(items),
		MoreItemsRemaining: false,
	}
}

func collectPages[T any](fa *FlashClient, response *resty.Response, result Results[T]) ([]T, error) {
	items := result.Items
	seen := make(map[string]bool)
	for {
		token := response.Header().Get("x-next-token")
		if token == "" && result.ContinuationToken != nil {
			token = *result.ContinuationToken
		}
		if token == "" {
			if result.MoreItemsRemaining {
				return nil, fmt.Errorf("incomplete response: more items remain but no continuation token was returned")
			}
			return items, nil
		}
		if seen[token] {
			return nil, fmt.Errorf("pagination returned repeated continuation token")
		}
		seen[token] = true
		url := *response.Request.RawRequest.URL
		query := url.Query()
		query.Set("continuation_token", token)
		url.RawQuery = query.Encode()
		result = Results[T]{}
		var err error
		response, err = fa.RestClient.R().SetContext(response.Request.Context()).SetResult(&result).Get(url.String())
		if err != nil {
			return nil, fmt.Errorf("failed to retrieve next page: %w", err)
		}
		if response.IsError() {
			if pureErr, ok := response.Error().(*PureErrorResponse); ok {
				return nil, fmt.Errorf("failed to retrieve next page: %w", pureErr)
			}
			return nil, fmt.Errorf("failed to retrieve next page: status %d", response.StatusCode())
		}
		items = append(items, result.Items...)
	}
}
