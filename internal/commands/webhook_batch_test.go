package commands

import (
	"testing"

	"github.com/basecamp/fizzy-cli/internal/client"
	"github.com/basecamp/fizzy-cli/internal/errors"
)

const botURL = "https://bot.example.com/hooks"

func setupWebhookBatchTest(t *testing.T) (*MockClient, *CommandResult) {
	t.Helper()
	mock := NewMockClient()
	result := SetTestModeWithSDK(mock)
	SetTestConfig("token", "account", "https://api.example.com")
	t.Cleanup(func() {
		resetTest()
		webhookCreateBoard, webhookCreateName, webhookCreateURL, webhookCreateActions, webhookCreateAllBoards = "", "", "", nil, false
		webhookListBoard, webhookListAllBoards, webhookListURL = "", false, ""
		webhookUpdateBoard, webhookUpdateName, webhookUpdateActions, webhookUpdateAllBoards, webhookUpdateURL = "", "", nil, false, ""
		webhookDeleteBoard, webhookDeleteAllBoards, webhookDeleteURL, webhookDeleteYes = "", false, "", false
	})
	return mock, result
}

func accountWebhooks() *client.APIResponse {
	return &client.APIResponse{StatusCode: 200, Data: []any{
		map[string]any{"id": "wh-1", "name": "Bot", "payload_url": botURL, "board": map[string]any{"id": "b1", "name": "Ravi"}},
		map[string]any{"id": "wh-2", "name": "Bot", "payload_url": botURL, "board": map[string]any{"id": "b2", "name": "Madan"}},
	}}
}

func TestWebhookCreateOnSeveralBoards(t *testing.T) {
	t.Run("posts one batch for a list of boards", func(t *testing.T) {
		mock, result := setupWebhookBatchTest(t)
		mock.PostResponse = &client.APIResponse{StatusCode: 201, Data: map[string]any{
			"created": []any{map[string]any{"board": map[string]any{"name": "Ravi"}, "webhook": map[string]any{"id": "wh-1", "signing_secret": "s1"}}},
			"skipped": []any{map[string]any{"board": map[string]any{"name": "Madan"}, "reason": "already_subscribed"}},
		}}
		webhookCreateBoard, webhookCreateName, webhookCreateURL = "b1,b2", "Bot", botURL
		webhookCreateActions = []string{"card_closed"}

		err := webhookCreateCmd.RunE(webhookCreateCmd, nil)

		assertExitCode(t, err, 0)
		if len(mock.PostCalls) != 1 || mock.PostCalls[0].Path != webhookBatchesPath {
			t.Fatalf("expected one POST to %s, got %+v", webhookBatchesPath, mock.PostCalls)
		}
		batch := mock.PostCalls[0].Body.(map[string]any)["webhook_batch"].(map[string]any)
		if ids := batch["board_ids"].([]any); len(ids) != 2 || ids[1] != "b2" {
			t.Errorf("unexpected board_ids %v", batch["board_ids"])
		}
		if result.Response.Summary != "1 created, 1 skipped" {
			t.Errorf("unexpected summary %q", result.Response.Summary)
		}
		rows := result.Response.Data.([]any)
		if row := rows[0].(map[string]any); row["signing_secret"] != "s1" || row["status"] != "created" {
			t.Errorf("unexpected created row %v", row)
		}
		if row := rows[1].(map[string]any); row["reason"] != "already_subscribed" || row["board"] != "Madan" {
			t.Errorf("unexpected skipped row %v", row)
		}
	})

	t.Run("--all-boards asks for every board", func(t *testing.T) {
		mock, _ := setupWebhookBatchTest(t)
		mock.PostResponse = &client.APIResponse{StatusCode: 201, Data: map[string]any{}}
		webhookCreateAllBoards, webhookCreateName, webhookCreateURL = true, "Bot", botURL

		err := webhookCreateCmd.RunE(webhookCreateCmd, nil)

		assertExitCode(t, err, 0)
		batch := mock.PostCalls[0].Body.(map[string]any)["webhook_batch"].(map[string]any)
		if batch["all"] != true || batch["board_ids"] != nil {
			t.Errorf("unexpected batch %v", batch)
		}
	})

	t.Run("--board and --all-boards are exclusive", func(t *testing.T) {
		mock, _ := setupWebhookBatchTest(t)
		webhookCreateAllBoards, webhookCreateBoard, webhookCreateName, webhookCreateURL = true, "b1", "Bot", botURL

		err := webhookCreateCmd.RunE(webhookCreateCmd, nil)

		assertExitCode(t, err, errors.ExitInvalidArgs)
		if len(mock.PostCalls) != 0 {
			t.Errorf("expected no request")
		}
	})

	t.Run("a single board keeps the board endpoint", func(t *testing.T) {
		mock, _ := setupWebhookBatchTest(t)
		webhookCreateBoard, webhookCreateName, webhookCreateURL = "b1", "Bot", botURL

		err := webhookCreateCmd.RunE(webhookCreateCmd, nil)

		assertExitCode(t, err, 0)
		if mock.PostCalls[0].Path != "/boards/b1/webhooks.json" {
			t.Errorf("unexpected path %q", mock.PostCalls[0].Path)
		}
	})

	t.Run("surfaces API errors", func(t *testing.T) {
		mock, _ := setupWebhookBatchTest(t)
		mock.OnError(webhookBatchesPath, unprocessable)
		webhookCreateAllBoards, webhookCreateName, webhookCreateURL = true, "Bot", "nope"

		err := webhookCreateCmd.RunE(webhookCreateCmd, nil)

		if err == nil {
			t.Fatal("expected an error")
		}
	})
}

