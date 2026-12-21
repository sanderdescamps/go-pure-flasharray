package mock_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/sanderdescamps/go-pure-flasharray/pkg/flashclient"
	"github.com/sanderdescamps/go-pure-flasharray/pkg/mock"
)

func TestVolumeRequestValidationAndProtection(t *testing.T) {
	server := mock.NewMock(nil, mock.WithDisableAuth())
	request := func(method, path, body string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		r := httptest.NewRequest(method, "/api/2.46"+path, strings.NewReader(body))
		server.Handler.ServeHTTP(w, r)
		return w
	}

	w := request(http.MethodPatch, "/volumes", `{}`)
	if w.Code != http.StatusBadRequest || !json.Valid(w.Body.Bytes()) {
		t.Fatalf("missing volume selector: status %d, body %s", w.Code, w.Body.String())
	}
	w = request(http.MethodPost, "/protection-groups?names=group", "")
	if w.Code != http.StatusOK {
		t.Fatalf("create protection group: %d %s", w.Code, w.Body.String())
	}
	w = request(http.MethodPost, "/volumes?names=volume&add_to_protection_group_names=group", `{"provisioned":1048576}`)
	if w.Code != http.StatusOK {
		t.Fatalf("create volume: %d %s", w.Code, w.Body.String())
	}
	w = request(http.MethodGet, "/protection-groups/volumes?group_names=group", "")
	var result flashclient.Results[flashclient.ProtectionGroupVolumeMember]
	if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if w.Code != http.StatusOK || len(result.Items) != 1 || result.Items[0].Member.Name != "volume" {
		t.Fatalf("protection group members: %d %+v", w.Code, result.Items)
	}
}

func TestVolumeSnapshotNameFilter(t *testing.T) {
	server := mock.NewMock(nil, mock.WithDisableAuth())
	request := func(method, path, body string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		r := httptest.NewRequest(method, "/api/2.46"+path, strings.NewReader(body))
		server.Handler.ServeHTTP(w, r)
		return w
	}
	snapshotNames := func(path string) []string {
		w := request(http.MethodGet, path, "")
		if w.Code != http.StatusOK {
			t.Fatalf("get %s: %d %s", path, w.Code, w.Body.String())
		}
		var result flashclient.Results[flashclient.VolumeSnapshot]
		if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
			t.Fatal(err)
		}
		names := []string{}
		for _, s := range result.Items {
			names = append(names, s.Name)
		}
		return names
	}

	for _, group := range []string{"pg-a", "pg-b"} {
		if w := request(http.MethodPost, "/protection-groups?names="+group, ""); w.Code != http.StatusOK {
			t.Fatalf("create protection group: %d %s", w.Code, w.Body.String())
		}
		if w := request(http.MethodPost, "/volumes?names=vol-"+group+"&add_to_protection_group_names="+group, `{"provisioned":1048576}`); w.Code != http.StatusOK {
			t.Fatalf("create volume: %d %s", w.Code, w.Body.String())
		}
		if w := request(http.MethodPost, "/protection-group-snapshots?source_names="+group, `{"suffix":"snap"}`); w.Code != http.StatusOK {
			t.Fatalf("create protection group snapshot: %d %s", w.Code, w.Body.String())
		}
	}

	if names := snapshotNames("/volume-snapshots?filter=" + url.QueryEscape("name='pg-a.snap.*'")); len(names) != 1 || names[0] != "pg-a.snap.vol-pg-a" {
		t.Fatalf("filtered volume snapshots: %v", names)
	}
	if names := snapshotNames("/volume-snapshots"); len(names) != 2 {
		t.Fatalf("unfiltered volume snapshots: %v", names)
	}
	if w := request(http.MethodGet, "/volume-snapshots?filter="+url.QueryEscape("source.name='vol-pg-a'"), ""); w.Code != http.StatusBadRequest {
		t.Fatalf("unsupported filter: %d %s", w.Code, w.Body.String())
	}
}
