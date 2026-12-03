package commands

import (
	stderrors "errors"
	"fmt"
	"strings"

	"github.com/basecamp/cli/output"
	"github.com/basecamp/fizzy-cli/internal/errors"
)

// batchResult is the outcome of one item of a multi-ID command.
type batchResult struct {
	ID    string `json:"id"`
	OK    bool   `json:"ok"`
	Error string `json:"error,omitempty"`
	cause error
}

// runBatch runs fn for every id, carrying on past failures, and returns
// one result per id plus an error when any of them failed.
func runBatch(ids []string, fn func(id string) error) ([]batchResult, error) {
	results := make([]batchResult, 0, len(ids))
	failed := 0

	for _, id := range ids {
		if err := fn(id); err != nil {
			failed++
			results = append(results, batchResult{ID: id, OK: false, Error: batchErrorMessage(err), cause: err})
		} else {
			results = append(results, batchResult{ID: id, OK: true})
		}
	}

	if failed > 0 {
		return results, &output.Error{
			Code:    output.CodeAPI,
			Message: fmt.Sprintf("%d of %d failed: %s", failed, len(ids), failedIDs(results)),
		}
	}
	return results, nil
}

// printBatch renders the per-item results of a multi-ID command. A single
// item keeps the command's usual output.
func printBatch(results []batchResult, single any, breadcrumbs []Breadcrumb) {
	if len(results) == 1 {
		printMutation(single, "", breadcrumbs)
		return
	}

	items := make([]any, 0, len(results))
	for _, r := range results {
		items = append(items, map[string]any{"id": r.ID, "ok": r.OK, "error": r.Error})
	}
	printList(items, batchColumns, fmt.Sprintf("%d items", len(results)), breadcrumbs)
}

// splitIDs flattens arguments that may be space- or comma-separated.
func splitIDs(args []string) ([]string, error) {
	var ids []string
	for _, arg := range args {
		for _, id := range strings.Split(arg, ",") {
			if id = strings.TrimSpace(id); id != "" {
				ids = append(ids, id)
			}
		}
	}
	if len(ids) == 0 {
		return nil, errors.NewInvalidArgsError("pass at least one ID")
	}
	return ids, nil
}

func batchErrorMessage(err error) string {
	var e *output.Error
	if stderrors.As(err, &e) {
		return e.Message
	}
	return err.Error()
}

func failedIDs(results []batchResult) string {
	var ids []string
	for _, r := range results {
		if !r.OK {
			ids = append(ids, r.ID)
		}
	}
	return strings.Join(ids, ", ")
}

// batchSingleError returns the original error of a one-item batch, so a
// single-ID call fails exactly as it did before batching existed.
func batchSingleError(results []batchResult) error {
	return results[0].cause
}
