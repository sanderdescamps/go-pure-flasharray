package flashclient_test

import (
	"context"
	"testing"
)

func TestArrays(t *testing.T) {
	client, teardown := setupTestClient(t)
	t.Cleanup(func() { teardown(t) })

	t.Run("arrays_list", func(t *testing.T) {
		al, err := client.GetArrays(context.Background())
		if err != nil {
			t.Fatalf("Failed to get arrays: %v", err)
		}
		t.Logf("%d arrays found", len(al))
	})
}
