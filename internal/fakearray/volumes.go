package fakearray

import (
	"errors"
	"fmt"
	"math/rand"
	"regexp"
	"time"

	"github.com/google/uuid"
	"github.com/sanderdescamps/go-pure-flasharray/pkg/flashclient"
)

var (
	ErrNotFound      = fmt.Errorf("not found")
	ErrAlreadyExists = fmt.Errorf("already exists")
)

func NewVolume(name string, volumePost flashclient.VolumePost) flashclient.Volume {
	priorityAdjustment := flashclient.NewPriorityAdjustmentDefault()
	if volumePost.PriorityAdjustment != nil {
		priorityAdjustment = *volumePost.PriorityAdjustment
	}

	destroyed := false
	if volumePost.Destroyed != nil {
		destroyed = *volumePost.Destroyed
	}

	qos := flashclient.NewQosDefault()
	if volumePost.QoS != nil {
		qos = *volumePost.QoS
	}

	newVolume := flashclient.Volume{
		VolumeShort: flashclient.VolumeShort{
			FixedReference: flashclient.FixedReference{
				Id:   uuid.New().String(),
				Name: name,
			},
		},
		DestroyableReference: flashclient.DestroyableReference{
			Destroyed: destroyed,
		},
		ConnectionCount:         0,
		Created:                 time.Now().UnixMilli(),
		HostEncryptionKeyStatus: "none",
		PriorityAdjustment:      priorityAdjustment,
		Provisioned:             volumePost.Provisioned,
		QoS:                     qos,
		Serial:                  NewVolumeSerial(),
		Space:                   flashclient.Space{},
		Pod:                     nil,
		Source:                  nil,
		Subtype:                 "regular",
		VolumeGroup:             flashclient.VolumeGroupShort{},
		RequestedPromotionState: "",
		PromotionStatus:         "promoted",
		Priority:                0,
	}

	return newVolume
}

func NewVolumeSerial() string {
	const (
		hexChars = "0123456789ABCDEF"
		length   = 24
	)

	b := make([]byte, length)
	for i := range b {
		b[i] = hexChars[rand.Intn(len(hexChars))]
	}
	return string(b)
}

func validateVolume(volume *flashclient.Volume) error {
	if volume == nil {
		return fmt.Errorf("volume is nil")
	}
	if volume.Id == "" {
		return fmt.Errorf("volume ID is empty")
	}
	if volume.Name == "" {
		return fmt.Errorf("volume name is empty")
	}

	groupName, volumeName := splitVolumeName(volume.Name)
	if groupName != "" {
		if err := validVolumeGroupName(groupName); err != nil {
			return err
		}
		if groupName != volume.VolumeGroup.Name {
			return fmt.Errorf("volume group name mismatch: expected %s, got %s", volume.VolumeGroup.Name, groupName)
		}
	}
	if err := validVolumeName(volumeName); err != nil {
		return err
	}

	if volume.QoS.BandwidthLimit != nil && (*volume.QoS.BandwidthLimit < 1*BYTES_IN_MIB || *volume.QoS.BandwidthLimit > 512*BYTES_IN_GIB) {
		return fmt.Errorf("Bandwidth limit must be between 1 MB/s and 512 GB/s. Got %d", *volume.QoS.BandwidthLimit)
	}
	if volume.QoS.IopsLimit != nil && (*volume.QoS.IopsLimit < 100 || *volume.QoS.IopsLimit > 100000000) {
		return fmt.Errorf("IOPS limit must be between 100 and 100000000. Got %d", *volume.QoS.IopsLimit)
	}
	if volume.Provisioned < 1*BYTES_IN_MIB || volume.Provisioned > 4*BYTES_IN_PIB {
		return fmt.Errorf("Volume size must be between 1 MB and 4 PB. Got %d", volume.Provisioned)
	}
	if volume.Provisioned%512 != 0 {
		return fmt.Errorf("Volume size must be a multiple of 512 bytes. Got %d", volume.Provisioned)
	}
	return nil
}

