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
		webhookCreateBoard, webhookCreateName, webhookCreateURL, webhookCreateActions, webhookCreateAllBoards, webhookCreateHeaders = "", "", "", nil, false, nil
		webhookListBoard, webhookListAllBoards, webhookListURL = "", false, ""
		webhookUpdateBoard, webhookUpdateName, webhookUpdateActions, webhookUpdateAllBoards, webhookUpdateURL = "", "", nil, false, ""
		webhookUpdateHeaders, webhookUpdateClearHeaders = nil, false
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
	t.Run("updates every webhook for the URL in one request", func(t *testing.T) {
		mock, result := setupWebhookBatchTest(t)
		mock.PatchResponse = &client.APIResponse{StatusCode: 200, Data: []any{
			map[string]any{"id": "wh-1", "headers": map[string]any{"Authorization": "Bearer ••••1234"}},
			map[string]any{"id": "wh-2", "headers": map[string]any{"Authorization": "Bearer ••••1234"}},
		}}
		webhookUpdateAllBoards, webhookUpdateURL = true, botURL
		webhookUpdateActions = []string{"card_closed"}
		webhookUpdateHeaders = []string{"Authorization: Bearer abcdefgh1234"}

		err := webhookUpdateCmd.RunE(webhookUpdateCmd, nil)

		assertExitCode(t, err, 0)
		if len(mock.PatchCalls) != 1 || mock.PatchCalls[0].Path != webhookBatchesPath {
			t.Fatalf("unexpected patches %+v", mock.PatchCalls)
		}
		batch := mock.PatchCalls[0].Body.(map[string]any)["webhook_batch"].(map[string]any)
		if batch["url"] != botURL || batch["headers"].(map[string]any)["Authorization"] != "Bearer abcdefgh1234" {
			t.Errorf("unexpected batch %v", batch)
		}
		if _, sent := batch["name"]; sent {
			t.Errorf("expected name to be left out, got %v", batch)
		}
		if result.Response.Summary != "2 webhooks updated" {
			t.Errorf("unexpected summary %q", result.Response.Summary)
		}
		row := result.Response.Data.([]any)[0].(map[string]any)
		if row["header_list"] != "Authorization: Bearer ••••1234" {
			t.Errorf("unexpected header_list %v", row["header_list"])
		}
	})

	t.Run("--clear-headers sends an empty object", func(t *testing.T) {
		mock, _ := setupWebhookBatchTest(t)
		mock.PatchResponse = &client.APIResponse{StatusCode: 200, Data: []any{}}
		webhookUpdateAllBoards, webhookUpdateURL, webhookUpdateClearHeaders = true, botURL, true

		err := webhookUpdateCmd.RunE(webhookUpdateCmd, nil)

		assertExitCode(t, err, 0)
		batch := mock.PatchCalls[0].Body.(map[string]any)["webhook_batch"].(map[string]any)
		if headers, ok := batch["headers"].(map[string]any); !ok || len(headers) != 0 {
			t.Errorf("expected empty headers, got %v", batch["headers"])
		}
	})

	t.Run("surfaces API errors", func(t *testing.T) {
		mock, _ := setupWebhookBatchTest(t)
		mock.OnError(webhookBatchesPath, unprocessable)
		webhookUpdateAllBoards, webhookUpdateURL, webhookUpdateName = true, botURL, "Renamed"

		if err := webhookUpdateCmd.RunE(webhookUpdateCmd, nil); err == nil {
			t.Fatal("expected an error")
		}
	})

	t.Run("needs --url", func(t *testing.T) {
		mock, _ := setupWebhookBatchTest(t)
		webhookUpdateAllBoards = true

		err := webhookUpdateCmd.RunE(webhookUpdateCmd, nil)

		assertExitCode(t, err, errors.ExitInvalidArgs)
		if len(mock.PatchCalls) != 0 {
			t.Errorf("expected no request")
		}
	})

	t.Run("--header and --clear-headers are exclusive", func(t *testing.T) {
		mock, _ := setupWebhookBatchTest(t)
		webhookUpdateAllBoards, webhookUpdateURL, webhookUpdateClearHeaders = true, botURL, true
		webhookUpdateHeaders = []string{"Authorization: Bearer x"}

		err := webhookUpdateCmd.RunE(webhookUpdateCmd, nil)

		assertExitCode(t, err, errors.ExitInvalidArgs)
		if len(mock.PatchCalls) != 0 {
			t.Errorf("expected no request")
		}
	})

	t.Run("needs an ID without --all-boards", func(t *testing.T) {
		setupWebhookBatchTest(t)

		err := webhookUpdateCmd.RunE(webhookUpdateCmd, nil)

		assertExitCode(t, err, errors.ExitInvalidArgs)
	})
}

