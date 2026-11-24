package flashclient_test

import (
	"context"
	"testing"
)

func TestDrives(t *testing.T) {
	client, teardown := setupTestClient(t)
	t.Cleanup(func() { teardown(t) })

	t.Run("drives_list", func(t *testing.T) {
		drives, err := client.GetDrives(context.Background())
		if err != nil {
			t.Fatalf("Failed to get drives: %v", err)
		}
		if len(drives) < 1 {
			t.Fatalf("Expected at least 1 drive")
		}
	})
}
