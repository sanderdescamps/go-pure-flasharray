package flashclient_test

import (
	"context"
	"testing"
)

func TestAlerts(t *testing.T) {
	client, teardown := setupTestClient(t)
	t.Cleanup(func() { teardown(t) })

	t.Run("alerts_list", func(t *testing.T) {
		alerts, err := client.GetAlerts(context.Background())
		if err != nil {
			t.Fatalf("Failed to get alerts: %v", err)
		}
		if len(alerts) < 1 {
			t.Fatalf("Expected at least 1 alert")
		}
	})
}
