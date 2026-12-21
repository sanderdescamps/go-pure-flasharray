package flashclient_test

import (
	"reflect"
	"testing"

	"github.com/sanderdescamps/go-pure-flasharray/pkg/flashclient"
)

func TestApiVersion(t *testing.T) {
	tests := []struct {
		a, b       string
		less, same bool
		wantErr    bool
	}{
		{"v1.2", "1.3", true, false, false},
		{"1.2", "1.2.0", true, false, false},
		{"2.10", "2.9", false, false, false},
		{"v2.01", "2.1", false, true, false},
		{"1.2.invalid", "1.2", false, false, true},
		{"2.1", "invalid", false, false, true},
	}
	for _, test := range tests {
		t.Run(test.a+"_"+test.b, func(t *testing.T) {
			less, err := flashclient.VersionLessThan(test.a, test.b)
			if (err != nil) != test.wantErr || (!test.wantErr && less != test.less) {
				t.Fatalf("VersionLessThan = %v, %v", less, err)
			}
			equal, err := flashclient.VersionEqual(test.a, test.b)
			if (err != nil) != test.wantErr || (!test.wantErr && equal != test.same) {
				t.Fatalf("VersionEqual = %v, %v", equal, err)
			}
		})
	}
	versions := flashclient.ApiVersions{"2.2", "1.9", "2.10"}
	original := append(flashclient.ApiVersions(nil), versions...)
	latest, err := versions.Latest()
	if err != nil || latest != "2.10" || !reflect.DeepEqual(versions, original) {
		t.Fatalf("Latest = %q, %v; versions = %v", latest, err, versions)
	}
	if _, err := (flashclient.ApiVersions{"2.1", "invalid"}).Latest(); err == nil {
		t.Fatal("Latest accepted an invalid version")
	}
	if _, err := (flashclient.ApiVersions{}).Latest(); err == nil {
		t.Fatal("Latest accepted an empty list")
	}
}
