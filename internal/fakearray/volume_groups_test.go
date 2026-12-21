package fakearray

import (
	"strings"
	"testing"

	"github.com/sanderdescamps/go-pure-flasharray/pkg/flashclient"
)

func TestValidateVolumeGroupName(t *testing.T) {
	validNames := []string{"a", "A1", "1a", "a-b", "a--b", strings.Repeat("a", 63)}
	for _, name := range validNames {
		t.Run(name, func(t *testing.T) {
			if err := validateVolumeGroup(NewVolumeGroup(name, nil)); err != nil {
				t.Errorf("validateVolumeGroup(%q) returned an error: %v", name, err)
			}
		})
	}

	invalidNames := []string{
		"",
		"1",
		"-a",
		"a-",
		"a_b",
		"a b",
		strings.Repeat("a", 64),
		"é",
	}
	for _, name := range invalidNames {
		t.Run("invalid_"+name, func(t *testing.T) {
			if err := validateVolumeGroup(NewVolumeGroup(name, nil)); err == nil {
				t.Errorf("validateVolumeGroup(%q) succeeded", name)
			}
		})
	}
}

func TestVolumeGroupNameValidationOnCreateAndUpdate(t *testing.T) {
	array := &Array{}
	if _, err := array.CreateVolumeGroup("123", flashclient.VolumeGroupPost{}); err == nil {
		t.Fatal("CreateVolumeGroup accepted a name containing only numbers")
	}

	volumeGroup := NewVolumeGroup("valid-name", nil)
	array.VolumeGroups = append(array.VolumeGroups, volumeGroup)
	invalidName := "invalid_name"
	if _, err := array.UpdateVolumeGroup(volumeGroup.Id, flashclient.VolumeGroupPatch{Name: &invalidName}); err == nil {
		t.Fatal("UpdateVolumeGroup accepted an invalid name")
	}
	if volumeGroup.Name != "valid-name" {
		t.Fatalf("failed update changed the name to %q", volumeGroup.Name)
	}
}

func TestUpdateVolumeGroupQoS(t *testing.T) {
	array := &Array{}
	iops, bandwidth := int64(500000), int64(1048576)
	volumeGroup, err := array.CreateVolumeGroup("vg", flashclient.VolumeGroupPost{QoS: &flashclient.Qos{IopsLimit: &iops, BandwidthLimit: &bandwidth}})
	if err != nil {
		t.Fatal(err)
	}

	clear := int64(-1)
	updated, err := array.UpdateVolumeGroup(volumeGroup.Id, flashclient.VolumeGroupPatch{QoS: &flashclient.Qos{IopsLimit: &clear}})
	if err != nil {
		t.Fatal(err)
	}
	if updated.QoS.IopsLimit != nil {
		t.Errorf("negative IOPS limit was stored as %d instead of clearing the limit", *updated.QoS.IopsLimit)
	}
	if updated.QoS.BandwidthLimit == nil || *updated.QoS.BandwidthLimit != bandwidth {
		t.Errorf("omitted bandwidth limit changed to %v", updated.QoS.BandwidthLimit)
	}
}
