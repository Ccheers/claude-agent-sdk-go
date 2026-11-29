package parser

import (
	"testing"

	"github.com/severity1/claude-agent-sdk-go/internal/shared"
)

// TestResultMessageOriginAndAPIErrorStatus checks origin (a turn no user
// message started) and api_error_status, in the shape CLI 2.1.332 writes.
func TestResultMessageOriginAndAPIErrorStatus(t *testing.T) {
	line := `{"type":"result","subtype":"success","is_error":false,"duration_ms":16,"duration_api_ms":31,` +
		`"num_turns":1,"result":"ok","session_id":"s1",` +
		`"origin":{"kind":"task-notification","producer":"session-task","runId":"0mx1wa4ef-77c7ae59"}}`
	rm := parseOneLine[*shared.ResultMessage](t, line)
	if rm.Origin == nil || rm.Origin.Kind != "task-notification" || rm.Origin.Producer != "session-task" || rm.Origin.RunID != "0mx1wa4ef-77c7ae59" {
		t.Fatalf("Origin = %#v", rm.Origin)
	}
	if rm.APIErrorStatus != nil {
		t.Fatalf("APIErrorStatus = %v, want nil when absent", *rm.APIErrorStatus)
	}

	line = `{"type":"result","subtype":"success","is_error":true,"duration_ms":16,"duration_api_ms":31,` +
		`"num_turns":1,"result":"API Error: 402 quota exhausted","session_id":"s1","api_error_status":402,"user_message_uuids":["u1"]}`
	rm = parseOneLine[*shared.ResultMessage](t, line)
	if rm.Origin != nil {
		t.Fatalf("Origin = %#v, want nil for a user turn", rm.Origin)
	}
	if rm.APIErrorStatus == nil || *rm.APIErrorStatus != 402 {
		t.Fatalf("APIErrorStatus = %v, want 402", rm.APIErrorStatus)
	}

	line = `{"type":"result","subtype":"success","is_error":false,"duration_ms":1,"duration_api_ms":1,` +
		`"num_turns":1,"session_id":"s1","api_error_status":null}`
	if rm = parseOneLine[*shared.ResultMessage](t, line); rm.APIErrorStatus != nil {
		t.Fatalf("APIErrorStatus = %v, want nil for null", *rm.APIErrorStatus)
	}
}
