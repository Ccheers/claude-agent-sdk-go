package control

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/severity1/claude-agent-sdk-go/internal/shared"
)

// cliElicitationRequest is an elicitation control request in the shape CLI 2.1.326 writes.
const cliElicitationRequest = `{"type":"control_request","request_id":"req_el_1","request":{` +
	`"subtype":"elicitation","mcp_server_name":"github","message":"Pick a repository",` +
	`"mode":"form","requested_schema":{"type":"object","properties":{"repo":{"type":"string"},` +
	`"private":{"type":"boolean"}},"required":["repo"]},"property_order":["repo","private"],` +
	`"title":"Choose repo","display_name":"GitHub","description":"Used for the next call"}}`

func TestElicitationCallbackReceivesRequest(t *testing.T) {
	got := make(chan ElicitationRequest, 1)
	callback := func(_ context.Context, req ElicitationRequest) (ElicitationResult, error) {
		got <- req
		return ElicitationResult{
			Action:  shared.ElicitationActionAccept,
			Content: map[string]any{"repo": "a/b", "private": true},
		}, nil
	}
	response := runElicitation(t, cliElicitationRequest, WithElicitationCallback(callback))

	req := <-got
	want := ElicitationRequest{
		RequestID:  "req_el_1",
		ServerName: "github",
		Message:    "Pick a repository",
		Mode:       shared.ElicitationModeForm,
		RequestedSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"repo":    map[string]any{"type": "string"},
				"private": map[string]any{"type": "boolean"},
			},
			"required": []any{"repo"},
		},
		PropertyOrder: []string{"repo", "private"},
		Title:         strPtr("Choose repo"),
		DisplayName:   strPtr("GitHub"),
		Description:   strPtr("Used for the next call"),
	}
	if !reflect.DeepEqual(req, want) {
		t.Errorf("request = %#v\nwant %#v", req, want)
	}
	assertElicitationResponse(t, response, `{"subtype":"success","request_id":"req_el_1",`+
		`"response":{"action":"accept","content":{"private":true,"repo":"a/b"}}}`)
}

func TestElicitationURLMode(t *testing.T) {
	line := `{"type":"control_request","request_id":"req_el_2","request":{"subtype":"elicitation",` +
		`"mcp_server_name":"linear","message":"Sign in","mode":"url","url":"https://example.com/auth",` +
		`"elicitation_id":"el-42"}}`
	got := make(chan ElicitationRequest, 1)
	callback := func(_ context.Context, req ElicitationRequest) (ElicitationResult, error) {
		got <- req
		return ElicitationResult{Action: shared.ElicitationActionAccept}, nil
	}
	response := runElicitation(t, line, WithElicitationCallback(callback))

	req := <-got
	if req.Mode != shared.ElicitationModeURL || req.URL == nil || *req.URL != "https://example.com/auth" ||
		req.ElicitationID == nil || *req.ElicitationID != "el-42" || req.RequestedSchema != nil {
		t.Errorf("request = %#v", req)
	}
	// Content is omitted when the callback sets none.
	assertElicitationResponse(t, response, `{"subtype":"success","request_id":"req_el_2","response":{"action":"accept"}}`)
}

func TestElicitationWithoutCallbackDeclines(t *testing.T) {
	response := runElicitation(t, cliElicitationRequest)
	assertElicitationResponse(t, response, `{"subtype":"success","request_id":"req_el_1","response":{"action":"decline"}}`)
}

func TestElicitationCallbackFailureSendsError(t *testing.T) {
	tests := []struct {
		name     string
		callback ElicitationCallback
		wantErr  string
	}{
		{
			name: "error",
			callback: func(context.Context, ElicitationRequest) (ElicitationResult, error) {
				return ElicitationResult{}, errors.New("ui closed")
			},
			wantErr: "elicitation callback error: ui closed",
		},
		{
			name: "no action",
			callback: func(context.Context, ElicitationRequest) (ElicitationResult, error) {
				return ElicitationResult{}, nil
			},
			wantErr: "elicitation callback returned no action",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := runElicitation(t, cliElicitationRequest, WithElicitationCallback(tt.callback))
			assertElicitationResponse(t, response,
				`{"subtype":"error","request_id":"req_el_1","error":"`+tt.wantErr+`"}`)
		})
	}
}

// runElicitation feeds one control request line to a started protocol and
// returns the response object it wrote back.
func runElicitation(t *testing.T, line string, opts ...ProtocolOption) json.RawMessage {
	t.Helper()
	ctx, cancel := setupControlTestContext(t, 5*time.Second)
	t.Cleanup(cancel)

	transport := newControlMockTransport()
	protocol := NewProtocol(transport, opts...)
	assertControlNoError(t, protocol.Start(ctx))
	t.Cleanup(func() { _ = protocol.Close() })

	transport.readChan <- []byte(line)
	data, ok := transport.waitForWrite(time.Now().Add(4*time.Second), func([]byte) bool { return true })
	if !ok {
		t.Fatal("no control response written")
	}
	var envelope struct {
		Type     string          `json:"type"`
		Response json.RawMessage `json:"response"`
	}
	if err := json.Unmarshal(data, &envelope); err != nil || envelope.Type != MessageTypeControlResponse {
		t.Fatalf("written line = %s (%v)", data, err)
	}
	return envelope.Response
}

func assertElicitationResponse(t *testing.T, got json.RawMessage, want string) {
	t.Helper()
	var gotValue, wantValue any
	if err := json.Unmarshal(got, &gotValue); err != nil {
		t.Fatalf("response %s: %v", got, err)
	}
	if err := json.Unmarshal([]byte(want), &wantValue); err != nil {
		t.Fatalf("want %s: %v", want, err)
	}
	if !reflect.DeepEqual(gotValue, wantValue) {
		t.Errorf("response = %s\nwant %s", got, want)
	}
}

func strPtr(s string) *string { return &s }
