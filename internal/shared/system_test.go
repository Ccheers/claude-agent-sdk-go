package shared

import (
	"encoding/json"
	"reflect"
	"testing"
)

// systemMessageFromJSON builds the *SystemMessage the parser returns for a
// line the CLI writes.
func systemMessageFromJSON(t *testing.T, line string) *SystemMessage {
	t.Helper()
	var data map[string]any
	if err := json.Unmarshal([]byte(line), &data); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	subtype, _ := data["subtype"].(string)
	return &SystemMessage{Subtype: subtype, Data: data}
}

func TestAsCompactBoundary(t *testing.T) {
	sys := systemMessageFromJSON(t, `{"type":"system","subtype":"compact_boundary",
		"compact_metadata":{"trigger":"manual","pre_tokens":45837,"post_tokens":1509,"duration_ms":8123,
			"preserved_segment":{"head_uuid":"h","anchor_uuid":"a","tail_uuid":"t"}},
		"uuid":"u-1","session_id":"s-1"}`)

	msg, ok := sys.AsCompactBoundary()
	if !ok {
		t.Fatal("AsCompactBoundary() ok = false")
	}
	if msg.Trigger != CompactTriggerManual || msg.PreTokens != 45837 || msg.UUID != "u-1" || msg.SessionID != "s-1" {
		t.Errorf("got trigger=%q pre=%d uuid=%q session=%q", msg.Trigger, msg.PreTokens, msg.UUID, msg.SessionID)
	}
	if msg.PostTokens == nil || *msg.PostTokens != 1509 {
		t.Errorf("PostTokens = %v, want 1509", msg.PostTokens)
	}
	if msg.DurationMs == nil || *msg.DurationMs != 8123 {
		t.Errorf("DurationMs = %v, want 8123", msg.DurationMs)
	}
	// A field without a typed form stays reachable through the raw payload.
	meta, _ := msg.Data["compact_metadata"].(map[string]any)
	if _, ok := meta["preserved_segment"].(map[string]any); !ok {
		t.Errorf("raw payload lost preserved_segment: %v", msg.Data)
	}

	auto := systemMessageFromJSON(t, `{"type":"system","subtype":"compact_boundary",
		"compact_metadata":{"trigger":"auto","pre_tokens":170000},"uuid":"u-2","session_id":"s-1"}`)
	msg, ok = auto.AsCompactBoundary()
	if !ok || msg.Trigger != CompactTriggerAuto || msg.PostTokens != nil || msg.DurationMs != nil {
		t.Errorf("auto boundary = %+v, ok %v; want trigger auto and no optional fields", msg, ok)
	}
}

func TestAsStatus(t *testing.T) {
	compacting := systemMessageFromJSON(t,
		`{"type":"system","subtype":"status","status":"compacting","uuid":"u-1","session_id":"s-1"}`)
	msg, ok := compacting.AsStatus()
	if !ok {
		t.Fatal("AsStatus() ok = false")
	}
	if msg.Status != SessionStatusCompacting || msg.CompactResult != "" || msg.UUID != "u-1" || msg.SessionID != "s-1" {
		t.Errorf("compacting status = %+v", msg)
	}

	// The CLI writes status null when the activity ends.
	done := systemMessageFromJSON(t, `{"type":"system","subtype":"status","status":null,
		"compact_result":"success","permissionMode":"acceptEdits","uuid":"u-2","session_id":"s-1"}`)
	msg, ok = done.AsStatus()
	if !ok {
		t.Fatal("AsStatus() ok = false for a null status")
	}
	if msg.Status != SessionStatusNone || msg.CompactResult != CompactResultSuccess {
		t.Errorf("status = %q, compact result = %q; want none and success", msg.Status, msg.CompactResult)
	}
	if msg.PermissionMode == nil || *msg.PermissionMode != "acceptEdits" {
		t.Errorf("PermissionMode = %v, want acceptEdits", msg.PermissionMode)
	}

	failed := systemMessageFromJSON(t, `{"type":"system","subtype":"status","status":null,
		"compact_result":"failed","compact_error":"Not enough messages to compact.","uuid":"u-3","session_id":"s-1"}`)
	msg, _ = failed.AsStatus()
	if msg.CompactResult != CompactResultFailed || msg.CompactError == nil ||
		*msg.CompactError != "Not enough messages to compact." {
		t.Errorf("failed compaction = %+v", msg)
	}
}

