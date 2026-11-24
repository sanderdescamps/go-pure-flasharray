package flashclient_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/sanderdescamps/go-pure-flasharray/pkg/flashclient"
)

func TestVolumeGroups(t *testing.T) {
	client, teardown := setupTestClient(t)
	t.Cleanup(func() { teardown(t) })

	t.Run("volume_group_list", func(t *testing.T) {
		vgroups, err := client.GetVolumeGroups(context.Background())
		if err != nil {
			t.Fatalf("Failed to get volume groups: %v", err)
		}
		if lenVGroups := len(vgroups); lenVGroups > 0 {
			t.Logf("%d Volume groups found", lenVGroups)
		} else {
			t.Errorf("Expected at least 1 volume group")
		}
	})

	t.Run("volume_group_create", func(t *testing.T) {
		volumeGroupPost := flashclient.VolumeGroupPost{
			QoS: &flashclient.Qos{
				BandwidthLimit: new(2 * BYTES_IN_GIB),
			},
		}
		name := NewRandomName("volume-group", 8)
		volumeGroup, err := client.CreateVolumeGroup(context.Background(), name, volumeGroupPost)
		if err != nil {
			t.Fatalf("Failed to create volume group: %v", err)
		}
		t.Logf("Volume group created successfully: name=%s, Id=%s", volumeGroup.Name, volumeGroup.Id)

		vgroup, err := client.GetVolumeGroupByName(context.Background(), name)
		if err != nil {
			t.Fatalf("Failed to get volume group by name: %v", err)
		} else if vgroup.Name != name {
			t.Fatalf("Expected volume group name %s, got %s", name, vgroup.Name)
		}
		t.Logf("Volume group retrieved successfully by name: name=%s, Id=%s", vgroup.Name, vgroup.Id)

		vgroup, err = client.GetVolumeGroup(context.Background(), volumeGroup.Id)
		if err != nil {
			t.Fatalf("Failed to get volume group by ID: %v", err)
		} else if vgroup.Name != name {
			t.Fatalf("Expected volume group name %s, got %s", name, vgroup.Name)
		}
		t.Logf("Volume group retrieved successfully by ID: name=%s, Id=%s", vgroup.Name, vgroup.Id)

		err = client.DestroyVolumeGroup(context.Background(), volumeGroup.Id)
		if err != nil {
			t.Fatalf("Failed to destroy volume group by ID: %v", err)
		}
		t.Logf("Volume group destroyed successfully by ID: name=%s, Id=%s", volumeGroup.Name, volumeGroup.Id)

		err = client.EradicateVolumeGroup(context.Background(), volumeGroup.Id)
		if err != nil {
			t.Fatalf("Failed to eradicate volume group by ID: %v", err)
		}
		t.Logf("Volume group eradicated successfully by ID: name=%s, Id=%s", volumeGroup.Name, volumeGroup.Id)
	})

	t.Run("volume_group_update_rename", func(t *testing.T) {
		name := NewRandomName("volume-group", 8)
		vg, err := client.CreateVolumeGroup(context.Background(), name, flashclient.VolumeGroupPost{})
		if err != nil {
			t.Fatalf("Failed to create volume group: %v", err)
		}
		t.Cleanup(func() {
			client.DestroyVolumeGroup(context.Background(), vg.Id)
			client.EradicateVolumeGroup(context.Background(), vg.Id)
		})

		newName := NewRandomName("volume-group", 8)
		updated, err := client.UpdateVolumeGroup(context.Background(), vg.Id, flashclient.VolumeGroupPatch{Name: toPtr(newName)})
		if err != nil {
			t.Fatalf("Failed to rename volume group: %v", err)
		}
		if updated.Name != newName {
			t.Errorf("Expected volume group name %s, got %s", newName, updated.Name)
		}
		t.Logf("Volume group renamed: %s -> %s", name, updated.Name)

		retrieved, err := client.GetVolumeGroupByName(context.Background(), newName)
		if err != nil {
			t.Fatalf("Failed to get volume group by new name: %v", err)
		}
		if retrieved.Name != newName {
			t.Errorf("Expected volume group name %s, got %s", newName, retrieved.Name)
		}
	})

	t.Run("volume_group_get_not_found", func(t *testing.T) {
		_, err := client.GetVolumeGroup(context.Background(), "00000000-0000-0000-0000-000000000000")
		if err == nil {
			t.Fatalf("Expected error when getting non-existent volume group, got nil")
		}
		t.Logf("Expected error for non-existent volume group ID: %v", err)
	})

	t.Run("volume_group_get_by_name_not_found", func(t *testing.T) {
		_, err := client.GetVolumeGroupByName(context.Background(), "non-existent-volume-group-name")
		if err == nil {
			t.Fatalf("Expected error when getting non-existent volume group by name, got nil")
		}
		t.Logf("Got expected error for non-existent volume group name: %v", err)
	})

	t.Run("volume_group_member_add_remove", func(t *testing.T) {
		vGroupName := NewRandomName("volume-group", 8)
		volumeGroup, err := client.CreateVolumeGroup(context.Background(), vGroupName, flashclient.VolumeGroupPost{})
		if err != nil {
			t.Fatalf("Failed to create volume group: %v", err)
		}

		//create volume 1 within the volume group
		volumeName1 := fmt.Sprintf("%s/%s", volumeGroup.Name, NewRandomName("volume_1", 8))
		volume1, err := client.CreateVolume(context.Background(), volumeName1, flashclient.VolumePost{Provisioned: 1048576})
		if err != nil {
			t.Fatalf("Failed to create volume: %v", err)
		}

		//create volume 2 within the volume group
		volumeName2 := fmt.Sprintf("%s/%s", volumeGroup.Name, NewRandomName("volume_2", 8))
		volume2, err := client.CreateVolume(context.Background(), volumeName2, flashclient.VolumePost{Provisioned: 1048576})
		if err != nil {
			t.Fatalf("Failed to create volume: %v", err)
		}

		err = client.DestroyVolume(context.Background(), volume1.Id)
		if err != nil {
			t.Fatalf("Failed to destroy volume 1: %v", err)
		}

		members, err := client.GetVolumeGroupMembers(context.Background(), volumeGroup.Id)
		if err != nil {
			t.Fatalf("Failed to get volume group members: %v", err)
		}

		foundVolume2 := false
		for _, member := range members {
			if member.Member.Id == volume1.Id {
				t.Fatalf("Expected volume 1 to be removed from volume group, but it is still a member")
			}
			if member.Member.Id == volume2.Id {
				foundVolume2 = true
			}
		}
		if !foundVolume2 {
			t.Fatalf("Expected volume 2 to be a member of the volume group, but it is not found")
		}

		//cleanup
		err = client.DestroyVolume(context.Background(), volume2.Id)
		if err != nil {
			t.Fatalf("Failed to destroy volume 2: %v", err)
		}
		err = client.DestroyVolumeGroup(context.Background(), volumeGroup.Id)
		if err != nil {
			t.Fatalf("Failed to destroy volume group: %v", err)
		}

		err = client.EradicateVolume(context.Background(), volume1.Id)
		if err != nil {
			t.Fatalf("Failed to eradicate volume 1: %v", err)
		}
		err = client.EradicateVolume(context.Background(), volume2.Id)
		if err != nil {
			t.Fatalf("Failed to eradicate volume 2: %v", err)
		}
		err = client.EradicateVolumeGroup(context.Background(), volumeGroup.Id)
		if err != nil {
			t.Fatalf("Failed to eradicate volume group: %v", err)
		}

	})
}
