package main

import (
	"encoding/json"
	"os"
	"testing"
)

// A send that is not recorded gets sent again, so the write must be retried.
func TestRecordMessageIsRetried(t *testing.T) {
	data, err := os.ReadFile("DailyProjectNotificationWorkflow.json")
	if err != nil {
		t.Fatal(err)
	}
	var wf struct {
		States struct {
			ProcessEachProject struct {
				Iterator struct {
					States map[string]struct {
						Retry []struct{ MaxAttempts int }
					}
				}
			}
		}
	}
	if err := json.Unmarshal(data, &wf); err != nil {
		t.Fatal(err)
	}
	retry := wf.States.ProcessEachProject.Iterator.States["RecordMessage"].Retry
	if len(retry) == 0 || retry[0].MaxAttempts < 2 {
		t.Fatalf("RecordMessage retry = %+v", retry)
	}
}
