package commands

import (
	"testing"

	"github.com/basecamp/fizzy-cli/internal/client"
	"github.com/basecamp/fizzy-cli/internal/errors"
)

func setupCardTrackingTest(t *testing.T) *MockClient {
	t.Helper()
	mock := NewMockClient()
	SetTestModeWithSDK(mock)
	SetTestConfig("token", "account", "https://api.example.com")
	t.Cleanup(func() {
		resetTest()
		cardTagTag, cardTagMode = "", toggleMode{}
		cardAssignUser, cardAssignMode = "", toggleMode{}
		cardBlockReason = ""
		cardUpdateDue, cardCreateDue = dateAttr{}, dateAttr{}
		cardUpdateTitle, cardCreateBoard, cardCreateTitle = "", "", ""
	})
	return mock
}

func cardWith(fields map[string]any) *client.APIResponse {
	card := map[string]any{"id": "c1", "number": 42, "title": "Card"}
	for key, value := range fields {
		card[key] = value
	}
	return &client.APIResponse{StatusCode: 200, Data: card}
}

func TestCardCloseMany(t *testing.T) {
	t.Run("closes every card", func(t *testing.T) {
		mock := setupCardTrackingTest(t)

		err := cardCloseCmd.RunE(cardCloseCmd, []string{"1", "2,3"})

		assertExitCode(t, err, 0)
		if len(mock.PostCalls) != 3 || mock.PostCalls[2].Path != "/cards/3/closure.json" {
			t.Errorf("expected 3 closures, got %+v", mock.PostCalls)
		}
	})

	t.Run("carries on past a failure", func(t *testing.T) {
		mock := setupCardTrackingTest(t)
		mock.OnError("/cards/2/closure.json", unprocessable)

		err := cardCloseCmd.RunE(cardCloseCmd, []string{"1", "2", "3"})

		assertExitCode(t, err, errors.ExitAPI)
		if len(mock.PostCalls) != 3 {
			t.Errorf("expected all 3 attempted, got %d", len(mock.PostCalls))
		}
	})
}

func TestCardDue(t *testing.T) {
	t.Run("update --due sets due_on", func(t *testing.T) {
		mock := setupCardTrackingTest(t)
		cardUpdateDue = dateAttr{value: "2026-12-20"}

		err := cardUpdateCmd.RunE(cardUpdateCmd, []string{"42"})

		assertExitCode(t, err, 0)
		if len(mock.PatchCalls) != 1 || mock.PatchCalls[0].Path != "/cards/42.json" {
			t.Fatalf("expected one card PATCH, got %+v", mock.PatchCalls)
		}
		card := mock.PatchCalls[0].Body.(map[string]any)["card"].(map[string]any)
		if card["due_on"] != "2026-12-20" {
			t.Errorf("expected due_on, got %v", card["due_on"])
		}
	})

	t.Run("update --no-due clears due_on", func(t *testing.T) {
		mock := setupCardTrackingTest(t)
		cardUpdateDue = dateAttr{clear: true}

		err := cardUpdateCmd.RunE(cardUpdateCmd, []string{"42"})

		assertExitCode(t, err, 0)
		card := mock.PatchCalls[0].Body.(map[string]any)["card"].(map[string]any)
		if value, present := card["due_on"]; !present || value != nil {
			t.Errorf("expected due_on null, got %v", value)
		}
	})

	t.Run("update rejects a malformed --due", func(t *testing.T) {
		mock := setupCardTrackingTest(t)
		cardUpdateDue = dateAttr{value: "amanhã"}

		err := cardUpdateCmd.RunE(cardUpdateCmd, []string{"42"})

		assertExitCode(t, err, errors.ExitInvalidArgs)
		if len(mock.PatchCalls) != 0 {
			t.Errorf("expected no request, got %d", len(mock.PatchCalls))
		}
	})

	t.Run("create --due sets due_on on the new card", func(t *testing.T) {
		mock := setupCardTrackingTest(t)
		mock.PostResponse = &client.APIResponse{StatusCode: 201, Data: map[string]any{"id": "c1", "number": 42}}
		cardCreateBoard, cardCreateTitle = "123", "Com prazo"
		cardCreateDue = dateAttr{value: "2026-12-20"}

		err := cardCreateCmd.RunE(cardCreateCmd, []string{})

		assertExitCode(t, err, 0)
		card := mock.PatchCalls[0].Body.(map[string]any)["card"].(map[string]any)
		if mock.PatchCalls[0].Path != "/cards/42.json" || card["due_on"] != "2026-12-20" {
			t.Errorf("expected due_on PATCH on card 42, got %+v", mock.PatchCalls[0])
		}
	})
}

