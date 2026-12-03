package commands

import (
	"fmt"
	"strings"

	"github.com/basecamp/cli/output"
)

// ensureItemsOnBoard fails when a board-scoped list returns records whose
// url points at another board, instead of silently printing them.
func ensureItemsOnBoard(items any, boardID string) error {
	marker := "/boards/" + boardID + "/"

	for _, item := range toSliceAny(items) {
		record, ok := item.(map[string]any)
		if !ok {
			continue
		}
		url, _ := record["url"].(string)
		if url != "" && !strings.Contains(url, marker) {
			return &output.Error{
				Code:    output.CodeAPI,
				Message: fmt.Sprintf("asked for board %s but the server returned %v from %s", boardID, record["id"], url),
				Hint:    "Report this response; nothing was printed to avoid mixing boards",
			}
		}
	}
	return nil
}
