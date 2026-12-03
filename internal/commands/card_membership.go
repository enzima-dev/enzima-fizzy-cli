package commands

import (
	"slices"
	"strings"

	"github.com/basecamp/fizzy-cli/internal/errors"
	"github.com/spf13/cobra"
)

// The server only exposes toggle endpoints for tags and assignments. With
// --add / --remove the CLI reads the card first and toggles only when the
// card is not already in the wanted state, which makes reruns harmless.

type toggleMode struct {
	add, remove bool
}

func (m toggleMode) validate() error {
	if m.add && m.remove {
		return errors.NewInvalidArgsError("--add and --remove are mutually exclusive")
	}
	return nil
}

func (m toggleMode) explicit() bool {
	return m.add || m.remove
}

// action is "added", "removed" or "unchanged" for an explicit mode, given
// whether the card had the tag/assignee before.
func (m toggleMode) action(present bool) string {
	switch {
	case m.add && !present:
		return "added"
	case m.remove && present:
		return "removed"
	default:
		return "unchanged"
	}
}

func addToggleModeFlags(cmd *cobra.Command, mode *toggleMode, noun string) {
	cmd.Flags().BoolVar(&mode.add, "add", false, "Only add the "+noun+" (no-op if already there)")
	cmd.Flags().BoolVar(&mode.remove, "remove", false, "Only remove the "+noun+" (no-op if not there)")
}

// fetchCard reads the raw card JSON; the SDK's typed card drops fork-only
// fields (epic, card_type, due_on, blocked, assignee_ids).
func fetchCard(cmd *cobra.Command, cardNumber string) (map[string]any, error) {
	resp, err := getSDK().Get(cmd.Context(), "/cards/"+cardNumber)
	if err != nil {
		return nil, convertSDKError(err)
	}
	card, _ := normalizeAny(resp.Data).(map[string]any)
	return card, nil
}

func cardHasTag(card map[string]any, tag string) bool {
	return slices.Contains(stringsIn(card["tags"]), strings.ToLower(strings.TrimPrefix(tag, "#")))
}

func cardHasAssignee(card map[string]any, userID string) bool {
	if ids, ok := card["assignee_ids"]; ok {
		return slices.Contains(stringsIn(ids), userID)
	}

	for _, assignee := range toSliceAny(card["assignees"]) {
		if user, ok := assignee.(map[string]any); ok && user["id"] == userID {
			return true
		}
	}
	return false
}

func stringsIn(v any) []string {
	var out []string
	for _, item := range toSliceAny(v) {
		if s, ok := item.(string); ok {
			out = append(out, s)
		}
	}
	return out
}
