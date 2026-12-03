package commands

import (
	"errors"
	"reflect"
	"testing"

	"github.com/basecamp/cli/output"
)

func TestSplitIDs(t *testing.T) {
	ids, err := splitIDs([]string{"1", "2,3", " 4 , ,5"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if want := []string{"1", "2", "3", "4", "5"}; !reflect.DeepEqual(ids, want) {
		t.Errorf("expected %v, got %v", want, ids)
	}

	_, err = splitIDs([]string{" , "})
	assertUsageError(t, err)
}

func TestRunBatch(t *testing.T) {
	t.Run("runs every item and reports each one", func(t *testing.T) {
		boom := &output.Error{Code: output.CodeAPI, Message: "boom"}
		var seen []string

		results, err := runBatch([]string{"1", "2", "3"}, func(id string) error {
			seen = append(seen, id)
			if id == "2" {
				return boom
			}
			return nil
		})

		if !reflect.DeepEqual(seen, []string{"1", "2", "3"}) {
			t.Errorf("expected every id to run, got %v", seen)
		}
		if err == nil || err.Error() != "1 of 3 failed: 2" {
			t.Errorf("expected summary error, got %v", err)
		}
		if !results[0].OK || results[1].OK || !results[2].OK {
			t.Errorf("unexpected results: %+v", results)
		}
		if results[1].Error != "boom" {
			t.Errorf("expected error message boom, got %q", results[1].Error)
		}
		if batchSingleError(results[1:2]) != boom {
			t.Error("expected the original error for a single failed item")
		}
	})

	t.Run("succeeds when nothing fails", func(t *testing.T) {
		results, err := runBatch([]string{"1"}, func(string) error { return nil })

		if err != nil || len(results) != 1 || !results[0].OK {
			t.Errorf("expected one ok result, got %+v / %v", results, err)
		}
	})

	t.Run("keeps plain error messages", func(t *testing.T) {
		results, _ := runBatch([]string{"1"}, func(string) error { return errors.New("plain") })

		if results[0].Error != "plain" {
			t.Errorf("expected plain, got %q", results[0].Error)
		}
	})
}