func (array *Array) GetVolume(id string) (*flashclient.Volume, error) {
	for i := range array.Volumes {
		if array.Volumes[i].Id == id {
			return array.Volumes[i], nil
		}
	}
	return nil, fmt.Errorf("volume with ID %s not found: %w", id, ErrNotFound)
}

func (array *Array) GetVolumeByName(name string) (*flashclient.Volume, error) {
	for i := range array.Volumes {
		if array.Volumes[i].Name == name {
			return array.Volumes[i], nil
		}
	}
	return nil, fmt.Errorf("volume with name %s not found: %w", name, ErrNotFound)
}

func (array *Array) GetVolumes(filters ...Filter[flashclient.Volume]) []*flashclient.Volume {
	result := make([]*flashclient.Volume, 0, len(array.Volumes))
	for _, volume := range array.Volumes {
		include := true
		for _, filter := range filters {
			if !filter(volume) {
				include = false
				break
			}
		}
		if include {
			result = append(result, volume)
		}
	}
	return result
	// return slices.Collect(maps.Values(array.Volumes)) --- IGNORE ---
}

// splitVolumeName splits a volume name into its volume group and volume name components.
// If the volume name does not contain a volume group, the first return value will be an empty string.
func splitVolumeName(name string) (string, string) {
	vgroupRegex := regexp.MustCompile(`^(([^\/\s]+)\/)?([^\/\s]+)$`)
	if vgroupRegex.MatchString(name) {
		subMatches := vgroupRegex.FindStringSubmatch(name)
		return subMatches[2], subMatches[3]
	}
	return "", name
}

func (array *Array) AddVolume(volume flashclient.Volume) (*flashclient.Volume, error) {
	originalName := volume.Name
	groupName, volumeName := splitVolumeName(volume.Name)
	if groupName != "" {
		if err := validVolumeGroupName(groupName); err != nil {
			return nil, err
		}
		volume.Name = volumeName
	}
	if volume.Id == "" {
		volume.Id = uuid.New().String()
	}
	if err := validateVolume(&volume); err != nil {
		return nil, err
	}
	volume.Name = originalName
	if _, err := array.GetVolumeByName(volume.Name); err == nil {
		return nil, fmt.Errorf("volume with name %s already exists: %w", volume.Name, ErrAlreadyExists)
	}

	if groupName != "" {
		volumeGroup, err := array.GetVolumeGroupByName(groupName)
		if errors.Is(err, ErrNotFound) {
			return nil, fmt.Errorf("volume group with name %s does not exist: %w", groupName, ErrNotFound)
		} else if err != nil {
			return nil, fmt.Errorf("failed to get volume group by name %s: %v", groupName, err)
		}

		volume.VolumeGroup = volumeGroup.VolumeGroupShort
	}

	array.Volumes = append(array.Volumes, &volume)
	return &volume, nil
}

func validateVolumeUpdate(volumePatch flashclient.VolumePatch) error {
	changeCount := 0
	if volumePatch.Name != nil {
		changeCount++
	}
	if volumePatch.Destroyed != nil {
		changeCount++
	}
	if volumePatch.Pod != nil {
		changeCount++
	}
	if volumePatch.QoS != nil {
		changeCount++
	}
	if volumePatch.VolumeGroup != nil {
		changeCount++
	}
	if changeCount > 1 {
		return fmt.Errorf("Invalid combination of parameters specified. (destroyed, pod, volume_group, name, qos ...)")
	}

	return nil
}

