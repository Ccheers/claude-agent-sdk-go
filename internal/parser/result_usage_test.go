package parser

import (
	"encoding/json"
	"testing"

	"github.com/severity1/claude-agent-sdk-go/internal/shared"
)

// cliResultLine is a result frame in the shape CLI 2.1.326 writes.
const cliResultLine = `{"type":"result","subtype":"success","is_error":false,"duration_ms":5321,` +
	`"duration_api_ms":4870,"num_turns":2,"result":"done","stop_reason":"end_turn",` +
	`"session_id":"9a1c","total_cost_usd":0.0421,` +
	`"usage":{"input_tokens":12,"cache_creation_input_tokens":2048,"cache_read_input_tokens":10240,"output_tokens":310},` +
	`"modelUsage":{` +
	`"claude-opus-4-7[1m]":{"inputTokens":12,"outputTokens":310,"thinkingTokens":40,"cacheReadInputTokens":10240,` +
	`"cacheCreationInputTokens":2048,"cacheCreationEphemeral5mInputTokens":2048,"cacheCreationEphemeral1hInputTokens":0,` +
	`"webSearchRequests":1,"costUSD":0.0401,"contextWindow":1000000,"maxOutputTokens":64000,` +
	`"canonicalModel":"claude-opus-4-7","provider":"firstParty","costBasis":"list"},` +
	`"claude-haiku-4-5":{"inputTokens":300,"outputTokens":20,"cacheReadInputTokens":0,"cacheCreationInputTokens":0,` +
	`"webSearchRequests":0,"costUSD":0.002,"contextWindow":200000,"maxOutputTokens":32000}},` +
	`"permission_denials":[{"tool_name":"Bash","tool_use_id":"toolu_01","tool_input":{"command":"rm -rf /tmp/x"}}],` +
	`"uuid":"r1"}`

func TestResultMessageModelUsage(t *testing.T) {
	rm := parseOneLine[*shared.ResultMessage](t, cliResultLine)

	if len(rm.ModelUsage) != 2 {
		t.Fatalf("ModelUsage has %d models, want 2: %#v", len(rm.ModelUsage), rm.ModelUsage)
	}
	opus := rm.ModelUsage["claude-opus-4-7[1m]"]
	if opus.InputTokens != 12 || opus.OutputTokens != 310 || opus.CacheReadInputTokens != 10240 ||
		opus.CacheCreationInputTokens != 2048 || opus.WebSearchRequests != 1 || opus.CostUSD != 0.0401 ||
		opus.ContextWindow != 1000000 || opus.MaxOutputTokens != 64000 {
		t.Errorf("opus usage = %#v", opus)
	}
	if opus.ThinkingTokens == nil || *opus.ThinkingTokens != 40 {
		t.Errorf("opus ThinkingTokens = %v, want 40", opus.ThinkingTokens)
	}
	if opus.CacheCreationEphemeral1hInputTokens == nil || *opus.CacheCreationEphemeral1hInputTokens != 0 {
		t.Errorf("opus 1h cache writes = %v, want 0 (present)", opus.CacheCreationEphemeral1hInputTokens)
	}
	if opus.CanonicalModel == nil || *opus.CanonicalModel != "claude-opus-4-7" ||
		opus.Provider == nil || *opus.Provider != "firstParty" ||
		opus.CostBasis == nil || *opus.CostBasis != shared.ModelCostBasisList {
		t.Errorf("opus optional fields = %v %v %v", opus.CanonicalModel, opus.Provider, opus.CostBasis)
	}
	haiku := rm.ModelUsage["claude-haiku-4-5"]
	if haiku.InputTokens != 300 || haiku.ThinkingTokens != nil || haiku.CanonicalModel != nil || haiku.CostBasis != nil {
		t.Errorf("haiku usage = %#v, want absent optional fields nil", haiku)
	}

	if len(rm.PermissionDenials) != 1 {
		t.Fatalf("PermissionDenials = %#v, want 1 entry", rm.PermissionDenials)
	}
	denial := rm.PermissionDenials[0]
	if denial.ToolName != "Bash" || denial.ToolUseID != "toolu_01" || denial.ToolInput["command"] != "rm -rf /tmp/x" {
		t.Errorf("denial = %#v", denial)
	}
}

func TestResultMessageModelUsageAbsentOrMalformed(t *testing.T) {
	base := map[string]any{
		"type": "result", "subtype": "success", "duration_ms": 1.0, "duration_api_ms": 1.0,
		"is_error": false, "num_turns": 1.0, "session_id": "s",
	}
	tests := []struct {
		name  string
		extra map[string]any
	}{
		{"absent", nil},
		{"model usage not an object", map[string]any{"modelUsage": "x", "permission_denials": "y"}},
		{"wrong field type", map[string]any{
			"modelUsage":         map[string]any{"m": map[string]any{"inputTokens": "many"}},
			"permission_denials": []any{map[string]any{"tool_name": 3.0}},
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data := map[string]any{}
			for k, v := range base {
				data[k] = v
			}
			for k, v := range tt.extra {
				data[k] = v
			}
			msg, err := New().ParseMessage(data)
			if err != nil {
				t.Fatalf("ParseMessage: %v", err)
			}
			rm := msg.(*shared.ResultMessage)
			if rm.ModelUsage != nil || rm.PermissionDenials != nil {
				t.Errorf("want nil fields, got %#v %#v", rm.ModelUsage, rm.PermissionDenials)
			}
		})
	}
}

