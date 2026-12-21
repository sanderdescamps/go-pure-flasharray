package flashclient_test

import (
	"context"
	"encoding/json"
	"reflect"
	"testing"

	"github.com/sanderdescamps/go-pure-flasharray/pkg/flashclient"
)

const (
	BYTES_IN_KIB int64 = 1024
	BYTES_IN_MIB int64 = 1024 * 1024
	BYTES_IN_GIB int64 = 1024 * 1024 * 1024
	BYTES_IN_TIB int64 = 1024 * 1024 * 1024 * 1024
	BYTES_IN_PIB int64 = 1024 * 1024 * 1024 * 1024 * 1024
)

func TestQosMarshalJSON(t *testing.T) {
	negative := int64(-1)
	otherNegative := int64(-100)
	zero := int64(0)
	bandwidth := int64(2000000)
	iops := int64(1000)

	cases := []struct {
		name string
		qos  flashclient.Qos
		want string
	}{
		{
			name: "nil limits",
			want: `{}`,
		},
		{
			name: "negative limits",
			qos:  flashclient.Qos{BandwidthLimit: &negative, IopsLimit: &otherNegative},
			want: `{"bandwidth_limit":"","iops_limit":""}`,
		},
		{
			name: "positive limits",
			qos:  flashclient.Qos{BandwidthLimit: &bandwidth, IopsLimit: &iops},
			want: `{"bandwidth_limit":2000000,"iops_limit":1000}`,
		},
		{
			name: "only bandwidth limit",
			qos:  flashclient.Qos{BandwidthLimit: &bandwidth},
			want: `{"bandwidth_limit":2000000}`,
		},
		{
			name: "only iops limit",
			qos:  flashclient.Qos{IopsLimit: &iops},
			want: `{"iops_limit":1000}`,
		},
		{
			name: "zero limits",
			qos:  flashclient.Qos{BandwidthLimit: &zero, IopsLimit: &zero},
			want: `{"bandwidth_limit":0,"iops_limit":0}`,
		},
		{
			name: "positive bandwidth and negative iops",
			qos:  flashclient.Qos{BandwidthLimit: &bandwidth, IopsLimit: &negative},
			want: `{"bandwidth_limit":2000000,"iops_limit":""}`,
		},
		{
			name: "negative bandwidth and nil iops",
			qos:  flashclient.Qos{BandwidthLimit: &negative},
			want: `{"bandwidth_limit":""}`,
		},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			for _, value := range []any{test.qos, &test.qos} {
				encoded, err := json.Marshal(value)
				if err != nil {
					t.Fatalf("json.Marshal() error: %v", err)
				}
				if string(encoded) != test.want {
					t.Errorf("json.Marshal() = %s, want %s", encoded, test.want)
				}
			}
		})
	}
}

func TestPodShortMarshalOmitsUnsetReferenceFields(t *testing.T) {
	encoded, err := json.Marshal(flashclient.PodShort{Name: "pod"})
	if err != nil {
		t.Fatalf("json.Marshal() error: %v", err)
	}
	if got, want := string(encoded), `{"name":"pod"}`; got != want {
		t.Errorf("json.Marshal() = %s, want %s", got, want)
	}
}