func (array *Array) UpdateVolume(id string, volumePatch flashclient.VolumePatch) (*flashclient.Volume, error) {
	if err := validateVolumeUpdate(volumePatch); err != nil {
		return nil, err
	}
	for i := range array.Volumes {
		if array.Volumes[i].Id == id {
			updatedVolume := *array.Volumes[i]
			if volumePatch.Name != nil {
				oldVolumeGroupName, _ := splitVolumeName(array.Volumes[i].Name)
				newVolumeGroupName, newVolumeName := splitVolumeName(*volumePatch.Name)
				if err := validVolumeName(newVolumeName); err != nil {
					return nil, err
				}
				if oldVolumeGroupName != newVolumeGroupName {
					return nil, NewPureError("Cannot move volume through rename.", *volumePatch.Name)
				}
				updatedVolume.Name = *volumePatch.Name
			}
			if volumePatch.Destroyed != nil {
				updatedVolume.Destroyed = *volumePatch.Destroyed
			}
			if volumePatch.Pod != nil {
				updatedVolume.Pod = volumePatch.Pod
			}
			if volumePatch.PriorityAdjustment != nil {
				updatedVolume.PriorityAdjustment = *volumePatch.PriorityAdjustment
			}
			if volumePatch.Provisioned != nil {
				updatedVolume.Provisioned = *volumePatch.Provisioned
			}
			if volumePatch.QoS != nil {
				if volumePatch.QoS.IopsLimit != nil {
					if *volumePatch.QoS.IopsLimit < 0 {
						updatedVolume.QoS.IopsLimit = nil
					} else {
						updatedVolume.QoS.IopsLimit = volumePatch.QoS.IopsLimit
					}
				}
				if volumePatch.QoS.BandwidthLimit != nil {
					if *volumePatch.QoS.BandwidthLimit < 0 {
						updatedVolume.QoS.BandwidthLimit = nil
					} else {
						updatedVolume.QoS.BandwidthLimit = volumePatch.QoS.BandwidthLimit
					}
				}
			}
			if volumePatch.RequestedPromotionState != nil {
				updatedVolume.RequestedPromotionState = *volumePatch.RequestedPromotionState
			}
			if newGroupRef := volumePatch.VolumeGroup; newGroupRef != nil {
				if newGroupRef.Name != nil && newGroupRef.Id != nil {
					return nil, NewPureError("Invalid combination of parameters specified.", "name, id")
				} else if newGroupRef.Name != nil {
					if *newGroupRef.Name != "" {
						newVolumeGroup, err := array.GetVolumeGroupByName(*newGroupRef.Name)
						if err != nil {
							return nil, NewPureError("Container does not exist.", *newGroupRef.Name)
						}
						updatedVolume.VolumeGroup = newVolumeGroup.VolumeGroupShort
					} else {
						updatedVolume.VolumeGroup = flashclient.VolumeGroupShort{}
					}

				} else if newGroupRef.Id != nil {
					if *newGroupRef.Id != "" {
						newVolumeGroup, err := array.GetVolumeGroup(*newGroupRef.Id)
						if err != nil {
							return nil, NewPureError("Container does not exist.", *newGroupRef.Id)
						}
						updatedVolume.VolumeGroup = newVolumeGroup.VolumeGroupShort
					} else {
						updatedVolume.VolumeGroup = flashclient.VolumeGroupShort{}
					}
				}
				// Moving a volume renames it to "<volume group>/<volume>" or strips the prefix.
				_, volumeName := splitVolumeName(updatedVolume.Name)
				if updatedVolume.VolumeGroup.Name != "" {
					updatedVolume.Name = updatedVolume.VolumeGroup.Name + "/" + volumeName
				} else {
					updatedVolume.Name = volumeName
				}
			}

			if err := validateVolume(&updatedVolume); err != nil {
				return nil, err
			}
			array.Volumes[i] = &updatedVolume

			return &updatedVolume, nil
		}
	}

	return nil, fmt.Errorf("volume with ID %s not found", id)
}

func (array *Array) EradicateVolume(id string) error {
	for i := range array.Volumes {
		if array.Volumes[i].Id == id {
			if !array.Volumes[i].Destroyed {
				return ErrVolumeNotDestroyed
			}
			array.Volumes = append(array.Volumes[:i], array.Volumes[i+1:]...)
			_ = array.removeVolumeFromAnyProtectionGroup(id)
			return nil
		}
	}
	return fmt.Errorf("volume with ID %s not found", id)
}