func TestAsBackgroundTasksChanged(t *testing.T) {
	sys := systemMessageFromJSON(t, `{"type":"system","subtype":"background_tasks_changed","tasks":[
		{"task_id":"b1","task_type":"local_bash","description":"sleep 8"},
		{"task_id":"a1","task_type":"local_agent","description":"explore","ambient":true}],
		"uuid":"u-1","session_id":"s-1"}`)
	msg, ok := sys.AsBackgroundTasksChanged()
	if !ok {
		t.Fatal("AsBackgroundTasksChanged() ok = false")
	}
	want := []BackgroundTask{
		{TaskID: "b1", TaskType: "local_bash", Description: "sleep 8"},
		{TaskID: "a1", TaskType: "local_agent", Description: "explore", Ambient: true},
	}
	if !reflect.DeepEqual(msg.Tasks, want) {
		t.Errorf("Tasks = %+v, want %+v", msg.Tasks, want)
	}
	if msg.UUID != "u-1" || msg.SessionID != "s-1" {
		t.Errorf("uuid = %q, session = %q", msg.UUID, msg.SessionID)
	}

	// The payload replaces the host's set, so an empty list is a real answer.
	empty := systemMessageFromJSON(t,
		`{"type":"system","subtype":"background_tasks_changed","tasks":[],"uuid":"u-2","session_id":"s-1"}`)
	msg, ok = empty.AsBackgroundTasksChanged()
	if !ok || msg.Tasks == nil || len(msg.Tasks) != 0 {
		t.Errorf("empty set = %+v, ok %v; want a non-nil empty list", msg, ok)
	}
}

func TestAsAPIRetry(t *testing.T) {
	sys := systemMessageFromJSON(t, `{"type":"system","subtype":"api_retry","attempt":1,"max_retries":10,
		"retry_delay_ms":532,"error_status":401,"error":"authentication_failed","uuid":"u-1","session_id":"s-1"}`)
	msg, ok := sys.AsAPIRetry()
	if !ok {
		t.Fatal("AsAPIRetry() ok = false")
	}
	if msg.Attempt != 1 || msg.MaxRetries != 10 || msg.RetryDelayMs != 532 ||
		msg.Error != AssistantMessageErrorAuthFailed || msg.UUID != "u-1" || msg.SessionID != "s-1" {
		t.Errorf("api_retry = %+v", msg)
	}
	if msg.ErrorStatus == nil || *msg.ErrorStatus != 401 {
		t.Errorf("ErrorStatus = %v, want 401", msg.ErrorStatus)
	}

	// A connection error has no HTTP response, so error_status is null.
	conn := systemMessageFromJSON(t, `{"type":"system","subtype":"api_retry","attempt":2,"max_retries":10,
		"retry_delay_ms":1000,"error_status":null,"error":"unknown","uuid":"u-2","session_id":"s-1"}`)
	msg, ok = conn.AsAPIRetry()
	if !ok || msg.ErrorStatus != nil || msg.Attempt != 2 {
		t.Errorf("connection retry = %+v, ok %v; want no error status", msg, ok)
	}
}

func TestSystemAccessorsRejectOtherSubtypes(t *testing.T) {
	msg := systemMessageFromJSON(t, `{"type":"system","subtype":"init","status":"compacting","tasks":[],
		"attempt":1,"compact_metadata":{"trigger":"manual","pre_tokens":1},"uuid":"u","session_id":"s"}`)
	tests := []struct {
		name string
		ok   bool
	}{
		{"AsCompactBoundary", second(msg.AsCompactBoundary())},
		{"AsStatus", second(msg.AsStatus())},
		{"AsBackgroundTasksChanged", second(msg.AsBackgroundTasksChanged())},
		{"AsAPIRetry", second(msg.AsAPIRetry())},
		{"nil AsCompactBoundary", second((*SystemMessage)(nil).AsCompactBoundary())},
		{"nil AsStatus", second((*SystemMessage)(nil).AsStatus())},
		{"nil AsBackgroundTasksChanged", second((*SystemMessage)(nil).AsBackgroundTasksChanged())},
		{"nil AsAPIRetry", second((*SystemMessage)(nil).AsAPIRetry())},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.ok {
				t.Errorf("%s() ok = true, want false", tt.name)
			}
		})
	}
}