func TestCardTagMode(t *testing.T) {
	t.Run("--add toggles when the tag is missing", func(t *testing.T) {
		mock := setupCardTrackingTest(t)
		mock.OnGet("/cards/42", cardWith(map[string]any{"tags": []any{"bug"}}))
		cardTagTag, cardTagMode = "Aguarda-Resposta", toggleMode{add: true}

		err := cardTagCmd.RunE(cardTagCmd, []string{"42"})

		assertExitCode(t, err, 0)
		if len(mock.PostCalls) != 1 {
			t.Errorf("expected one toggle, got %d", len(mock.PostCalls))
		}
	})

	t.Run("--add does nothing when the tag is already there", func(t *testing.T) {
		mock := setupCardTrackingTest(t)
		mock.OnGet("/cards/42", cardWith(map[string]any{"tags": []any{"aguarda-resposta"}}))
		cardTagTag, cardTagMode = "#Aguarda-Resposta", toggleMode{add: true}

		err := cardTagCmd.RunE(cardTagCmd, []string{"42"})

		assertExitCode(t, err, 0)
		if len(mock.PostCalls) != 0 {
			t.Errorf("expected no toggle, got %d", len(mock.PostCalls))
		}
	})

	t.Run("--remove toggles only when the tag is there", func(t *testing.T) {
		mock := setupCardTrackingTest(t)
		mock.OnGet("/cards/42", cardWith(map[string]any{"tags": []any{}}))
		cardTagTag, cardTagMode = "bug", toggleMode{remove: true}

		err := cardTagCmd.RunE(cardTagCmd, []string{"42"})

		assertExitCode(t, err, 0)
		if len(mock.PostCalls) != 0 {
			t.Errorf("expected no toggle, got %d", len(mock.PostCalls))
		}
	})

	t.Run("rejects --add with --remove", func(t *testing.T) {
		setupCardTrackingTest(t)
		cardTagTag, cardTagMode = "bug", toggleMode{add: true, remove: true}

		err := cardTagCmd.RunE(cardTagCmd, []string{"42"})

		assertExitCode(t, err, errors.ExitInvalidArgs)
	})
}

func TestCardAssignMode(t *testing.T) {
	t.Run("--remove toggles when the user is assigned beyond the first five", func(t *testing.T) {
		mock := setupCardTrackingTest(t)
		mock.OnGet("/cards/42", cardWith(map[string]any{"assignees": []any{}, "assignee_ids": []any{"u1", "u7"}}))
		cardAssignUser, cardAssignMode = "u7", toggleMode{remove: true}

		err := cardAssignCmd.RunE(cardAssignCmd, []string{"42"})

		assertExitCode(t, err, 0)
		if len(mock.PostCalls) != 1 || mock.PostCalls[0].Path != "/cards/42/assignments.json" {
			t.Errorf("expected one toggle, got %+v", mock.PostCalls)
		}
	})

	t.Run("--add does nothing when the user is assigned (older servers without assignee_ids)", func(t *testing.T) {
		mock := setupCardTrackingTest(t)
		mock.OnGet("/cards/42", cardWith(map[string]any{"assignees": []any{"bogus", map[string]any{"id": "u2"}, map[string]any{"id": "u1"}}}))
		cardAssignUser, cardAssignMode = "u1", toggleMode{add: true}

		err := cardAssignCmd.RunE(cardAssignCmd, []string{"42"})

		assertExitCode(t, err, 0)
		if len(mock.PostCalls) != 0 {
			t.Errorf("expected no toggle, got %d", len(mock.PostCalls))
		}
	})

	t.Run("--add toggles when the user is not assigned (older servers without assignee_ids)", func(t *testing.T) {
		mock := setupCardTrackingTest(t)
		mock.OnGet("/cards/42", cardWith(map[string]any{"assignees": []any{map[string]any{"id": "u2"}}}))
		cardAssignUser, cardAssignMode = "u1", toggleMode{add: true}

		err := cardAssignCmd.RunE(cardAssignCmd, []string{"42"})

		assertExitCode(t, err, 0)
		if len(mock.PostCalls) != 1 {
			t.Errorf("expected one toggle, got %d", len(mock.PostCalls))
		}
	})

	t.Run("rejects --add with --remove", func(t *testing.T) {
		setupCardTrackingTest(t)
		cardAssignUser, cardAssignMode = "u1", toggleMode{add: true, remove: true}

		err := cardAssignCmd.RunE(cardAssignCmd, []string{"42"})

		assertExitCode(t, err, errors.ExitInvalidArgs)
	})
}

