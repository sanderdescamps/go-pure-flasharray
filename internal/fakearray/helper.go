package fakearray

import (
	"fmt"
)

const (
	BYTES_IN_KIB int64 = 1024
	BYTES_IN_MIB int64 = 1024 * 1024
	BYTES_IN_GIB int64 = 1024 * 1024 * 1024
	BYTES_IN_TIB int64 = 1024 * 1024 * 1024 * 1024
	BYTES_IN_PIB int64 = 1024 * 1024 * 1024 * 1024 * 1024
)

func sliceToPointerSlice[T any](slice []T) []*T {
	result := make([]*T, len(slice))
	for i := range slice {
		result[i] = &slice[i]
	}
	return result
}

func toPtr[T any](value T) *T {
	return &value
}

func isAlphanumeric(char byte) bool {
	return char >= 'a' && char <= 'z' || char >= 'A' && char <= 'Z' || char >= '0' && char <= '9'
}

func isLetter(char byte) bool {
	return char >= 'a' && char <= 'z' || char >= 'A' && char <= 'Z'
}

func isOneOf(char byte, chars string) bool {
	for i := 0; i < len(chars); i++ {
		if char == chars[i] {
			return true
		}
	}
	return false
}

// Volume group name must be between 1 and 63 characters (alphanumeric and '-') in length and
// begin and end with a letter or number. The name must include at least one letter or '-'.
func validVolumeGroupName(name string) error {
	if len(name) < 1 || len(name) > 63 {
		return fmt.Errorf("volume group name must be between 1 and 63 characters")
	}

	if !isAlphanumeric(name[0]) || !isAlphanumeric(name[len(name)-1]) {
		return fmt.Errorf("volume group name must begin and end with a letter or number")
	}
	hasLetterOrHyphen := false
	for i := 0; i < len(name); i++ {
		char := name[i]
		if !isAlphanumeric(char) && char != '-' {
			return fmt.Errorf("volume group name may contain only letters, numbers, and hyphens")
		}
		if isLetter(char) || isOneOf(char, "-") {
			hasLetterOrHyphen = true
		}
	}
	if !hasLetterOrHyphen {
		return fmt.Errorf("volume group name must include at least one letter or hyphen")
	}
	return nil
}

// Volume name must be between 1 and 63 characters (alphanumeric, '_' and '-') in length and
// begin and end with a letter or number. The name must include at least one letter, '_', or '-'.
func validVolumeName(name string) error {
	if len(name) < 1 || len(name) > 63 {
		return fmt.Errorf("volume name must be between 1 and 63 characters")
	}

	if !isAlphanumeric(name[0]) || !isAlphanumeric(name[len(name)-1]) {
		return fmt.Errorf("volume name must begin and end with a letter or number")
	}
	hasLetterOrSpecial := false
	for i := 0; i < len(name); i++ {
		char := name[i]
		if !isAlphanumeric(char) && char != '-' && char != '_' {
			return fmt.Errorf("volume name may contain only letters, numbers, hyphens, and underscores")
		}
		if isLetter(char) || isOneOf(char, "-_") {
			hasLetterOrSpecial = true
		}
	}
	if !hasLetterOrSpecial {
		return fmt.Errorf("volume name must include at least one letter, '_', or '-'")
	}
	return nil
}