func TestQosUnmarshalJSON(t *testing.T) {
	negative := int64(-1)
	zero := int64(0)
	bandwidth := int64(2000000)
	iops := int64(1000)
	initial := flashclient.Qos{BandwidthLimit: &bandwidth, IopsLimit: &iops}

	cases := []struct {
		name    string
		data    string
		initial flashclient.Qos
		want    flashclient.Qos
		wantErr bool
	}{
		{name: "empty strings", data: `{"bandwidth_limit":"","iops_limit":""}`, want: flashclient.Qos{BandwidthLimit: &negative, IopsLimit: &negative}},
		{name: "numbers", data: `{"bandwidth_limit":2000000,"iops_limit":1000}`, want: initial},
		{name: "zero", data: `{"bandwidth_limit":0,"iops_limit":0}`, want: flashclient.Qos{BandwidthLimit: &zero, IopsLimit: &zero}},
		{name: "negative numbers", data: `{"bandwidth_limit":-1,"iops_limit":-1}`, want: flashclient.Qos{BandwidthLimit: &negative, IopsLimit: &negative}},
		{name: "mixed limits", data: `{"bandwidth_limit":2000000,"iops_limit":""}`, want: flashclient.Qos{BandwidthLimit: &bandwidth, IopsLimit: &negative}},
		{name: "null limits", data: `{"bandwidth_limit":null,"iops_limit":null}`, initial: initial},
		{name: "omitted limits", data: `{}`, initial: initial, want: initial},
		{name: "omitted bandwidth", data: `{"iops_limit":""}`, initial: initial, want: flashclient.Qos{BandwidthLimit: &bandwidth, IopsLimit: &negative}},
		{name: "omitted iops", data: `{"bandwidth_limit":""}`, initial: initial, want: flashclient.Qos{BandwidthLimit: &negative, IopsLimit: &iops}},
		{name: "null qos", data: `null`, initial: initial, want: initial},
		{name: "nonempty bandwidth string", data: `{"bandwidth_limit":"2000000"}`, initial: initial, want: initial, wantErr: true},
		{name: "invalid iops after valid bandwidth", data: `{"bandwidth_limit":"","iops_limit":"invalid"}`, initial: initial, want: initial, wantErr: true},
		{name: "boolean", data: `{"iops_limit":true}`, wantErr: true},
		{name: "fraction", data: `{"bandwidth_limit":1.5}`, wantErr: true},
		{name: "overflow", data: `{"iops_limit":9223372036854775808}`, wantErr: true},
		{name: "malformed json", data: `{"iops_limit":`, wantErr: true},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			qos := test.initial
			err := json.Unmarshal([]byte(test.data), &qos)
			if (err != nil) != test.wantErr {
				t.Fatalf("json.Unmarshal() error = %v, wantErr %v", err, test.wantErr)
			}
			if !reflect.DeepEqual(qos, test.want) {
				t.Errorf("json.Unmarshal() = %+v, want %+v", qos, test.want)
			}
		})
	}
}

