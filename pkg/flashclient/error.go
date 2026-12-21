package flashclient

import (
	"errors"
	"fmt"
	"strings"
)

var ErrNotFound = errors.New("resource not found")

type PureError struct {
	Context         string `json:"context,omitempty"`
	Message         string `json:"message"`
	LocationContext *struct {
		ResourceType string  `json:"resource_type,omitempty"`
		Name         string  `json:"name,omitempty"`
		Id           *string `json:"id,omitempty"`
	} `json:"location_context,omitempty"`
}

type PureErrorResponse struct {
	Errors []PureError `json:"errors,omitempty"`
}

func (e *PureErrorResponse) Error() string {
	output := []string{}
	for _, err := range e.Errors {
		output = append(output, err.Error())
	}

	return strings.Join(output, ", ")
}

func (e *PureError) Error() string {
	errDesc := []string{}
	if e.Message != "" {
		errDesc = append(errDesc, fmt.Sprintf("Msg=\"%s\"", e.Message))
	}
	if e.Context != "" {
		errDesc = append(errDesc, fmt.Sprintf("Context=\"%s\"", e.Context))
	}

	// if e.LocationContext != nil && (e.LocationContext.ResourceType != "" || e.LocationContext.Name != "" || e.LocationContext.Id != nil) {
	// 	loc := "LocationContext:"
	// 	if e.LocationContext.ResourceType != "" {
	// 		loc += " ResourceType=" + e.LocationContext.ResourceType
	// 	}
	// 	if e.LocationContext.Name != "" {
	// 		loc += " Name=" + e.LocationContext.Name
	// 	}
	// 	if e.LocationContext.Id != nil {
	// 		loc += " Id=" + *e.LocationContext.Id
	// 	}
	// 	errDesc = append(errDesc, loc)
	// }
	return fmt.Sprintf("PureError{%s}", strings.Join(errDesc, "; "))
}
