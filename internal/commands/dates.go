package commands

import (
	"fmt"
	"time"

	"github.com/basecamp/fizzy-cli/internal/errors"
	"github.com/spf13/cobra"
)

// dateAttr is a date flag paired with its --no-<flag> counterpart, which
// sends null so the server clears the date.
type dateAttr struct {
	value string
	clear bool
}

// apply writes the date (or null) under key when either flag was given.
func (d dateAttr) apply(body map[string]any, key, flag string) error {
	if d.value != "" && d.clear {
		return errors.NewInvalidArgsError(fmt.Sprintf("--%s and --no-%s are mutually exclusive", flag, flag))
	}
	if d.value != "" {
		if _, err := time.Parse(time.DateOnly, d.value); err != nil {
			return errors.NewInvalidArgsError(fmt.Sprintf("--%s must be a date as YYYY-MM-DD (got %q)", flag, d.value))
		}
		body[key] = d.value
	} else if d.clear {
		body[key] = nil
	}
	return nil
}

func addDateFlags(cmd *cobra.Command, attr *dateAttr, flag, usage string) {
	cmd.Flags().StringVar(&attr.value, flag, "", usage)
	cmd.Flags().BoolVar(&attr.clear, "no-"+flag, false, "Clear the "+flag+" date")
}
