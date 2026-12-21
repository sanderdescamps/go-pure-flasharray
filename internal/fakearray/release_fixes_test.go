package fakearray

import (
	"testing"

	"github.com/sanderdescamps/go-pure-flasharray/pkg/flashclient"
)

func TestConnectionsAllowMultipleVolumesAndRemoveAllGroupMembers(t *testing.T) {
	array := NewArray()
	group, err := array.AddHostGroup(*NewHostGroup("group"))
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"host-a", "host-b"} {
		host := NewHost(name, flashclient.HostPostBody{})
		host.HostGroup = group.HostGroupShort
		if _, err := array.AddHost(host); err != nil {
			t.Fatal(err)
		}
	}
	volumes := make([]*flashclient.Volume, 2)
	for i, name := range []string{"vol-a", "vol-b"} {
		volumes[i], err = array.AddVolume(NewVolume(name, flashclient.VolumePost{Provisioned: BYTES_IN_MIB}))
		if err != nil {
			t.Fatal(err)
		}
	}
	for _, volume := range volumes {
		if _, err := array.CreateHostGroupConnection(group.Name, volume.Id, flashclient.ConnectionPostBody{}); err != nil {
			t.Fatalf("create group connection: %v", err)
		}
	}
	if err := array.DeleteHostGroupConnection(group.Name, volumes[0].Id); err != nil {
		t.Fatal(err)
	}
	if len(array.Connections) != 2 || array.Connections[0].Volume.Id != volumes[1].Id || array.Connections[1].Volume.Id != volumes[1].Id {
		t.Fatalf("unexpected remaining connections: %+v", array.Connections)
	}
}

func TestVolumeGroupMemberIDAndEradication(t *testing.T) {
	array := NewArray()
	group, err := array.CreateVolumeGroup("group", flashclient.VolumeGroupPost{})
	if err != nil {
		t.Fatal(err)
	}

	volume, err := array.AddVolume(NewVolume("group/volume", flashclient.VolumePost{Provisioned: BYTES_IN_MIB}))
	if err != nil {
		t.Fatal(err)
	}
	members, err := array.GetVolumeGroupMembers([]string{group.Id}, []string{volume.Id})
	if err != nil || len(members) != 1 || members[0].Member.Id != volume.Id {
		t.Fatalf("members = %+v, error = %v", members, err)
	}
	if err := array.EradicateVolume(volume.Id); err == nil {
		t.Fatal("eradicated live volume")
	}
	if err := array.EradicateVolumeGroup(group.Id); err == nil {
		t.Fatal("eradicated live volume group")
	}
}

func TestLoadExportedSnapshots(t *testing.T) {
	array := NewArray()
	if err := array.LoadFromBytes("volume_snapshots.json", []byte(`{"items":[{"id":"volume-snapshot"}]}`)); err != nil {
		t.Fatal(err)
	}
	if err := array.LoadFromBytes("protection_group_snapshots.json", []byte(`{"items":[{"id":"group-snapshot"}]}`)); err != nil {
		t.Fatal(err)
	}
	if len(array.VolumeSnapshots) != 1 || array.VolumeSnapshots[0].Id != "volume-snapshot" ||
		len(array.ProtectionGroupSnapshots) != 1 || array.ProtectionGroupSnapshots[0].Id != "group-snapshot" {
		t.Fatal("snapshot data was not loaded")
	}
}

func TestProtectionGroupSnapshotIncludesMemberVolumeSnapshots(t *testing.T) {
	array := NewArray()
	pg, err := array.AddProtectionGroup(*NewProtectionGroupPost("pg"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := array.CreateVolumeGroup("vg", flashclient.VolumeGroupPost{}); err != nil {
		t.Fatal(err)
	}
	volume, err := array.AddVolume(NewVolume("vg/vol", flashclient.VolumePost{Provisioned: BYTES_IN_MIB}))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := array.AddVolume(NewVolume("other", flashclient.VolumePost{Provisioned: BYTES_IN_MIB})); err != nil {
		t.Fatal(err)
	}
	if _, err := array.AddProtectionGroupVolumeMember(pg.Id, volume.Id); err != nil {
		t.Fatal(err)
	}

	snapshot, err := array.CreateProtectionGroupSnapshot(pg.Id, flashclient.ProtectionGroupSnapshotPostBody{Suffix: toPtr("snap")})
	if err != nil {
		t.Fatal(err)
	}
	volumeSnapshots := array.GetVolumeSnapshots()
	if len(volumeSnapshots) != 1 {
		t.Fatalf("expected one member volume snapshot, got %+v", volumeSnapshots)
	}
	if got := volumeSnapshots[0]; got.Name != "pg.snap.vg/vol" || got.Source.Id != volume.Id || got.Suffix != "vol" || got.Provisioned != BYTES_IN_MIB {
		t.Fatalf("unexpected member volume snapshot: %+v", got)
	}

	if err := array.DestroyProtectionGroupSnapshot(snapshot.Id); err != nil {
		t.Fatal(err)
	}
	if !array.GetVolumeSnapshots()[0].Destroyed {
		t.Fatal("destroying the protection group snapshot must destroy its member volume snapshots")
	}
	if err := array.EradicateProtectionGroupSnapshot(snapshot.Id); err != nil {
		t.Fatal(err)
	}
	if remaining := array.GetVolumeSnapshots(); len(remaining) != 0 {
		t.Fatalf("eradicating the protection group snapshot must eradicate its member volume snapshots, got %+v", remaining)
	}
}