func TestAssistantMessageIDAndStopReason(t *testing.T) {
	line := `{"type":"assistant","message":{"id":"msg_01XYZ","type":"message","role":"assistant",` +
		`"model":"claude-opus-4-7","content":[{"type":"text","text":"hi"}],"stop_reason":"end_turn",` +
		`"stop_sequence":null,"usage":{"input_tokens":3,"output_tokens":5}},` +
		`"parent_tool_use_id":null,"session_id":"9a1c","uuid":"a1"}`
	am := parseOneLine[*shared.AssistantMessage](t, line)
	if am.MessageID == nil || *am.MessageID != "msg_01XYZ" {
		t.Errorf("MessageID = %v, want msg_01XYZ", am.MessageID)
	}
	if am.StopReason == nil || *am.StopReason != "end_turn" {
		t.Errorf("StopReason = %v, want end_turn", am.StopReason)
	}
	if am.UUID == nil || *am.UUID != "a1" || am.SessionID == nil || *am.SessionID != "9a1c" {
		t.Errorf("UUID/SessionID = %v/%v", am.UUID, am.SessionID)
	}

	// A streamed frame that is not the response's last has stop_reason null.
	streamed := `{"type":"assistant","message":{"id":"msg_01XYZ","model":"m","content":[],"stop_reason":null},` +
		`"session_id":"9a1c","uuid":"a0"}`
	am = parseOneLine[*shared.AssistantMessage](t, streamed)
	if am.StopReason != nil {
		t.Errorf("StopReason = %v, want nil for null", *am.StopReason)
	}
}

func TestUserMessageToolUseResultForms(t *testing.T) {
	tests := []struct {
		name       string
		result     string
		wantMap    bool
		wantString string
		wantRaw    string
	}{
		{
			name:    "object",
			result:  `{"filePath":"/a.go","oldString":"x","newString":"y"}`,
			wantMap: true,
			wantRaw: `{"filePath":"/a.go","newString":"y","oldString":"x"}`,
		},
		{
			name:       "error string",
			result:     `"Error: File does not exist."`,
			wantString: "Error: File does not exist.",
			wantRaw:    `"Error: File does not exist."`,
		},
		{
			name:    "array",
			result:  `[{"type":"text","text":"x"}]`,
			wantRaw: `[{"text":"x","type":"text"}]`,
		},
		{name: "null", result: `null`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			line := `{"type":"user","message":{"role":"user","content":[{"type":"tool_result",` +
				`"tool_use_id":"toolu_1","content":"x","is_error":true}]},"parent_tool_use_id":null,` +
				`"session_id":"s","uuid":"u1","tool_use_result":` + tt.result + `}`
			um := parseOneLine[*shared.UserMessage](t, line)

			if um.HasToolUseResult() != tt.wantMap {
				t.Errorf("HasToolUseResult = %v, want %v", um.HasToolUseResult(), tt.wantMap)
			}
			got, ok := um.ToolUseResultString()
			if ok != (tt.wantString != "") || got != tt.wantString {
				t.Errorf("ToolUseResultString = %q, %v; want %q", got, ok, tt.wantString)
			}
			if string(um.RawToolUseResult) != tt.wantRaw {
				t.Errorf("RawToolUseResult = %s, want %s", um.RawToolUseResult, tt.wantRaw)
			}
		})
	}
}

func TestUserMessageMarshalKeepsStringToolUseResult(t *testing.T) {
	line := `{"type":"user","message":{"role":"user","content":"x"},"tool_use_result":"Error: denied"}`
	um := parseOneLine[*shared.UserMessage](t, line)
	out, err := json.Marshal(um)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(out, &decoded); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if decoded["tool_use_result"] != "Error: denied" {
		t.Errorf("marshaled tool_use_result = %#v, want the string", decoded["tool_use_result"])
	}
}

// parseOneLine parses a single CLI stdout line and returns its message as T.
func parseOneLine[T shared.Message](t *testing.T, line string) T {
	t.Helper()
	msgs, err := New().ProcessLine(line)
	if err != nil {
		t.Fatalf("ProcessLine: %v", err)
	}
	if len(msgs) != 1 {
		t.Fatalf("got %d messages, want 1", len(msgs))
	}
	msg, ok := msgs[0].(T)
	if !ok {
		t.Fatalf("message is %T", msgs[0])
	}
	return msg
}
