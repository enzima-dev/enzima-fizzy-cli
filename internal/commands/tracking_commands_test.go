package commands

import (
	"testing"

	"github.com/basecamp/cli/output"
	"github.com/basecamp/fizzy-cli/internal/client"
	"github.com/basecamp/fizzy-cli/internal/errors"
)

var unprocessable = &output.Error{Code: output.CodeAPI, Message: "Validation failed", HTTPStatus: 422}

func TestEpicUpdateDates(t *testing.T) {
	t.Run("--no-target and --no-start send null", func(t *testing.T) {
		mock := setupEpicTest(t)
		epicUpdateBoard = "123"
		epicUpdateAttrs = epicAttrs{start: dateAttr{clear: true}, target: dateAttr{clear: true}}

		err := epicUpdateCmd.RunE(epicUpdateCmd, []string{"e1"})

		assertExitCode(t, err, 0)
		epic := mock.PatchCalls[0].Body.(map[string]any)["epic"].(map[string]any)
		for _, key := range []string{"start_date", "target_date"} {
			if value, present := epic[key]; !present || value != nil {
				t.Errorf("expected %s to be null, got %v (present=%v)", key, value, present)
			}
		}
	})

	t.Run("rejects --target with --no-target", func(t *testing.T) {
		mock := setupEpicTest(t)
		epicUpdateBoard = "123"
		epicUpdateAttrs = epicAttrs{target: dateAttr{value: "2026-12-20", clear: true}}

		err := epicUpdateCmd.RunE(epicUpdateCmd, []string{"e1"})

		assertExitCode(t, err, errors.ExitInvalidArgs)
		if len(mock.PatchCalls) != 0 {
			t.Errorf("expected no request, got %d", len(mock.PatchCalls))
		}
	})
}

func TestEpicUpdateMany(t *testing.T) {
	t.Run("updates every epic", func(t *testing.T) {
		mock := setupEpicTest(t)
		epicUpdateBoard = "123"
		epicUpdateAttrs = epicAttrs{status: "completed"}

		err := epicUpdateCmd.RunE(epicUpdateCmd, []string{"e1", "e2,e3"})

		assertExitCode(t, err, 0)
		if len(mock.PatchCalls) != 3 {
			t.Fatalf("expected 3 requests, got %d", len(mock.PatchCalls))
		}
		if mock.PatchCalls[2].Path != "/boards/123/epics/e3.json" {
			t.Errorf("unexpected path %q", mock.PatchCalls[2].Path)
		}
	})

	t.Run("carries on past a failure and reports it", func(t *testing.T) {
		mock := setupEpicTest(t)
		mock.OnError("/boards/123/epics/e2.json", unprocessable)
		epicUpdateBoard = "123"
		epicUpdateAttrs = epicAttrs{status: "completed"}

		err := epicUpdateCmd.RunE(epicUpdateCmd, []string{"e1", "e2", "e3"})

		assertExitCode(t, err, errors.ExitAPI)
		if len(mock.PatchCalls) != 3 {
			t.Errorf("expected all 3 epics attempted, got %d", len(mock.PatchCalls))
		}
	})

	t.Run("a single failing epic keeps its own error", func(t *testing.T) {
		mock := setupEpicTest(t)
		mock.OnError("/boards/123/epics/e1.json", unprocessable)
		epicUpdateBoard = "123"
		epicUpdateAttrs = epicAttrs{status: "completed"}

		err := epicUpdateCmd.RunE(epicUpdateCmd, []string{"e1"})

		e, ok := err.(*output.Error)
		if !ok || e.HTTPStatus != 422 {
			t.Errorf("expected the original 422 error, got %v", err)
		}
	})
}

func TestEpicAddCardMany(t *testing.T) {
	mock := setupEpicTest(t)
	epicAddCardBoard = "123"
	epicAddCardNumbers = []string{"1,2", "3"}

	err := epicAddCardCmd.RunE(epicAddCardCmd, []string{"e1"})

	assertExitCode(t, err, 0)
	if len(mock.PatchCalls) != 3 {
		t.Fatalf("expected 3 requests, got %d", len(mock.PatchCalls))
	}
	for i, number := range []string{"1", "2", "3"} {
		if mock.PatchCalls[i].Path != "/cards/"+number+".json" {
			t.Errorf("unexpected path %q", mock.PatchCalls[i].Path)
		}
	}
}

func TestEpicRemoveCardMany(t *testing.T) {
	mock := setupEpicTest(t)
	epicRemoveCardNumbers = []string{"1", "2"}

	err := epicRemoveCardCmd.RunE(epicRemoveCardCmd, []string{})

	assertExitCode(t, err, 0)
	if len(mock.PatchCalls) != 2 {
		t.Fatalf("expected 2 requests, got %d", len(mock.PatchCalls))
	}
	card := mock.PatchCalls[1].Body.(map[string]any)["card"].(map[string]any)
	if card["epic_id"] != "" {
		t.Errorf("expected epic_id cleared, got %v", card["epic_id"])
	}
}

