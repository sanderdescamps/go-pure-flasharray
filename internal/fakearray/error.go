package fakearray

import "github.com/sanderdescamps/go-pure-flasharray/pkg/flashclient"

func NewPureError(message string, context string) *flashclient.PureError {
	return &flashclient.PureError{
		Message: message,
		Context: context,
	}
}