func TestVolumes(t *testing.T) {
	client, teardown := setupTestClient(t)
	t.Cleanup(func() { teardown(t) })

	t.Run("volumes_list", func(t *testing.T) {
		volumes, err := client.GetVolumes(context.Background())
		if err != nil {
			t.Fatalf("Failed to get volumes: %v", err)
		}
		if lenVolumes := len(volumes); lenVolumes > 0 {
			t.Logf("%d Volumes found", lenVolumes)
		}
	})

	t.Run("volume_create", func(t *testing.T) {
		volumePost := flashclient.VolumePost{
			Provisioned: 50 * BYTES_IN_GIB,
			QoS: &flashclient.Qos{
				BandwidthLimit: new(10 * BYTES_IN_MIB),
			},
		}

		name := NewRandomName("volume", 8)
		volume, err := client.CreateVolume(context.Background(), name, volumePost)
		if err != nil {
			t.Fatalf("Failed to create volume: %v", err)
		}
		t.Logf("Volume created successfully: name=%s, Id=%s", volume.Name, volume.Id)

		volume, err = client.GetVolumeByName(context.Background(), name)
		if err != nil {
			t.Fatalf("Failed to get volume by name: %v", err)
		} else if volume.Name != name {
			t.Fatalf("Expected volume name %s, got %s", name, volume.Name)
		}
		t.Logf("Volume retrieved successfully by name: name=%s, Id=%s", volume.Name, volume.Id)

		volume, err = client.GetVolume(context.Background(), volume.Id)
		if err != nil {
			t.Fatalf("Failed to get volume by ID: %v", err)
		} else if volume.Name != name {
			t.Fatalf("Expected volume name %s, got %s", name, volume.Name)
		}
		t.Logf("Volume retrieved successfully by ID: name=%s, Id=%s", volume.Name, volume.Id)

		err = client.DestroyVolume(context.Background(), volume.Id)
		if err != nil {
			t.Fatalf("Failed to delete volume by ID: %v", err)
		}
		t.Logf("Volume deleted successfully by ID: name=%s, Id=%s", volume.Name, volume.Id)

		err = client.EradicateVolume(context.Background(), volume.Id)
		if err != nil {
			t.Fatalf("Failed to eradicate volume by ID: %v", err)
		}
		t.Logf("Volume eradicated successfully by ID: name=%s, Id=%s", volume.Name, volume.Id)
	})

	t.Run("volume_create_invalid", func(t *testing.T) {

		cases := []struct {
			title          string
			name           string
			post           flashclient.VolumePost
			size           int64
			bandwidthLimit *int64
			iopsLimit      *int64
		}{
			{
				title: "invalid name",
				name:  "_volume",
				size:  50 * BYTES_IN_GIB,
			}, {
				title: "invalid volume size too low",
				name:  NewRandomName("volume", 8),
				size:  50 * BYTES_IN_KIB,
			}, {
				title: "invalid volume size zero",
				name:  NewRandomName("volume", 8),
				size:  0,
			}, {
				title: "invalid volume size too high",
				name:  NewRandomName("volume", 8),
				size:  4*BYTES_IN_PIB + 1,
			}, {
				title:          "invalid bandwidth limit too low",
				name:           NewRandomName("volume", 8),
				size:           50 * BYTES_IN_GIB,
				bandwidthLimit: new(int64(10 * BYTES_IN_KIB)),
			}, {
				title:          "invalid bandwidth limit too high",
				name:           NewRandomName("volume", 8),
				size:           50 * BYTES_IN_GIB,
				bandwidthLimit: new(int64(512*BYTES_IN_GIB) + 1),
			}, {
				title:     "invalid iops limit too low",
				name:      NewRandomName("volume", 8),
				size:      50 * BYTES_IN_GIB,
				iopsLimit: new(int64(10)),
			}, {
				title:     "invalid iops limit too high",
				name:      NewRandomName("volume", 8),
				size:      50 * BYTES_IN_GIB,
				iopsLimit: new(int64(100000001)),
			},
		}
		for _, c := range cases {
			t.Run(c.title, func(t *testing.T) {
				body := flashclient.VolumePost{
					Provisioned: c.size,
				}
				if c.bandwidthLimit != nil || c.iopsLimit != nil {
					body.QoS = &flashclient.Qos{
						BandwidthLimit: c.bandwidthLimit,
						IopsLimit:      c.iopsLimit,
					}
				}

				_, err := client.CreateVolume(context.Background(), c.name, body)
				if err != nil {
					// t.Logf("Expected error for invalid volume: %v", err)
					return
				} else {
					t.Fatalf("Expected error for invalid volume, but got none")
				}
			})
		}
	})

	t.Run("volume_get_not_found", func(t *testing.T) {
		_, err := client.GetVolume(context.Background(), "00000000-0000-0000-0000-000000000000")
		if err == nil {
			t.Fatalf("Expected error when getting non-existent volume, got nil")
		}
		t.Logf("Got expected error for non-existent volume ID: %v", err)
	})

	t.Run("volume_get_by_name_not_found", func(t *testing.T) {
		_, err := client.GetVolumeByName(context.Background(), "non-existent-volume-name")
		if err == nil {
			t.Fatalf("Expected error when getting non-existent volume by name, got nil")
		}
		t.Logf("Got expected error for non-existent volume name: %v", err)
	})

	t.Run("volume_update_resize", func(t *testing.T) {
		const initialSize int64 = 1048576
		const resizedSize int64 = 2097152

		name := NewRandomName("volume", 8)
		volume, err := client.CreateVolume(context.Background(), name, flashclient.VolumePost{Provisioned: initialSize})
		if err != nil {
			t.Fatalf("Failed to create volume: %v", err)
		}
		t.Cleanup(func() {
			client.DestroyVolume(context.Background(), volume.Id)
			client.EradicateVolume(context.Background(), volume.Id)
		})

		_, err = client.UpdateVolume(context.Background(), volume.Id, flashclient.VolumePatch{
			Provisioned: toPtr(resizedSize),
		})
		if err != nil {
			t.Fatalf("Failed to resize volume: %v", err)
		}

		updated, err := client.GetVolume(context.Background(), volume.Id)
		if err != nil {
			t.Fatalf("Failed to get volume after resize: %v", err)
		}
		if updated.Provisioned != resizedSize {
			t.Errorf("Expected provisioned size %d, got %d", resizedSize, updated.Provisioned)
		}
		t.Logf("Volume resized successfully: name=%s, provisioned=%d", updated.Name, updated.Provisioned)
	})

	t.Run("volume_update_qos", func(t *testing.T) {
		name := NewRandomName("volume", 8)
		volume, err := client.CreateVolume(context.Background(), name, flashclient.VolumePost{Provisioned: 20 * BYTES_IN_GIB})
		if err != nil {
			t.Fatalf("Failed to create volume: %v", err)
		}
		t.Cleanup(func() {
			client.DestroyVolume(context.Background(), volume.Id)
			client.EradicateVolume(context.Background(), volume.Id)
		})

		t.Run("bandwidth limit", func(t *testing.T) {
			const newBandwidthLimit int64 = 4 * BYTES_IN_MIB
			_, err = client.UpdateVolume(context.Background(), volume.Id, flashclient.VolumePatch{
				QoS: &flashclient.Qos{BandwidthLimit: new(newBandwidthLimit)},
			})
			if err != nil {
				t.Fatalf("Failed to update volume QoS: %v", err)
			}

			updated, err := client.GetVolume(context.Background(), volume.Id)
			if err != nil {
				t.Fatalf("Failed to get volume after QoS update: %v", err)
			}
			if updated.QoS.BandwidthLimit == nil || *updated.QoS.BandwidthLimit != newBandwidthLimit {
				t.Errorf("Expected bandwidth limit %d, got %v", newBandwidthLimit, updated.QoS.BandwidthLimit)
			}
		})

		t.Run("IOPs limit", func(t *testing.T) {
			const newIOPsLimit int64 = 10000
			_, err = client.UpdateVolume(context.Background(), volume.Id, flashclient.VolumePatch{
				QoS: &flashclient.Qos{IopsLimit: new(newIOPsLimit)},
			})
			if err != nil {
				t.Fatalf("Failed to update volume QoS: %v", err)
			}

			updated, err := client.GetVolume(context.Background(), volume.Id)
			if err != nil {
				t.Fatalf("Failed to get volume after QoS update: %v", err)
			}
			if updated.QoS.IopsLimit == nil || *updated.QoS.IopsLimit != newIOPsLimit {
				t.Errorf("Expected IOPS limit %d, got %v", newIOPsLimit, updated.QoS.IopsLimit)
			}
		})

		t.Run("remove all limits", func(t *testing.T) {
			const newIOPsLimit int64 = 10000
			_, err = client.UpdateVolume(context.Background(), volume.Id, flashclient.VolumePatch{
				QoS: &flashclient.Qos{
					IopsLimit:      new(int64(-1)),
					BandwidthLimit: new(int64(-1)),
				},
			})
			if err != nil {
				t.Fatalf("Failed to update volume QoS: %v", err)
			}

			updated, err := client.GetVolume(context.Background(), volume.Id)
			if err != nil {
				t.Fatalf("Failed to get volume after QoS update: %v", err)
			}
			if updated.QoS.IopsLimit != nil {
				t.Errorf("Expected IOPS limit to be nil, got %v", *updated.QoS.IopsLimit)
			}
			if updated.QoS.BandwidthLimit != nil {
				t.Errorf("Expected bandwidth limit to be nil, got %v", *updated.QoS.BandwidthLimit)
			}
		})
	})

	t.Run("volume_update_rename", func(t *testing.T) {
		name := NewRandomName("volume", 8)
		volume, err := client.CreateVolume(context.Background(), name, flashclient.VolumePost{Provisioned: 1048576})
		if err != nil {
			t.Fatalf("Failed to create volume: %v", err)
		}
		t.Cleanup(func() {
			client.DestroyVolume(context.Background(), volume.Id)
			client.EradicateVolume(context.Background(), volume.Id)
		})

		newName := NewRandomName("volume", 8)
		updated, err := client.UpdateVolume(context.Background(), volume.Id, flashclient.VolumePatch{Name: toPtr(newName)})
		if err != nil {
			t.Fatalf("Failed to rename volume: %v", err)
		}
		if updated.Name != newName {
			t.Errorf("Expected volume name %s, got %s", newName, updated.Name)
		}
		t.Logf("Volume renamed: %s -> %s", name, updated.Name)

		_, err = client.GetVolumeByName(context.Background(), name)
		if err == nil {
			t.Errorf("Expected error when getting volume by old name %s after rename, got nil", name)
		}
	})

	t.Run("volume_with_volume_group", func(t *testing.T) {
		name := NewRandomName("volume", 8)
		volume, err := client.CreateVolume(context.Background(), name, flashclient.VolumePost{Provisioned: 1048576})
		if err != nil {
			t.Fatalf("Failed to create volume: %v", err)
		}
		t.Cleanup(func() {
			client.DestroyVolume(context.Background(), volume.Id)
			client.EradicateVolume(context.Background(), volume.Id)
		})

		vGroupName1 := NewRandomName("volume-group-1", 8)
		volumeGroup1, err := client.CreateVolumeGroup(context.Background(), vGroupName1, flashclient.VolumeGroupPost{})
		if err != nil {
			t.Fatalf("Failed to create volume group: %v", err)
		}
		t.Cleanup(func() {
			client.DestroyVolumeGroup(context.Background(), volumeGroup1.Id)
			client.EradicateVolumeGroup(context.Background(), volumeGroup1.Id)
		})

		vGroupName2 := NewRandomName("volume-group-2", 8)
		volumeGroup2, err := client.CreateVolumeGroup(context.Background(), vGroupName2, flashclient.VolumeGroupPost{})
		if err != nil {
			t.Fatalf("Failed to create volume group: %v", err)
		}
		t.Cleanup(func() {
			client.DestroyVolumeGroup(context.Background(), volumeGroup2.Id)
			client.EradicateVolumeGroup(context.Background(), volumeGroup2.Id)
		})

		t.Run("move volume into group 1 by name", func(t *testing.T) {
			// move volume into volume group 1
			updated, err := client.UpdateVolume(context.Background(), volume.Id, flashclient.VolumePatch{VolumeGroup: &flashclient.VolumePatchVolumeGroup{Name: toPtr(vGroupName1)}})
			if err != nil {
				t.Fatalf("Failed to move volume into volume group 1: %v", err)
			}
			if updated.VolumeGroup.Name != vGroupName1 {
				t.Errorf("Expected volume group name %s, got %v", vGroupName1, updated.VolumeGroup)
			}
			t.Logf("Volume moved into volume group 1: %s -> %s", name, updated.Name)
		})

		t.Run("move volume into group 2 by ID", func(t *testing.T) {
			// move volume into volume group 2
			updated, err := client.UpdateVolume(context.Background(), volume.Id, flashclient.VolumePatch{VolumeGroup: &flashclient.VolumePatchVolumeGroup{Id: toPtr(volumeGroup2.Id)}})
			if err != nil {
				t.Fatalf("Failed to move volume into volume group 2: %v", err)
			}
			if updated.VolumeGroup.Id != volumeGroup2.Id {
				t.Errorf("Expected volume group ID %s, got %v", volumeGroup2.Id, updated.VolumeGroup)
			}
			t.Logf("Volume moved into volume group 2: %s -> %s", name, updated.Name)
		})

		t.Run("move volume out of any volume group", func(t *testing.T) {
			// move volume out of any volume group
			updated, err := client.UpdateVolume(context.Background(), volume.Id, flashclient.VolumePatch{VolumeGroup: &flashclient.VolumePatchVolumeGroup{Id: new("")}})
			if err != nil {
				t.Fatalf("Failed to move volume out of any volume group: %v", err)
			}
			if updated.VolumeGroup.Id != "" && updated.VolumeGroup.Name != "" {
				t.Errorf("Expected volume group to be nil, got %v", updated.VolumeGroup)
			}
			t.Logf("Volume moved out of any volume group: %s -> %s", name, updated.Name)
		})
	})
}
