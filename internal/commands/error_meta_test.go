package commands

import (
	"testing"

	"github.com/basecamp/cli/output"
	fizzy "github.com/basecamp/fizzy-sdk/go/pkg/fizzy"
)

func TestErrorMeta(t *testing.T) {
	t.Run("adds status, retryability and request id", func(t *testing.T) {
		e := convertSDKError(&fizzy.Error{Code: fizzy.CodeAPI, Message: "Request failed (HTTP 406)", HTTPStatus: 406, RequestID: "req-1"}).(*output.Error)
		resp := &output.ErrorResponse{}

		errorMeta(e)(resp)

		if resp.Meta["http_status"] != 406 || resp.Meta["request_id"] != "req-1" {
			t.Errorf("unexpected meta %v", resp.Meta)
		}
		if _, present := resp.Meta["retryable"]; present {
			t.Error("expected no retryable flag on a 406")
		}
	})

	t.Run("marks retryable errors", func(t *testing.T) {
		resp := &output.ErrorResponse{Meta: map[string]any{"existing": true}}

		errorMeta(&output.Error{Code: output.CodeAPI, HTTPStatus: 503, Retryable: true})(resp)

		if resp.Meta["retryable"] != true || resp.Meta["http_status"] != 503 || resp.Meta["existing"] != true {
			t.Errorf("unexpected meta %v", resp.Meta)
		}
	})

	t.Run("leaves usage errors without meta", func(t *testing.T) {
		resp := &output.ErrorResponse{}

		errorMeta(&output.Error{Code: output.CodeUsage, Message: "bad flag"})(resp)

		if resp.Meta != nil {
			t.Errorf("expected no meta, got %v", resp.Meta)
		}
	})
}