func TestCardBlock(t *testing.T) {
	t.Run("blocks with a reason", func(t *testing.T) {
		mock := setupCardTrackingTest(t)
		mock.PostResponse = &client.APIResponse{StatusCode: 201, Data: map[string]any{"reason": "Aguardando arquivos"}}
		cardBlockReason = "Aguardando arquivos"

		err := cardBlockCmd.RunE(cardBlockCmd, []string{"42"})

		assertExitCode(t, err, 0)
		if mock.PostCalls[0].Path != "/cards/42/blockage.json" {
			t.Errorf("unexpected path %q", mock.PostCalls[0].Path)
		}
		blockage := mock.PostCalls[0].Body.(map[string]any)["blockage"].(map[string]any)
		if blockage["reason"] != "Aguardando arquivos" {
			t.Errorf("expected the reason, got %v", blockage["reason"])
		}
	})

	t.Run("blocks without a reason", func(t *testing.T) {
		mock := setupCardTrackingTest(t)

		err := cardBlockCmd.RunE(cardBlockCmd, []string{"42"})

		assertExitCode(t, err, 0)
		if blockage := mock.PostCalls[0].Body.(map[string]any)["blockage"].(map[string]any); len(blockage) != 0 {
			t.Errorf("expected an empty blockage, got %v", blockage)
		}
	})

	t.Run("unblocks", func(t *testing.T) {
		mock := setupCardTrackingTest(t)

		err := cardUnblockCmd.RunE(cardUnblockCmd, []string{"42"})

		assertExitCode(t, err, 0)
		if mock.DeleteCalls[0].Path != "/cards/42/blockage.json" {
			t.Errorf("unexpected path %q", mock.DeleteCalls[0].Path)
		}
	})
}

func TestCardShowSummary(t *testing.T) {
	cases := []struct {
		name string
		card map[string]any
		want string
	}{
		{"titled", map[string]any{"title": "Logo"}, "Card #42: Logo"},
		{"untitled draft", map[string]any{"title": nil, "status": "drafted"}, "Card #42 (untitled draft)"},
		{"with epic", map[string]any{"title": "Logo", "epic": map[string]any{"name": "O0.E2"}}, "Card #42: Logo · Epic: O0.E2"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := cardShowSummary("42", tc.card); got != tc.want {
				t.Errorf("expected %q, got %q", tc.want, got)
			}
		})
	}

	if got := cardShowSummary("42", nil); got != "Card #42" {
		t.Errorf("expected bare summary, got %q", got)
	}
}

func TestCardShowKeepsForkFields(t *testing.T) {
	mock := setupCardTrackingTest(t)
	mock.OnGet("/cards/42", cardWith(map[string]any{
		"due_on": "2026-12-20",
		"epic":   map[string]any{"id": "e1", "name": "O0.E2"},
	}))

	err := cardShowCmd.RunE(cardShowCmd, []string{"42"})

	assertExitCode(t, err, 0)
	card, ok := lastResult.Response.Data.(map[string]any)
	if !ok {
		t.Fatalf("expected a card map, got %T", lastResult.Response.Data)
	}
	if card["due_on"] != "2026-12-20" {
		t.Errorf("expected due_on to survive, got %v", card["due_on"])
	}
	if epic, _ := card["epic"].(map[string]any); epic["name"] != "O0.E2" {
		t.Errorf("expected the epic to survive, got %v", card["epic"])
	}
}