func TestWebhookListAllBoards(t *testing.T) {
	t.Run("lists the account's webhooks for a URL", func(t *testing.T) {
		mock, result := setupWebhookBatchTest(t)
		mock.GetWithPaginationResponse = accountWebhooks()
		webhookListAllBoards, webhookListURL = true, botURL

		err := webhookListCmd.RunE(webhookListCmd, nil)

		assertExitCode(t, err, 0)
		if got := mock.GetWithPaginationCalls[0].Path; got != accountWebhooksPath+"?url=https%3A%2F%2Fbot.example.com%2Fhooks" {
			t.Errorf("unexpected path %q", got)
		}
		if result.Response.Summary != "2 webhooks" {
			t.Errorf("unexpected summary %q", result.Response.Summary)
		}
	})

	t.Run("surfaces API errors", func(t *testing.T) {
		mock, _ := setupWebhookBatchTest(t)
		mock.GetWithPaginationError = unprocessable
		webhookListAllBoards = true

		if err := webhookListCmd.RunE(webhookListCmd, nil); err == nil {
			t.Fatal("expected an error")
		}
	})
}

func TestWebhookUpdateAllBoards(t *testing.T) {
	t.Run("updates every webhook for the URL", func(t *testing.T) {
		mock, result := setupWebhookBatchTest(t)
		mock.GetWithPaginationResponse = accountWebhooks()
		webhookUpdateAllBoards, webhookUpdateURL = true, botURL
		webhookUpdateActions = []string{"card_closed"}

		err := webhookUpdateCmd.RunE(webhookUpdateCmd, nil)

		assertExitCode(t, err, 0)
		if len(mock.PatchCalls) != 2 || mock.PatchCalls[1].Path != "/boards/b2/webhooks/wh-2" {
			t.Fatalf("unexpected patches %+v", mock.PatchCalls)
		}
		if result.Response.Summary != "2 webhooks" {
			t.Errorf("unexpected summary %q", result.Response.Summary)
		}
	})

	t.Run("carries on past a failure", func(t *testing.T) {
		mock, _ := setupWebhookBatchTest(t)
		mock.GetWithPaginationResponse = accountWebhooks()
		mock.OnError("/boards/b1/webhooks/wh-1", unprocessable)
		webhookUpdateAllBoards, webhookUpdateURL, webhookUpdateName = true, botURL, "Renamed"

		err := webhookUpdateCmd.RunE(webhookUpdateCmd, nil)

		if err == nil {
			t.Fatal("expected an error")
		}
		if len(mock.PatchCalls) != 2 {
			t.Errorf("expected both webhooks to be tried, got %d", len(mock.PatchCalls))
		}
	})

	t.Run("needs --url", func(t *testing.T) {
		mock, _ := setupWebhookBatchTest(t)
		webhookUpdateAllBoards = true

		err := webhookUpdateCmd.RunE(webhookUpdateCmd, nil)

		assertExitCode(t, err, errors.ExitInvalidArgs)
		if len(mock.GetWithPaginationCalls) != 0 {
			t.Errorf("expected no request")
		}
	})

	t.Run("fails when nothing posts to the URL", func(t *testing.T) {
		mock, _ := setupWebhookBatchTest(t)
		mock.GetWithPaginationResponse = &client.APIResponse{StatusCode: 200, Data: []any{}}
		webhookUpdateAllBoards, webhookUpdateURL = true, botURL

		err := webhookUpdateCmd.RunE(webhookUpdateCmd, nil)

		assertExitCode(t, err, errors.ExitInvalidArgs)
	})

	t.Run("needs an ID without --all-boards", func(t *testing.T) {
		setupWebhookBatchTest(t)

		err := webhookUpdateCmd.RunE(webhookUpdateCmd, nil)

		assertExitCode(t, err, errors.ExitInvalidArgs)
	})
}

func TestWebhookDeleteAllBoards(t *testing.T) {
	t.Run("deletes every webhook for the URL", func(t *testing.T) {
		mock, _ := setupWebhookBatchTest(t)
		mock.GetWithPaginationResponse = accountWebhooks()
		webhookDeleteAllBoards, webhookDeleteURL, webhookDeleteYes = true, botURL, true

		err := webhookDeleteCmd.RunE(webhookDeleteCmd, nil)

		assertExitCode(t, err, 0)
		if len(mock.DeleteCalls) != 2 || mock.DeleteCalls[0].Path != "/boards/b1/webhooks/wh-1" {
			t.Fatalf("unexpected deletes %+v", mock.DeleteCalls)
		}
	})

	t.Run("asks for --yes", func(t *testing.T) {
		mock, _ := setupWebhookBatchTest(t)
		mock.GetWithPaginationResponse = accountWebhooks()
		webhookDeleteAllBoards, webhookDeleteURL = true, botURL

		err := webhookDeleteCmd.RunE(webhookDeleteCmd, nil)

		assertExitCode(t, err, errors.ExitInvalidArgs)
		if len(mock.DeleteCalls) != 0 {
			t.Errorf("expected nothing deleted")
		}
	})

	t.Run("needs --url", func(t *testing.T) {
		setupWebhookBatchTest(t)
		webhookDeleteAllBoards, webhookDeleteYes = true, true

		err := webhookDeleteCmd.RunE(webhookDeleteCmd, nil)

		assertExitCode(t, err, errors.ExitInvalidArgs)
	})

	t.Run("needs an ID without --all-boards", func(t *testing.T) {
		setupWebhookBatchTest(t)

		err := webhookDeleteCmd.RunE(webhookDeleteCmd, nil)

		assertExitCode(t, err, errors.ExitInvalidArgs)
	})
}
