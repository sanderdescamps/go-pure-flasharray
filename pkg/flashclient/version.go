package flashclient

import (
	"fmt"
	"strconv"
	"strings"
)

type ApiVersions []string

type VersionsResponse struct {
	Versions ApiVersions `json:"version"`
}

func parseVersion(version string) ([]int, error) {
	value := strings.TrimPrefix(strings.ToLower(version), "v")
	parts := strings.Split(value, ".")
	numbers := make([]int, len(parts))
	for i, part := range parts {
		if part == "" {
			return nil, fmt.Errorf("invalid version %q", version)
		}
		for _, c := range part {
			if c < '0' || c > '9' {
				return nil, fmt.Errorf("invalid version %q", version)
			}
		}
		n, err := strconv.Atoi(part)
		if err != nil {
			return nil, fmt.Errorf("invalid version %q: %w", version, err)
		}
		numbers[i] = n
	}
	return numbers, nil
}

func compareVersions(v1, v2 string) (int, error) {
	a, err := parseVersion(v1)
	if err != nil {
		return 0, err
	}
	b, err := parseVersion(v2)
	if err != nil {
		return 0, err
	}
	for i := 0; i < len(a) && i < len(b); i++ {
		if a[i] < b[i] {
			return -1, nil
		}
		if a[i] > b[i] {
			return 1, nil
		}
	}
	if len(a) < len(b) {
		return -1, nil
	}
	if len(a) > len(b) {
		return 1, nil
	}
	return 0, nil
}

func VersionLessThan(v1, v2 string) (bool, error) {
	comparison, err := compareVersions(v1, v2)
	return comparison < 0, err
}

func VersionEqual(v1, v2 string) (bool, error) {
	comparison, err := compareVersions(v1, v2)
	return comparison == 0 && err == nil, err
}

// Latest returns the highest version without modifying the receiver.
func (v ApiVersions) Latest() (string, error) {
	if len(v) == 0 {
		return "", fmt.Errorf("no API versions provided")
	}
	latest := v[0]
	if _, err := parseVersion(latest); err != nil {
		return "", err
	}
	for _, version := range v[1:] {
		less, err := VersionLessThan(latest, version)
		if err != nil {
			return "", err
		}
		if less {
			latest = version
		}
	}
	return latest, nil
}

func (v ApiVersions) Contains(version string) (bool, error) {
	if _, err := parseVersion(version); err != nil {
		return false, err
	}
	for _, candidate := range v {
		equal, err := VersionEqual(candidate, version)
		if err != nil {
			return false, err
		}
		if equal {
			return true, nil
		}
	}
	return false, nil
}