func TestWebhookHeaders(t *testing.T) {
	t.Run("create on one board sends the headers", func(t *testing.T) {
		mock, _ := setupWebhookBatchTest(t)
		mock.PostResponse = &client.APIResponse{StatusCode: 201, Data: map[string]any{"id": "wh-1", "headers": map[string]any{"Authorization": "Bearer ••••1234"}}}
		webhookCreateBoard, webhookCreateName, webhookCreateURL = "b1", "Bot", botURL
		webhookCreateHeaders = []string{"Authorization: Bearer abcdefgh1234", "X-Team: ops, infra"}

		err := webhookCreateCmd.RunE(webhookCreateCmd, nil)

		assertExitCode(t, err, 0)
		if mock.PostCalls[0].Path != "/boards/b1/webhooks.json" {
			t.Fatalf("unexpected path %q", mock.PostCalls[0].Path)
		}
		headers := mock.PostCalls[0].Body.(map[string]any)["webhook"].(map[string]any)["headers"].(map[string]any)
		if headers["Authorization"] != "Bearer abcdefgh1234" || headers["X-Team"] != "ops, infra" {
			t.Errorf("unexpected headers %v", headers)
		}
	})

	t.Run("create on every board sends the headers and shows them masked", func(t *testing.T) {
		mock, result := setupWebhookBatchTest(t)
		mock.PostResponse = &client.APIResponse{StatusCode: 201, Data: map[string]any{
			"created": []any{map[string]any{"board": map[string]any{"name": "Ravi"}, "webhook": map[string]any{"id": "wh-1", "headers": map[string]any{"Authorization": "Bearer ••••1234"}}}},
		}}
		webhookCreateAllBoards, webhookCreateName, webhookCreateURL = true, "Bot", botURL
		webhookCreateHeaders = []string{"Authorization: Bearer abcdefgh1234"}

		err := webhookCreateCmd.RunE(webhookCreateCmd, nil)

		assertExitCode(t, err, 0)
		batch := mock.PostCalls[0].Body.(map[string]any)["webhook_batch"].(map[string]any)
		if batch["headers"].(map[string]any)["Authorization"] != "Bearer abcdefgh1234" {
			t.Errorf("unexpected batch %v", batch)
		}
		row := result.Response.Data.([]any)[0].(map[string]any)
		if row["headers"] != "Authorization: Bearer ••••1234" {
			t.Errorf("unexpected headers column %v", row["headers"])
		}
	})

	t.Run("rejects a malformed --header", func(t *testing.T) {
		mock, _ := setupWebhookBatchTest(t)
		webhookCreateBoard, webhookCreateName, webhookCreateURL = "b1", "Bot", botURL
		webhookCreateHeaders = []string{"Authorization Bearer x"}

		err := webhookCreateCmd.RunE(webhookCreateCmd, nil)

		assertExitCode(t, err, errors.ExitInvalidArgs)
		if len(mock.PostCalls) != 0 {
			t.Errorf("expected no request")
		}
	})

	t.Run("update on one board sends the headers", func(t *testing.T) {
		mock, _ := setupWebhookBatchTest(t)
		mock.PatchResponse = &client.APIResponse{StatusCode: 200, Data: map[string]any{"id": "wh-1"}}
		webhookUpdateBoard, webhookUpdateName = "b1", "Bot"
		webhookUpdateHeaders = []string{"Authorization: Bearer abcdefgh1234"}

		err := webhookUpdateCmd.RunE(webhookUpdateCmd, []string{"wh-1"})

		assertExitCode(t, err, 0)
		if mock.PatchCalls[0].Path != "/boards/b1/webhooks/wh-1.json" {
			t.Fatalf("unexpected path %q", mock.PatchCalls[0].Path)
		}
		webhook := mock.PatchCalls[0].Body.(map[string]any)["webhook"].(map[string]any)
		if webhook["name"] != "Bot" || webhook["headers"].(map[string]any)["Authorization"] != "Bearer abcdefgh1234" {
			t.Errorf("unexpected body %v", webhook)
		}
	})

	t.Run("update on one board surfaces API errors", func(t *testing.T) {
		mock, _ := setupWebhookBatchTest(t)
		mock.OnError("/boards/b1/webhooks/wh-1.json", unprocessable)
		webhookUpdateBoard, webhookUpdateClearHeaders = "b1", true

		if err := webhookUpdateCmd.RunE(webhookUpdateCmd, []string{"wh-1"}); err == nil {
			t.Fatal("expected an error")
		}
	})

	t.Run("create on one board surfaces API errors", func(t *testing.T) {
		mock, _ := setupWebhookBatchTest(t)
		mock.OnError("/boards/b1/webhooks.json", unprocessable)
		webhookCreateBoard, webhookCreateName, webhookCreateURL = "b1", "Bot", botURL
		webhookCreateHeaders = []string{"Host: x"}

		if err := webhookCreateCmd.RunE(webhookCreateCmd, nil); err == nil {
			t.Fatal("expected an error")
		}
	})

	t.Run("create on one board without headers surfaces API errors", func(t *testing.T) {
		mock, _ := setupWebhookBatchTest(t)
		mock.PostError = unprocessable
		webhookCreateBoard, webhookCreateName, webhookCreateURL = "b1", "Bot", botURL

		if err := webhookCreateCmd.RunE(webhookCreateCmd, nil); err == nil {
			t.Fatal("expected an error")
		}
	})

	t.Run("list shows the masked headers", func(t *testing.T) {
		mock, result := setupWebhookBatchTest(t)
		mock.GetWithPaginationResponse = &client.APIResponse{StatusCode: 200, Data: []any{
			map[string]any{"id": "wh-1", "headers": map[string]any{"X-B": "••••", "Authorization": "Bearer ••••1234"}},
		}}
		webhookListAllBoards = true

		err := webhookListCmd.RunE(webhookListCmd, nil)

		assertExitCode(t, err, 0)
		row := result.Response.Data.([]any)[0].(map[string]any)
		if row["header_list"] != "Authorization: Bearer ••••1234; X-B: ••••" {
			t.Errorf("unexpected header_list %v", row["header_list"])
		}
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

	t.Run("fails when nothing posts to the URL", func(t *testing.T) {
		mock, _ := setupWebhookBatchTest(t)
		mock.GetWithPaginationResponse = &client.APIResponse{StatusCode: 200, Data: []any{}}
		webhookDeleteAllBoards, webhookDeleteURL, webhookDeleteYes = true, botURL, true

		err := webhookDeleteCmd.RunE(webhookDeleteCmd, nil)

		assertExitCode(t, err, errors.ExitInvalidArgs)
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
