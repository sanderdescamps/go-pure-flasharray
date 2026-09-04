package flashclient

import (
	"slices"
	"strings"
)

type QueryParams []QueryParam

func (f *QueryParams) AddParam(key string, values ...string) {
	*f = append(*f, QueryParam{
		Key:    key,
		Values: values,
	})
}

func (f *QueryParams) GetParam(key string, values ...string) (string, bool) {
	for _, option := range *f {
		if option.Key == key {
			return strings.Join(option.Values, ","), true
		}
	}
	return "", false
}

func (f *QueryParams) GetAllowedParam(allowedKeys []string) *QueryParams {
	allowed := &QueryParams{}
	for _, param := range *f {
		if slices.Contains(allowedKeys, param.Key) {
			allowed.AddParam(param.Key, param.Values...)
		}
	}
	return allowed
}

type QueryParam struct {
	Key    string   `json:"key,omitempty"`
	Values []string `json:"value,omitempty"`
}

type Filter func(*QueryParams)

func WithOption(key string, values ...string) Filter {
	return func(params *QueryParams) {
		params.AddParam(key, values...)
	}
}

func WithGroupNames(groupNames ...string) Filter {
	return WithOption("group_names", groupNames...)
}

func WithHostNames(hostNames ...string) Filter {
	return WithOption("host_names", hostNames...)
}

func WithHostGroupNames(hostGroupNames ...string) Filter {
	return WithOption("host_group_names", hostGroupNames...)
}

func WithVolumeIDs(volumeIDs ...string) Filter {
	return WithOption("volume_ids", volumeIDs...)
}

func WithVolumeNames(volumeNames ...string) Filter {
	return WithOption("volume_names", volumeNames...)
}
