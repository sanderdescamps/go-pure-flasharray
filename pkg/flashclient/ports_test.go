package flashclient_test

import (
	"context"
	"testing"
)

func TestPorts(t *testing.T) {
	client, teardown := setupTestClient(t)
	t.Cleanup(func() { teardown(t) })

	t.Run("ports_list", func(t *testing.T) {
		ports, err := client.GetPorts(context.Background())
		if err != nil {
			t.Fatalf("Failed to get ports: %v", err)
		}
		t.Logf("%d ports found", len(ports))
	})
}
