package commands

import (
	"sort"
	"strings"

	"github.com/basecamp/fizzy-cli/internal/errors"
)

// parseHeaderFlags turns repeated --header "Name: value" flags into the
// object the API takes. A later flag for the same name wins.
func parseHeaderFlags(flags []string) (map[string]string, error) {
	headers := make(map[string]string, len(flags))
	for _, flag := range flags {
		name, value, found := strings.Cut(flag, ":")
		name, value = strings.TrimSpace(name), strings.TrimSpace(value)
		if !found || name == "" || value == "" {
			return nil, errors.NewInvalidArgsError(`--header must look like "Name: value", got "` + flag + `"`)
		}
		headers[name] = value
	}
	return headers, nil
}

// headerChanges reads --header and --clear-headers for an update: nil when
// neither was given, so the stored headers stay as they are.
func headerChanges(flags []string, clearAll bool) (map[string]string, error) {
	switch {
	case clearAll && len(flags) > 0:
		return nil, errors.NewInvalidArgsError("--header and --clear-headers cannot be used together")
	case clearAll:
		return map[string]string{}, nil
	case len(flags) > 0:
		return parseHeaderFlags(flags)
	default:
		return nil, nil
	}
}

// headerSummary renders the masked headers the API returns, e.g.
// "Authorization: Bearer ••••abcd", for table output.
func headerSummary(headers any) string {
	masked, _ := headers.(map[string]any)
	lines := make([]string, 0, len(masked))
	for name, value := range masked {
		lines = append(lines, name+": "+formatHeaderValue(value))
	}
	sort.Strings(lines)
	return strings.Join(lines, "; ")
}

func formatHeaderValue(value any) string {
	s, _ := value.(string)
	return s
}

func withHeaderSummaries(webhooks []map[string]any) []map[string]any {
	for _, webhook := range webhooks {
		webhook["header_list"] = headerSummary(webhook["headers"])
	}
	return webhooks
}
