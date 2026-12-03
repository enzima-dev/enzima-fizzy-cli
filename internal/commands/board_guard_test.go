package commands

import "testing"

func TestEnsureItemsOnBoard(t *testing.T) {
	sameBoard := []any{
		map[string]any{"id": "w1", "url": "https://app.example.com/1/boards/123/waves/w1"},
		map[string]any{"id": "w2"},
		"not a record",
	}
	if err := ensureItemsOnBoard(sameBoard, "123"); err != nil {
		t.Errorf("expected items on board 123 to pass, got %v", err)
	}

	mixed := []any{
		map[string]any{"id": "w1", "url": "https://app.example.com/1/boards/123/waves/w1"},
		map[string]any{"id": "w3", "url": "https://app.example.com/1/boards/999/waves/w3"},
	}
	if err := ensureItemsOnBoard(mixed, "123"); err == nil {
		t.Error("expected an error for a wave from board 999")
	}
}
