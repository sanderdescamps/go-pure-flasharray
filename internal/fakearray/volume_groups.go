package fakearray

import (
	"fmt"
	"slices"

	"github.com/google/uuid"
	"github.com/sanderdescamps/go-pure-flasharray/pkg/flashclient"
)

func validateVolumeGroup(vg *flashclient.VolumeGroup) error {
	if vg == nil {
		return fmt.Errorf("volume group is nil")
	}

	if err := validVolumeGroupName(vg.Name); err != nil {
		return err
	}

	return nil
}

func NewVolumeGroup(name string, post *flashclient.VolumeGroupPost) *flashclient.VolumeGroup {
	priorityAdjustment := flashclient.NewPriorityAdjustmentDefault()
	if post != nil && post.PriorityAdjustment != nil {
		priorityAdjustment = *post.PriorityAdjustment
	}

	destroyed := false

	qos := flashclient.NewQosDefault()
	if post != nil && post.QoS != nil {
		qos = *post.QoS
	}

	return &flashclient.VolumeGroup{
		VolumeGroupShort: flashclient.VolumeGroupShort{
			FixedReference: flashclient.FixedReference{
				Id:   uuid.New().String(),
				Name: name,
			},
		},
		DestroyableReference: flashclient.DestroyableReference{
			Destroyed: destroyed,
		},
		PriorityAdjustment: priorityAdjustment,
		QoS:                qos,
	}
}

func (array *Array) GetVolumeGroup(id string) (*flashclient.VolumeGroup, error) {
	for i := range array.VolumeGroups {
		if array.VolumeGroups[i].Id == id {
			return array.VolumeGroups[i], nil
		}
	}
	return nil, fmt.Errorf("volume group with ID %s not found", id)
}

func (array *Array) GetVolumeGroupByName(name string) (*flashclient.VolumeGroup, error) {
	for i := range array.VolumeGroups {
		if array.VolumeGroups[i].Name == name {
			return array.VolumeGroups[i], nil
		}
	}
	return nil, fmt.Errorf("volume group with name %s not found: %w", name, ErrNotFound)
}

func (array *Array) GetVolumeGroups(filters ...Filter[flashclient.VolumeGroup]) []flashclient.VolumeGroup {
	volumeGroups := []flashclient.VolumeGroup{}
	for _, vg := range array.VolumeGroups {
		include := true
		for _, filter := range filters {
			if !filter(vg) {
				include = false
				break
			}
		}
		if include {
			volumeGroups = append(volumeGroups, *vg)
		}
	}
	return volumeGroups
}

func (array *Array) AddVolumeGroup(vg flashclient.VolumeGroup) (*flashclient.VolumeGroup, error) {
	if err := validateVolumeGroup(&vg); err != nil {
		return nil, err
	}
	if _, err := array.GetVolumeGroupByName(vg.Name); err == nil {
		return nil, fmt.Errorf("volume group with name %s already exists: %w", vg.Name, ErrAlreadyExists)
	}
	if vg.Id == "" {
		vg.Id = uuid.New().String()
	}
	array.VolumeGroups = append(array.VolumeGroups, &vg)
	return &vg, nil
}

func (array *Array) CreateVolumeGroup(name string, post flashclient.VolumeGroupPost) (*flashclient.VolumeGroup, error) {
	newVolumeGroup := NewVolumeGroup(name, &post)
	return array.AddVolumeGroup(*newVolumeGroup)
}

func (array *Array) UpdateVolumeGroup(id string, vgPatch flashclient.VolumeGroupPatch) (*flashclient.VolumeGroup, error) {
	for i := range array.VolumeGroups {
		if array.VolumeGroups[i].Id == id {
			if vgPatch.Name != nil {
				updated := *array.VolumeGroups[i]
				updated.Name = *vgPatch.Name
				if err := validateVolumeGroup(&updated); err != nil {
					return nil, err
				}
				array.VolumeGroups[i].Name = updated.Name
			}
			if vgPatch.Destroyed != nil {
				array.VolumeGroups[i].Destroyed = *vgPatch.Destroyed
			}
			if vgPatch.PriorityAdjustment != nil {
				array.VolumeGroups[i].PriorityAdjustment = *vgPatch.PriorityAdjustment
			}
			if vgPatch.QoS != nil {
				qos := &array.VolumeGroups[i].QoS
				if vgPatch.QoS.IopsLimit != nil {
					if *vgPatch.QoS.IopsLimit < 0 {
						qos.IopsLimit = nil
					} else {
						qos.IopsLimit = vgPatch.QoS.IopsLimit
					}
				}
				if vgPatch.QoS.BandwidthLimit != nil {
					if *vgPatch.QoS.BandwidthLimit < 0 {
						qos.BandwidthLimit = nil
					} else {
						qos.BandwidthLimit = vgPatch.QoS.BandwidthLimit
					}
				}
			}
			return array.VolumeGroups[i], nil
		}
	}

	return nil, fmt.Errorf("volume group with ID %s not found", id)
}

func (array *Array) DestroyVolumeGroup(id string) error {
	_, err := array.UpdateVolumeGroup(id, flashclient.VolumeGroupPatch{Destroyed: toPtr(true)})
	return err
}

func (array *Array) EradicateVolumeGroup(id string) error {
	for i := range array.VolumeGroups {
		if array.VolumeGroups[i].Id == id {
			if !array.VolumeGroups[i].Destroyed {
				return fmt.Errorf("volume group with ID %s is not yet destroyed", id)
			}
			array.VolumeGroups = append(array.VolumeGroups[:i], array.VolumeGroups[i+1:]...)
			return nil
		}
	}
	return fmt.Errorf("volume group with ID %s not found", id)
}

func (array *Array) GetVolumeGroupMembers(volumeGroupIds []string, volumeIds []string) ([]flashclient.VolumeGroupMember, error) {
	members := []flashclient.VolumeGroupMember{}
	for _, volume := range array.Volumes {
		if volume.Destroyed || volume.VolumeGroup.Id == "" {
			continue
		}
		if len(volumeIds) < 1 || slices.Contains(volumeIds, volume.Id) {
			if len(volumeGroupIds) < 1 || slices.Contains(volumeGroupIds, volume.VolumeGroup.Id) {
				members = append(members, flashclient.VolumeGroupMember{
					Group:  volume.VolumeGroup,
					Member: volume.VolumeShort,
				})
			}
		}
	}
	return members, nil
}
