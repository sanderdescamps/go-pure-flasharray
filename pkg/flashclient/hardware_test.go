package flashclient_test

import (
	"context"
	"testing"
)

func TestHardware(t *testing.T) {
	client, teardown := setupTestClient(t)
	t.Cleanup(func() { teardown(t) })

	t.Run("hardware_list", func(t *testing.T) {
		hardware, err := client.GetHardware(context.Background())
		if err != nil {
			t.Fatalf("Failed to get hardware: %v", err)
		}
		if len(hardware) < 1 {
			t.Fatalf("Expected at least 1 hardware item")
		}
	})
}
