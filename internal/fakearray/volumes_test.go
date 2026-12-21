package fakearray

import (
	"strings"
	"testing"

	"github.com/sanderdescamps/go-pure-flasharray/pkg/flashclient"
)

func TestValidateVolumeRequiredFields(t *testing.T) {
	tests := []struct {
		name      string
		volume    *flashclient.Volume
		wantError string
	}{
		{name: "nil volume", wantError: "volume is nil"},
		{name: "empty ID", volume: &flashclient.Volume{}, wantError: "volume ID is empty"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := validateVolume(test.volume)
			if err == nil || err.Error() != test.wantError {
				t.Fatalf("validateVolume() error = %v, want %q", err, test.wantError)
			}
		})
	}
}

func TestValidateVolumeLimits(t *testing.T) {
	const sizeError = "Volume size must be between 1 MB and 4 PB"
	const bandwidthError = "Bandwidth limit must be between 1 MB/s and 512 GB/s"
	tests := []struct {
		name        string
		provisioned int64
		bandwidth   *int64
		wantError   string
	}{
		{name: "unset bandwidth", provisioned: 2 * BYTES_IN_MIB},
		{name: "minimum bandwidth", provisioned: 2 * BYTES_IN_MIB, bandwidth: toPtr(int64(BYTES_IN_MIB))},
		{name: "maximum bandwidth", provisioned: 2 * BYTES_IN_MIB, bandwidth: toPtr(int64(512 * BYTES_IN_GIB))},
		{name: "intermediate bandwidth", provisioned: 2 * BYTES_IN_MIB, bandwidth: toPtr(int64(BYTES_IN_GIB))},
		{name: "negative bandwidth", provisioned: 2 * BYTES_IN_MIB, bandwidth: toPtr(int64(-1)), wantError: bandwidthError},
		{name: "zero bandwidth", provisioned: 2 * BYTES_IN_MIB, bandwidth: toPtr(int64(0)), wantError: bandwidthError},
		{name: "bandwidth below minimum", provisioned: 2 * BYTES_IN_MIB, bandwidth: toPtr(int64(BYTES_IN_MIB - 1)), wantError: bandwidthError},
		{name: "bandwidth above maximum", provisioned: 2 * BYTES_IN_MIB, bandwidth: toPtr(int64(512*BYTES_IN_GIB + 1)), wantError: bandwidthError},
		{name: "minimum size", provisioned: BYTES_IN_MIB},
		{name: "maximum size", provisioned: 4 * BYTES_IN_PIB},
		{name: "negative size", provisioned: -512, wantError: sizeError},
		{name: "zero size", provisioned: 0, wantError: sizeError},
		{name: "size below minimum", provisioned: BYTES_IN_MIB - 512, wantError: sizeError},
		{name: "size above maximum", provisioned: 4*BYTES_IN_PIB + 512, wantError: sizeError},
		{name: "aligned size", provisioned: BYTES_IN_MIB + 512},
		{name: "unaligned size", provisioned: 2*BYTES_IN_MIB + 1, wantError: "Volume size must be a multiple of 512"},
		{name: "one byte below aligned size", provisioned: 2*BYTES_IN_MIB - 1, wantError: "Volume size must be a multiple of 512"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			volume := NewVolume("volume1", flashclient.VolumePost{Provisioned: test.provisioned})
			volume.Provisioned = test.provisioned
			volume.QoS.BandwidthLimit = test.bandwidth
			err := validateVolume(&volume)
			if test.wantError == "" {
				if err != nil {
					t.Fatalf("validateVolume() error = %v, want nil", err)
				}
			} else if err == nil || !strings.HasPrefix(err.Error(), test.wantError) {
				t.Fatalf("validateVolume() error = %v, want prefix %q", err, test.wantError)
			}
		})
	}
}

func TestValidateVolumeName(t *testing.T) {
	const endpointError = "volume name must begin and end with a letter or number"
	const characterError = "volume name may contain only letters, numbers, hyphens, and underscores"
	const numericError = "volume name must include at least one letter, '_', or '-'"
	tests := []struct {
		name      string
		value     string
		wantError string
	}{
		{name: "single lowercase letter", value: "a"},
		{name: "single uppercase letter", value: "Z"},
		{name: "maximum length", value: strings.Repeat("a", 63)},
		{name: "letters and digits", value: "Volume123"},
		{name: "digit endpoints with letter", value: "1a2"},
		{name: "underscore between digits", value: "1_2"},
		{name: "hyphen between digits", value: "1-2"},
		{name: "all allowed characters", value: "A_z-09"},
		{name: "empty", wantError: "volume name is empty"},
		{name: "too long", value: strings.Repeat("a", 64), wantError: "volume name must be between 1 and 63 characters"},
		{name: "single digit", value: "1", wantError: numericError},
		{name: "digits only", value: "123456", wantError: numericError},
		{name: "leading hyphen", value: "-abc", wantError: endpointError},
		{name: "trailing hyphen", value: "abc-", wantError: endpointError},
		{name: "leading underscore", value: "_abc", wantError: endpointError},
		{name: "trailing underscore", value: "abc_", wantError: endpointError},
		{name: "single hyphen", value: "-", wantError: endpointError},
		{name: "single underscore", value: "_", wantError: endpointError},
		{name: "space", value: "a b", wantError: characterError},
		{name: "period", value: "a.b", wantError: characterError},
		{name: "punctuation", value: "a@b", wantError: characterError},
		{name: "newline", value: "a\nb", wantError: characterError},
		{name: "non ASCII letter", value: "a\u00e9b", wantError: characterError},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			volume := NewVolume(test.value, flashclient.VolumePost{Provisioned: 2 * BYTES_IN_MIB})
			err := validateVolume(&volume)
			if test.wantError == "" {
				if err != nil {
					t.Fatalf("validateVolume() error = %v, want nil", err)
				}
			} else if err == nil || err.Error() != test.wantError {
				t.Fatalf("validateVolume() error = %v, want %q", err, test.wantError)
			}
		})
	}
}

func TestUpdateVolumeGroupRenamesVolume(t *testing.T) {
	array := &Array{}
	volumeGroup, err := array.CreateVolumeGroup("vg", flashclient.VolumeGroupPost{})
	if err != nil {
		t.Fatal(err)
	}
	volume, err := array.AddVolume(NewVolume("vol", flashclient.VolumePost{Provisioned: 1048576}))
	if err != nil {
		t.Fatal(err)
	}

	moved, err := array.UpdateVolume(volume.Id, flashclient.VolumePatch{VolumeGroup: &flashclient.VolumePatchVolumeGroup{Id: &volumeGroup.Id}})
	if err != nil {
		t.Fatal(err)
	}
	if moved.Name != "vg/vol" {
		t.Errorf("volume moved into a volume group is named %q, want %q", moved.Name, "vg/vol")
	}

	empty := ""
	moved, err = array.UpdateVolume(volume.Id, flashclient.VolumePatch{VolumeGroup: &flashclient.VolumePatchVolumeGroup{Id: &empty}})
	if err != nil {
		t.Fatal(err)
	}
	if moved.Name != "vol" {
		t.Errorf("volume moved out of a volume group is named %q, want %q", moved.Name, "vol")
	}
}
