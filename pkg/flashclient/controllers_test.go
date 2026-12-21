package flashclient_test

import (
	"context"
	"testing"
)

func TestControllers(t *testing.T) {
	client, teardown := setupTestClient(t)
	t.Cleanup(func() { teardown(t) })

	t.Run("controller_list", func(t *testing.T) {
		controllers, err := client.GetControllers(context.Background())
		if err != nil {
			t.Fatalf("Failed to get controllers: %v", err)
		}
		t.Logf("%d controllers found", len(controllers))
	})
}
