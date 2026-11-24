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
		if len(ports) < 1 {
			t.Fatalf("Expected at least 1 port")
		}
	})
}