// TestSystemAccessorsAreLenient pins that a payload missing fields, as an
// older or newer CLI may write it, still decodes: these messages are advisory.
func TestSystemAccessorsAreLenient(t *testing.T) {
	if msg, ok := systemMessageFromJSON(t, `{"type":"system","subtype":"compact_boundary"}`).AsCompactBoundary(); !ok ||
		msg.Trigger != "" || msg.PreTokens != 0 {
		t.Errorf("bare compact_boundary = %+v, ok %v", msg, ok)
	}
	if msg, ok := systemMessageFromJSON(t, `{"type":"system","subtype":"status"}`).AsStatus(); !ok ||
		msg.Status != SessionStatusNone {
		t.Errorf("bare status = %+v, ok %v", msg, ok)
	}
	if msg, ok := systemMessageFromJSON(t,
		`{"type":"system","subtype":"background_tasks_changed","tasks":["x",{"task_id":"b1"}]}`).AsBackgroundTasksChanged(); !ok ||
		len(msg.Tasks) != 1 || msg.Tasks[0].TaskID != "b1" {
		t.Errorf("odd background_tasks_changed = %+v, ok %v", msg, ok)
	}
	if msg, ok := systemMessageFromJSON(t, `{"type":"system","subtype":"api_retry"}`).AsAPIRetry(); !ok ||
		msg.Attempt != 0 || msg.ErrorStatus != nil {
		t.Errorf("bare api_retry = %+v, ok %v", msg, ok)
	}
}

// TestSystemTypedMessageKeepsRawPayload pins that json.Marshal of a typed
// message writes the payload the CLI sent, unknown fields included.
func TestSystemTypedMessageKeepsRawPayload(t *testing.T) {
	line := `{"type":"system","subtype":"api_retry","attempt":1,"max_retries":10,"retry_delay_ms":532,
		"error_status":429,"error":"rate_limit","future_field":{"k":"v"},"uuid":"u-1","session_id":"s-1"}`
	sys := systemMessageFromJSON(t, line)
	msg, ok := sys.AsAPIRetry()
	if !ok {
		t.Fatal("AsAPIRetry() ok = false")
	}
	var typed Message = msg
	if typed.Type() != MessageTypeSystem {
		t.Errorf("Type() = %q, want %q", typed.Type(), MessageTypeSystem)
	}
	out, err := json.Marshal(msg)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	var got, want map[string]any
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if err := json.Unmarshal([]byte(line), &want); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Marshal = %v, want %v", got, want)
	}
}

// TestTaskBackgroundFields pins the fields that say whether a task runs in
// the background and why a task failed.
func TestTaskBackgroundFields(t *testing.T) {
	started, ok := systemMessageFromJSON(t, `{"type":"system","subtype":"task_started","task_id":"b1",
		"tool_use_id":"toolu_1","description":"sleep 8","task_type":"local_bash","is_backgrounded":true,
		"uuid":"u-1","session_id":"s-1"}`).AsTaskStarted()
	if !ok {
		t.Fatal("AsTaskStarted() ok = false")
	}
	if started.IsBackgrounded == nil || !*started.IsBackgrounded || started.SubagentType != nil {
		t.Errorf("task_started: IsBackgrounded = %v, SubagentType = %v", started.IsBackgrounded, started.SubagentType)
	}

	agent, ok := systemMessageFromJSON(t, `{"type":"system","subtype":"task_started","task_id":"a1",
		"description":"explore","task_type":"local_agent","subagent_type":"Explore","is_backgrounded":false,
		"uuid":"u-2","session_id":"s-1"}`).AsTaskStarted()
	if !ok {
		t.Fatal("AsTaskStarted() ok = false")
	}
	if agent.IsBackgrounded == nil || *agent.IsBackgrounded || agent.SubagentType == nil || *agent.SubagentType != "Explore" {
		t.Errorf("agent task_started: IsBackgrounded = %v, SubagentType = %v", agent.IsBackgrounded, agent.SubagentType)
	}

	plain, _ := systemMessageFromJSON(t, `{"type":"system","subtype":"task_started","task_id":"t1",
		"description":"d","uuid":"u-3","session_id":"s-1"}`).AsTaskStarted()
	if plain == nil || plain.IsBackgrounded != nil {
		t.Errorf("task_started without is_backgrounded = %+v, want a nil IsBackgrounded", plain)
	}

	updated, ok := systemMessageFromJSON(t, `{"type":"system","subtype":"task_updated","task_id":"a1",
		"patch":{"status":"failed","error":"boom","is_backgrounded":true},"uuid":"u-4","session_id":"s-1"}`).AsTaskUpdated()
	if !ok {
		t.Fatal("AsTaskUpdated() ok = false")
	}
	if updated.IsBackgrounded == nil || !*updated.IsBackgrounded || updated.Error == nil || *updated.Error != "boom" {
		t.Errorf("task_updated: IsBackgrounded = %v, Error = %v", updated.IsBackgrounded, updated.Error)
	}

	bare, _ := systemMessageFromJSON(t, `{"type":"system","subtype":"task_updated","task_id":"a1",
		"patch":{"status":"completed"}}`).AsTaskUpdated()
	if bare == nil || bare.IsBackgrounded != nil || bare.Error != nil {
		t.Errorf("task_updated without the fields = %+v, want nil IsBackgrounded and Error", bare)
	}
}
