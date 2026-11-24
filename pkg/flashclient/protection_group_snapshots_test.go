package flashclient_test

import (
	"context"
	"testing"

	"github.com/sanderdescamps/go-pure-flasharray/pkg/flashclient"
)

func TestProtectionGroupSnapshots(t *testing.T) {
	client, teardown := setupTestClient(t)
	t.Cleanup(func() { teardown(t) })

	t.Run("protection_group_snapshot_lifecycle", func(t *testing.T) {

		// Create a protection group to snapshot
		pgName := NewRandomName("pg", 8)
		t.Logf("Creating protection group %q", pgName)
		pg, err := client.CreateProtectionGroup(context.Background(), pgName)
		if err != nil {
			t.Fatalf("failed to create protection group %q: %v", pgName, err)
		}
		t.Cleanup(func() {
			if err := client.DestroyProtectionGroup(context.Background(), pg.Id); err != nil {
				t.Logf("warning: failed to destroy protection group %q: %v", pgName, err)
			}
			if err := client.EradicateProtectionGroup(context.Background(), pg.Id); err != nil {
				t.Logf("warning: failed to eradicate protection group %q: %v", pgName, err)
			}
		})
		t.Logf("Protection group created: Name=%s, ID=%s", pg.Name, pg.Id)

		volumeName := NewRandomName("volume", 8)
		t.Logf("Creating volume %q", volumeName)
		volume, err := client.CreateVolume(context.Background(), volumeName, flashclient.VolumePost{Provisioned: 5 * BYTES_IN_GIB})
		if err != nil {
			t.Fatalf("failed to create volume: %v", err)
		}
		t.Cleanup(func() {
			client.DestroyVolume(context.Background(), volume.Id)
			client.EradicateVolume(context.Background(), volume.Id)
		})

		// Add the volume to the protection group
		t.Logf("Adding volume %q to protection group %q", volumeName, pgName)
		if err := client.AddVolumeToProtectionGroup(context.Background(), pg.Id, volume.Id); err != nil {
			t.Fatalf("failed to add volume %q to protection group %q: %v", volumeName, pgName, err)
		}

		// Create a snapshot of the protection group
		snap, err := client.CreateProtectionGroupSnapshot(context.Background(), pg.Id, flashclient.ProtectionGroupSnapshotPostBody{})
		if err != nil {
			t.Fatalf("failed to create protection group snapshot: %v", err)
		}
		t.Logf("Protection group snapshot created: Name=%s, ID=%s", snap.Name, snap.Id)

		// List protection group snapshots and verify the new one is present
		t.Logf("Listing protection group snapshots for %q", pgName)
		snaps, err := client.GetProtectionGroupSnapshots(context.Background())
		if err != nil {
			t.Fatalf("failed to list protection group snapshots: %v", err)
		}
		found := false
		for _, s := range snaps {
			if s.Name == snap.Name {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("newly created snapshot %q not found in list", snap.Name)
		}

		// List protection group snapshots for the specific source protection group and verify the new one is present
		t.Logf("Listing protection group snapshots for %q", pgName)
		snaps, err = client.GetProtectionGroupSnapshotsForSource(context.Background(), pg.Id)
		if err != nil {
			t.Fatalf("failed to list protection group snapshots: %v", err)
		}
		found = false
		for _, s := range snaps {
			if s.Name == snap.Name {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("newly created snapshot %q not found in list", snap.Name)
		}

		// Delete the snapshot explicitly (before cleanup runs) to verify deletion works
		t.Logf("Deleting protection group snapshot %q", snap.Name)
		if err := client.DestroyProtectionGroupSnapshot(context.Background(), snap.Id); err != nil {
			t.Fatalf("failed to delete protection group snapshot Name=%s, ID=%s: %v", snap.Name, snap.Id, err)
		}
		if err := client.EradicateProtectionGroupSnapshot(context.Background(), snap.Id); err != nil {
			t.Fatalf("failed to delete protection group snapshot Name=%s, ID=%s: %v", snap.Name, snap.Id, err)
		}

		// Verify the snapshot no longer exists
		t.Logf("Verifying protection group snapshot Name=%s, ID=%s is deleted", snap.Name, snap.Id)
		_, err = client.GetProtectionGroupSnapshot(context.Background(), snap.Id)
		if err == nil {
			t.Errorf("expected error when getting deleted snapshot Name=%s, ID=%s, but got none", snap.Name, snap.Id)
		}
	})
}