func TestEpicBlock(t *testing.T) {
	t.Run("blocks with a reason", func(t *testing.T) {
		mock := setupEpicTest(t)
		mock.PostResponse = &client.APIResponse{StatusCode: 201, Data: map[string]any{"reason": "Aguardando CNPJ"}}
		epicBlockBoard = "123"
		epicBlockReason = "Aguardando CNPJ"

		err := epicBlockCmd.RunE(epicBlockCmd, []string{"e1"})

		assertExitCode(t, err, 0)
		if mock.PostCalls[0].Path != "/boards/123/epics/e1/blockage.json" {
			t.Errorf("unexpected path %q", mock.PostCalls[0].Path)
		}
		blockage := mock.PostCalls[0].Body.(map[string]any)["blockage"].(map[string]any)
		if blockage["reason"] != "Aguardando CNPJ" {
			t.Errorf("expected the reason, got %v", blockage["reason"])
		}
	})

	t.Run("unblocks", func(t *testing.T) {
		mock := setupEpicTest(t)
		epicUnblockBoard = "123"

		err := epicUnblockCmd.RunE(epicUnblockCmd, []string{"e1"})

		assertExitCode(t, err, 0)
		if mock.DeleteCalls[0].Path != "/boards/123/epics/e1/blockage.json" {
			t.Errorf("unexpected path %q", mock.DeleteCalls[0].Path)
		}
	})
}

func TestEpicListRejectsOtherBoards(t *testing.T) {
	mock := setupEpicTest(t)
	mock.OnGet("/boards/123/epics.json", &client.APIResponse{StatusCode: 200, Data: []any{
		map[string]any{"id": "e9", "url": "https://app.example.com/1/boards/999/epics/e9"},
	}})
	epicListBoard = "123"

	err := epicListCmd.RunE(epicListCmd, []string{})

	assertExitCode(t, err, errors.ExitAPI)
}

func TestWaveTracking(t *testing.T) {
	t.Run("--no-target sends null", func(t *testing.T) {
		mock := setupWaveTest(t)
		waveUpdateBoard = "123"
		waveUpdateAttrs = waveAttrs{target: dateAttr{clear: true}}

		err := waveUpdateCmd.RunE(waveUpdateCmd, []string{"w1"})

		assertExitCode(t, err, 0)
		wave := mock.PatchCalls[0].Body.(map[string]any)["wave"].(map[string]any)
		if value, present := wave["target_date"]; !present || value != nil {
			t.Errorf("expected target_date null, got %v", value)
		}
	})

	t.Run("accepts the done phase", func(t *testing.T) {
		mock := setupWaveTest(t)
		waveUpdateBoard = "123"
		waveUpdateAttrs = waveAttrs{phase: "done"}

		err := waveUpdateCmd.RunE(waveUpdateCmd, []string{"w1"})

		assertExitCode(t, err, 0)
		if wave := mock.PatchCalls[0].Body.(map[string]any)["wave"].(map[string]any); wave["phase"] != "done" {
			t.Errorf("expected phase done, got %v", wave["phase"])
		}
	})

	t.Run("--next goes from evolution to done", func(t *testing.T) {
		mock := setupWaveTest(t)
		mock.OnGet("/boards/123/waves/w1.json", &client.APIResponse{StatusCode: 200, Data: map[string]any{"id": "w1", "phase": "evolution"}})
		wavePhaseBoard = "123"
		wavePhaseNext = true

		err := wavePhaseCmd.RunE(wavePhaseCmd, []string{"w1"})

		assertExitCode(t, err, 0)
		if body := mock.PatchCalls[0].Body.(map[string]any); body["phase"] != "done" {
			t.Errorf("expected phase done, got %v", body["phase"])
		}
	})

	t.Run("close sets the done phase", func(t *testing.T) {
		mock := setupWaveTest(t)
		waveCloseBoard = "123"

		err := waveCloseCmd.RunE(waveCloseCmd, []string{"w1"})

		assertExitCode(t, err, 0)
		if mock.PatchCalls[0].Path != "/boards/123/waves/w1/phase.json" {
			t.Errorf("unexpected path %q", mock.PatchCalls[0].Path)
		}
		if body := mock.PatchCalls[0].Body.(map[string]any); body["phase"] != "done" {
			t.Errorf("expected phase done, got %v", body["phase"])
		}
	})

	t.Run("reopen goes back to evolution", func(t *testing.T) {
		mock := setupWaveTest(t)
		mock.PatchResponse = nil
		waveReopenBoard = "123"

		err := waveReopenCmd.RunE(waveReopenCmd, []string{"w1"})

		assertExitCode(t, err, 0)
		if body := mock.PatchCalls[0].Body.(map[string]any); body["phase"] != "evolution" {
			t.Errorf("expected phase evolution, got %v", body["phase"])
		}
	})

	t.Run("close reports a failed phase change", func(t *testing.T) {
		mock := setupWaveTest(t)
		mock.OnError("/boards/123/waves/w1/phase.json", unprocessable)
		waveCloseBoard = "123"

		err := waveCloseCmd.RunE(waveCloseCmd, []string{"w1"})

		assertExitCode(t, err, errors.ExitAPI)
	})

	t.Run("close requires auth", func(t *testing.T) {
		setupWaveTest(t)
		SetTestConfig("", "", "https://api.example.com")
		waveCloseBoard = "123"

		err := waveCloseCmd.RunE(waveCloseCmd, []string{"w1"})

		if err == nil {
			t.Error("expected an auth error")
		}
	})

	t.Run("close requires a board", func(t *testing.T) {
		setupWaveTest(t)

		err := waveCloseCmd.RunE(waveCloseCmd, []string{"w1"})

		assertExitCode(t, err, errors.ExitInvalidArgs)
	})

	t.Run("list refuses waves from another board", func(t *testing.T) {
		mock := setupWaveTest(t)
		mock.OnGet("/boards/123/waves.json", &client.APIResponse{StatusCode: 200, Data: []any{
			map[string]any{"id": "w1", "url": "https://app.example.com/1/boards/123/waves/w1"},
			map[string]any{"id": "w9", "url": "https://app.example.com/1/boards/999/waves/w9"},
		}})
		waveListBoard = "123"

		err := waveListCmd.RunE(waveListCmd, []string{})

		assertExitCode(t, err, errors.ExitAPI)
	})
}
