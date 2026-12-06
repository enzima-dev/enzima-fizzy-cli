package commands

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/basecamp/fizzy-cli/internal/errors"
	"github.com/basecamp/fizzy-sdk/go/pkg/generated"
	"github.com/spf13/cobra"
)

const (
	accountWebhooksPath = "/account/webhooks.json"
	webhookBatchesPath  = "/account/webhook_batches.json"
)

// boardSelection is the set of boards a webhook command acts on: one board,
// a comma-separated list, or every board the caller can reach.
type boardSelection struct {
	ids []string
	all bool
}

func (s boardSelection) many() bool {
	return s.all || len(s.ids) > 1
}

func selectBoards(board string, all bool) (boardSelection, error) {
	if all {
		if board != "" {
			return boardSelection{}, errors.NewInvalidArgsError("--board and --all-boards cannot be used together")
		}
		return boardSelection{all: true}, nil
	}

	if strings.Contains(board, ",") {
		ids, err := splitIDs([]string{board})
		return boardSelection{ids: ids}, err
	}

	id, err := requireBoard(board)
	return boardSelection{ids: []string{id}}, err
}

func createWebhookBatch(cmd *cobra.Command, boards boardSelection) error {
	batch := map[string]any{
		"name":               webhookCreateName,
		"url":                webhookCreateURL,
		"subscribed_actions": webhookCreateActions,
	}
	if boards.all {
		batch["all"] = true
	} else {
		batch["board_ids"] = boards.ids
	}

	resp, err := getSDK().Post(cmd.Context(), webhookBatchesPath, map[string]any{"webhook_batch": batch})
	if err != nil {
		return convertSDKError(err)
	}

	result, _ := normalizeAny(resp.Data).(map[string]any)
	rows, created, skipped := webhookBatchRows(result)

	breadcrumbs := []Breadcrumb{
		breadcrumb("webhooks", "fizzy webhook list --all-boards --url "+webhookCreateURL, "List the webhooks for this URL"),
	}
	printList(rows, webhookBatchColumns, fmt.Sprintf("%d created, %d skipped", created, skipped), breadcrumbs)
	return nil
}

func webhookBatchRows(result map[string]any) (rows []any, created, skipped int) {
	for _, item := range toSliceAny(result["created"]) {
		entry, _ := item.(map[string]any)
		webhook, _ := entry["webhook"].(map[string]any)
		rows = append(rows, map[string]any{
			"board":          webhookBoardName(entry),
			"status":         "created",
			"webhook_id":     getStringField(webhook, "id"),
			"signing_secret": getStringField(webhook, "signing_secret"),
		})
		created++
	}

	for _, item := range toSliceAny(result["skipped"]) {
		entry, _ := item.(map[string]any)
		rows = append(rows, map[string]any{
			"board":  webhookBoardName(entry),
			"status": "skipped",
			"reason": getStringField(entry, "reason"),
		})
		skipped++
	}
	return rows, created, skipped
}

func webhookBoardName(item map[string]any) string {
	board, _ := item["board"].(map[string]any)
	return getStringField(board, "name")
}

func listAccountWebhooks(cmd *cobra.Command, payloadURL string) ([]map[string]any, error) {
	path := accountWebhooksPath
	if payloadURL != "" {
		path += "?url=" + url.QueryEscape(payloadURL)
	}

	pages, err := getSDK().GetAll(cmd.Context(), path)
	if err != nil {
		return nil, convertSDKError(err)
	}

	items, _ := jsonAnySlice(pages).([]map[string]any)
	return items, nil
}

// webhooksForURL finds the webhooks posting to payloadURL across the
// account; bulk updates and deletes never run without that filter.
func webhooksForURL(cmd *cobra.Command, payloadURL string) ([]map[string]any, error) {
	if payloadURL == "" {
		return nil, errors.NewInvalidArgsError("--all-boards needs --url, so webhooks of other integrations are left alone")
	}

	webhooks, err := listAccountWebhooks(cmd, payloadURL)
	if err == nil && len(webhooks) == 0 {
		err = errors.NewInvalidArgsError("no webhooks post to " + payloadURL)
	}
	return webhooks, err
}

func eachWebhook(webhooks []map[string]any, fn func(boardID, webhookID string) error) ([]batchResult, error) {
	boardIDs := make(map[string]string, len(webhooks))
	ids := make([]string, 0, len(webhooks))
	for _, webhook := range webhooks {
		id := getStringField(webhook, "id")
		board, _ := webhook["board"].(map[string]any)
		boardIDs[id] = getStringField(board, "id")
		ids = append(ids, id)
	}

	return runBatch(ids, func(id string) error {
		return fn(boardIDs[id], id)
	})
}

func updateWebhooksForURL(cmd *cobra.Command, payloadURL string, req *generated.UpdateWebhookRequest) error {
	webhooks, err := webhooksForURL(cmd, payloadURL)
	if err != nil {
		return err
	}

	results, err := eachWebhook(webhooks, func(boardID, webhookID string) error {
		_, _, updateErr := getSDK().Webhooks().Update(cmd.Context(), boardID, webhookID, req)
		return convertSDKError(updateErr)
	})
	printWebhookBatch(results, payloadURL)
	return err
}

func deleteWebhooksForURL(cmd *cobra.Command, payloadURL string, confirmed bool) error {
	webhooks, err := webhooksForURL(cmd, payloadURL)
	if err != nil {
		return err
	}
	if !confirmed {
		return errors.NewInvalidArgsError(fmt.Sprintf("this deletes %d webhooks; pass --yes to confirm", len(webhooks)))
	}

	results, err := eachWebhook(webhooks, func(boardID, webhookID string) error {
		_, deleteErr := getSDK().Webhooks().Delete(cmd.Context(), boardID, webhookID)
		return convertSDKError(deleteErr)
	})
	printWebhookBatch(results, payloadURL)
	return err
}

func printWebhookBatch(results []batchResult, payloadURL string) {
	items := make([]any, 0, len(results))
	for _, r := range results {
		items = append(items, map[string]any{"id": r.ID, "ok": r.OK, "error": r.Error})
	}
	breadcrumbs := []Breadcrumb{
		breadcrumb("webhooks", "fizzy webhook list --all-boards --url "+payloadURL, "List the webhooks for this URL"),
	}
	printList(items, batchColumns, fmt.Sprintf("%d webhooks", len(results)), breadcrumbs)
}
