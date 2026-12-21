package flashclient

import (
	"encoding/json"
	"testing"
)

func TestClearableInt64JSON(t *testing.T) {
	for _, tt := range []struct {
		value ClearableInt64
		json  string
	}{
		{-10, `""`}, {-1, `""`}, {0, `0`}, {18000000, `18000000`},
	} {
		data, err := json.Marshal(tt.value)
		if err != nil || string(data) != tt.json {
			t.Errorf("Marshal(%d) = %s, %v; want %s", tt.value, data, err, tt.json)
		}
		var decoded ClearableInt64
		if err := json.Unmarshal([]byte(tt.json), &decoded); err != nil {
			t.Fatal(err)
		}
		want := tt.value
		if want < 0 {
			want = -1
		}
		if decoded != want {
			t.Errorf("Unmarshal(%s) = %d, want %d", tt.json, decoded, want)
		}
	}
	for _, input := range []string{`"1"`, `1.5`, `true`, `null`, `9223372036854775808`} {
		value := ClearableInt64(42)
		if err := json.Unmarshal([]byte(input), &value); err == nil || value != 42 {
			t.Errorf("Unmarshal(%s) = %d, %v", input, value, err)
		}
	}
}

func TestProtectionGroupScheduleJSON(t *testing.T) {
	var pg ProtectionGroup
	err := json.Unmarshal([]byte(`{"replication_schedule":{"blackout":{"start":18000000,"end":""}}}`), &pg)
	if err != nil {
		t.Fatal(err)
	}
	blackout := pg.ReplicationSchedule.Blackout
	if blackout == nil || blackout.Start == nil || *blackout.Start != 18000000 || blackout.End == nil || *blackout.End != -1 {
		t.Fatalf("unexpected blackout: %+v", blackout)
	}
	patch := ProtectionGroupPatchBody{
		ReplicationSchedule: &ReplicationSchedule{Blackout: &TimeWindow{Start: new(ClearableInt64(-2)), End: new(ClearableInt64(0))}},
		SnapshotSchedule:    &SnapshotSchedule{Enabled: new(false)},
	}
	data, err := json.Marshal(patch)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"replication_schedule":{"blackout":{"start":"","end":0}},"snapshot_schedule":{"enabled":false}}`
	if string(data) != want {
		t.Fatalf("patch = %s, want %s", data, want)
	}
	patch.ReplicationSchedule.Blackout = &TimeWindow{Clear: true}
	data, err = json.Marshal(patch)
	if err != nil || string(data) != `{"replication_schedule":{"blackout":""},"snapshot_schedule":{"enabled":false}}` {
		t.Fatalf("clear window patch = %s, %v", data, err)
	}
	if err := json.Unmarshal([]byte(`{"replication_schedule":{"blackout":""}}`), &pg); err != nil || !pg.ReplicationSchedule.Blackout.Clear {
		t.Fatalf("clear window decode = %+v, %v", pg.ReplicationSchedule, err)
	}
	patch.ReplicationSchedule.Blackout.Start = new(ClearableInt64(0))
	if _, err := json.Marshal(patch); err == nil {
		t.Fatal("accepted start on a cleared window")
	}
}
