package shared

import "context"

// StreamMessage represents messages sent to the CLI for streaming
// communication. SessionID and ParentToolUseID intentionally lack
// omitempty: the wire body always carries `"session_id":""` and
// `"parent_tool_use_id":null` when those are unset.
type StreamMessage struct {
	Type string `json:"type"`
	// UUID is the client uuid of a user message. The CLI echoes it back as
	// user_message_uuid(s) on the reply frames, which lets a consumer bind a
	// reply to the send it answers even when the CLI merges several queued
	// messages into one turn. Empty leaves the CLI to mint its own.
	UUID            string         `json:"uuid,omitempty"`
	Message         any            `json:"message,omitempty"`
	ParentToolUseID *string        `json:"parent_tool_use_id"`
	SessionID       string         `json:"session_id"`
	RequestID       string         `json:"request_id,omitempty"`
	Request         map[string]any `json:"request,omitempty"`
	Response        map[string]any `json:"response,omitempty"`
}

// MessageIterator provides an iterator pattern for streaming messages.
type MessageIterator interface {
	Next(ctx context.Context) (Message, error)
	Close() error
}
