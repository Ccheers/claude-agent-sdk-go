package shared

import (
	"encoding/json"
)

// Message type constants
const (
	MessageTypeUser      = "user"
	MessageTypeAssistant = "assistant"
	MessageTypeSystem    = "system"
	MessageTypeResult    = "result"

	// Control protocol message types
	MessageTypeControlRequest  = "control_request"
	MessageTypeControlResponse = "control_response"

	// Partial message streaming type
	MessageTypeStreamEvent = "stream_event"

	// Session heartbeat carrying rate-limit window state. Emitted on
	// essentially every CLI session — even when nothing is constrained.
	MessageTypeRateLimitEvent = "rate_limit_event"

	// Conversation replaced mid-session, for example after /clear.
	MessageTypeConversationReset = "conversation_reset"

	// Lifecycle of a user message sent on the input stream.
	MessageTypeCommandLifecycle = "command_lifecycle"
)

// Content block type constants
const (
	ContentBlockTypeText       = "text"
	ContentBlockTypeThinking   = "thinking"
	ContentBlockTypeToolUse    = "tool_use"
	ContentBlockTypeToolResult = "tool_result"

	// Blocks for tools that the API runs on the server side.
	ContentBlockTypeServerToolUse     = "server_tool_use"
	ContentBlockTypeAdvisorToolResult = "advisor_tool_result"
)

// ServerToolName names a tool that the API runs on the server side.
type ServerToolName string

// ServerToolName values. The CLI can send other names; they pass through.
const (
	ServerToolNameAdvisor                 ServerToolName = "advisor"
	ServerToolNameWebSearch               ServerToolName = "web_search"
	ServerToolNameWebFetch                ServerToolName = "web_fetch"
	ServerToolNameCodeExecution           ServerToolName = "code_execution"
	ServerToolNameBashCodeExecution       ServerToolName = "bash_code_execution"
	ServerToolNameTextEditorCodeExecution ServerToolName = "text_editor_code_execution"
	ServerToolNameToolSearchToolRegex     ServerToolName = "tool_search_tool_regex"
	ServerToolNameToolSearchToolBM25      ServerToolName = "tool_search_tool_bm25"
)

// AssistantMessageError represents error types in assistant messages.
type AssistantMessageError string

// AssistantMessageError constants for error type identification.
const (
	AssistantMessageErrorAuthFailed     AssistantMessageError = "authentication_failed"
	AssistantMessageErrorBilling        AssistantMessageError = "billing_error"
	AssistantMessageErrorRateLimit      AssistantMessageError = "rate_limit"
	AssistantMessageErrorInvalidRequest AssistantMessageError = "invalid_request"
	AssistantMessageErrorServer         AssistantMessageError = "server_error"
	AssistantMessageErrorUnknown        AssistantMessageError = "unknown"
)

// Message represents any message type in the Claude Code protocol.
type Message interface {
	Type() string
}

// ContentBlock represents any content block within a message.
type ContentBlock interface {
	BlockType() string
}

// UserMessage represents a message from the user.
type UserMessage struct {
	MessageType     string      `json:"type"`
	Content         interface{} `json:"content"` // string or []ContentBlock
	UUID            *string     `json:"uuid,omitempty"`
	ParentToolUseID *string     `json:"parent_tool_use_id,omitempty"`
	// ToolUseResult is the top-level tool_use_result when it is a JSON
	// object (edit metadata such as filePath and structuredPatch). Nil when
	// the CLI sent another form, such as the string of a failed tool call;
	// RawToolUseResult keeps every form.
	ToolUseResult map[string]any `json:"tool_use_result,omitempty"`
	// RawToolUseResult is the top-level tool_use_result as JSON, whatever its
	// form (object, string, array). Nil when the CLI sent none or sent null.
	RawToolUseResult json.RawMessage `json:"-"`
}

// Type returns the message type for UserMessage.
func (m *UserMessage) Type() string {
	return MessageTypeUser
}

// GetUUID returns the UUID or empty string if nil.
func (m *UserMessage) GetUUID() string {
	if m.UUID != nil {
		return *m.UUID
	}
	return ""
}

// GetParentToolUseID returns the parent tool use ID or empty string if nil.
func (m *UserMessage) GetParentToolUseID() string {
	if m.ParentToolUseID != nil {
		return *m.ParentToolUseID
	}
	return ""
}

// GetToolUseResult returns the tool use result metadata or nil if not present.
func (m *UserMessage) GetToolUseResult() map[string]any {
	return m.ToolUseResult
}

// HasToolUseResult returns true if tool use result metadata is present and non-empty.
// It reports only the object form; see ToolUseResultString for the string form.
func (m *UserMessage) HasToolUseResult() bool {
	return len(m.ToolUseResult) > 0
}

// ToolUseResultString returns tool_use_result when the CLI sent it as a
// string, which it does for a tool call that failed (for example
// "Error: File does not exist."). ok is false for any other form.
func (m *UserMessage) ToolUseResultString() (result string, ok bool) {
	if len(m.RawToolUseResult) == 0 || m.RawToolUseResult[0] != '"' {
		return "", false
	}
	if err := json.Unmarshal(m.RawToolUseResult, &result); err != nil {
		return "", false
	}
	return result, true
}

// MarshalJSON implements custom JSON marshaling for UserMessage. A
// tool_use_result that is not an object is written from RawToolUseResult.
func (m *UserMessage) MarshalJSON() ([]byte, error) {
	type userMessage UserMessage
	temp := struct {
		Type string `json:"type"`
		*userMessage
		// Shallower than the embedded field of the same name, so it wins.
		ToolUseResult any `json:"tool_use_result,omitempty"`
	}{
		Type:        MessageTypeUser,
		userMessage: (*userMessage)(m),
	}
	switch {
	case len(m.ToolUseResult) > 0:
		temp.ToolUseResult = m.ToolUseResult
	case len(m.RawToolUseResult) > 0:
		temp.ToolUseResult = m.RawToolUseResult
	}
	return json.Marshal(temp)
}

// AssistantMessage represents a message from the assistant.
type AssistantMessage struct {
	MessageType     string                 `json:"type"`
	Content         []ContentBlock         `json:"content"`
	Model           string                 `json:"model"`
	Error           *AssistantMessageError `json:"error,omitempty"`
	ParentToolUseID *string                `json:"parent_tool_use_id,omitempty"`
	// Usage carries the token usage for this single API round-trip (input_tokens,
	// output_tokens, cache_creation_input_tokens, cache_read_input_tokens, ...),
	// not a running or turn-level total. A single API response can be split
	// across multiple AssistantMessage events that report identical Usage and
	// share one MessageID - so count Usage once per MessageID; summing it across
	// consecutive AssistantMessages double-counts. Nil when the CLI omits the
	// field (e.g. synthetic messages).
	Usage *map[string]any `json:"usage,omitempty"`
	// MessageID is the API message id (message.id), shared by every
	// AssistantMessage split from one API response. Nil when absent.
	MessageID *string `json:"message_id,omitempty"`
	// StopReason is message.stop_reason, for example "end_turn" or
	// "tool_use". Nil when absent or null, which it is on a streamed frame
	// that is not the response's last.
	StopReason *string `json:"stop_reason,omitempty"`
	// UUID identifies this frame in the session transcript (top-level uuid).
	UUID *string `json:"uuid,omitempty"`
	// SessionID is the top-level session_id. Nil when absent.
	SessionID *string `json:"session_id,omitempty"`
	// UserMessageUUID is the client uuid of the user message this turn is
	// answering. The CLI stamps it on the turn's first assistant message and
	// again on the first one after each queued user message folded in mid-turn.
	// Absent on other frames, on subagent frames and from older producers.
	UserMessageUUID *string `json:"user_message_uuid,omitempty"`
	// UserMessageUUIDs lists every client uuid this turn has consumed so far,
	// in consumption order — including messages the CLI merged into one prompt
	// or folded in mid-turn. Always contains UserMessageUUID and is present
	// exactly when that is; absent from older producers.
	UserMessageUUIDs []string `json:"user_message_uuids,omitempty"`
}

// Type returns the message type for AssistantMessage.
func (m *AssistantMessage) Type() string {
	return MessageTypeAssistant
}

// GetParentToolUseID returns the parent tool use ID or empty string if nil.
// On assistant messages produced inside a subagent (Agent/Task tool), this
// identifies the orchestrator tool_use_id that spawned the subagent.
func (m *AssistantMessage) GetParentToolUseID() string {
	if m.ParentToolUseID != nil {
		return *m.ParentToolUseID
	}
	return ""
}

// HasError returns true if the message contains an error.
func (m *AssistantMessage) HasError() bool {
	return m.Error != nil
}

// GetError returns the error type or empty string if nil.
func (m *AssistantMessage) GetError() AssistantMessageError {
	if m.Error != nil {
		return *m.Error
	}
	return ""
}

// IsRateLimited returns true if the error is a rate limit error.
func (m *AssistantMessage) IsRateLimited() bool {
	return m.Error != nil && *m.Error == AssistantMessageErrorRateLimit
}

// MarshalJSON implements custom JSON marshaling for AssistantMessage
func (m *AssistantMessage) MarshalJSON() ([]byte, error) {
	type assistantMessage AssistantMessage
	temp := struct {
		Type string `json:"type"`
		*assistantMessage
	}{
		Type:             MessageTypeAssistant,
		assistantMessage: (*assistantMessage)(m),
	}
	return json.Marshal(temp)
}

// SystemMessage represents a system message.
type SystemMessage struct {
	MessageType string         `json:"type"`
	Subtype     string         `json:"subtype"`
	Data        map[string]any `json:"-"` // Preserve all original data
}

// Type returns the message type for SystemMessage.
func (m *SystemMessage) Type() string {
	return MessageTypeSystem
}

// MarshalJSON implements custom JSON marshaling for SystemMessage
func (m *SystemMessage) MarshalJSON() ([]byte, error) {
	data := make(map[string]any)
	for k, v := range m.Data {
		data[k] = v
	}
	data["type"] = MessageTypeSystem
	data["subtype"] = m.Subtype
	return json.Marshal(data)
}

// ResultMessage represents the final result of a conversation turn.
type ResultMessage struct {
	MessageType   string   `json:"type"`
	Subtype       string   `json:"subtype"`
	DurationMs    int      `json:"duration_ms"`
	DurationAPIMs int      `json:"duration_api_ms"`
	IsError       bool     `json:"is_error"`
	Errors        []string `json:"errors,omitempty"`
	NumTurns      int      `json:"num_turns"`
	SessionID     string   `json:"session_id"`
	// StopReason is why the model stopped, for example "end_turn"; nil when the CLI sent none.
	StopReason       *string         `json:"stop_reason,omitempty"`
	TotalCostUSD     *float64        `json:"total_cost_usd,omitempty"`
	Usage            *map[string]any `json:"usage,omitempty"`
	Result           *string         `json:"result,omitempty"`
	StructuredOutput any             `json:"structured_output,omitempty"`
	// ModelUsage is the CLI's modelUsage object: token use and cost per model
	// name, for every model call of the session so far (main loop, subagents,
	// compaction). Each result carries the running total, so read the latest
	// one rather than summing. Nil when the CLI sent none or it did not parse.
	ModelUsage map[string]ModelUsage `json:"modelUsage,omitempty"`
	// PermissionDenials lists the tool calls denied during the turn. Nil when
	// the CLI sent none or it did not parse.
	PermissionDenials []PermissionDenial `json:"permission_denials,omitempty"`
	// UserMessageUUID is the client uuid of the user message that triggered
	// this turn, echoed back so a consumer can bind the result to the send it
	// answers. Absent from older producers.
	UserMessageUUID *string `json:"user_message_uuid,omitempty"`
	// UserMessageUUIDs lists every client uuid whose prompt this turn has
	// consumed, in consumption order: all members of a prompt batch the CLI
	// merged into this turn, then any user message folded in mid-turn. Always
	// contains UserMessageUUID and is present exactly when that is.
	UserMessageUUIDs []string `json:"user_message_uuids,omitempty"`
	// Origin says what started a turn that no user message started, for
	// example a background task's completion notification
	// ({"kind":"task-notification",...}). Nil for a turn a user message
	// started, and when the CLI sent none.
	Origin *ResultOrigin `json:"origin,omitempty"`
	// APIErrorStatus is the HTTP status of the model API error that ended the
	// turn (api_error_status), for example 402 or 429. Nil when the turn did
	// not end on an API error or the CLI sent none.
	APIErrorStatus *int `json:"api_error_status,omitempty"`
}

// ResultOrigin is the origin object of a ResultMessage.
type ResultOrigin struct {
	// Kind names the trigger, for example "task-notification".
	Kind string `json:"kind"`
	// Producer names the CLI component that produced the trigger, when sent.
	Producer string `json:"producer,omitempty"`
	// RunID is the run id of the task behind the trigger, when sent.
	RunID string `json:"runId,omitempty"`
}

// ModelCostBasis names the price table that ModelUsage.CostUSD was priced at.
type ModelCostBasis string

// ModelCostBasis values. The CLI can send other values; they pass through.
const (
	// ModelCostBasisList is Claude Code's built-in list prices.
	ModelCostBasisList ModelCostBasis = "list"
	// ModelCostBasisManaged is the organization's managed-settings pricing.
	ModelCostBasisManaged ModelCostBasis = "managed"
	// ModelCostBasisUnknown means no price matched, so CostUSD is a guess.
	ModelCostBasisUnknown ModelCostBasis = "unknown"
)

// ModelUsage is one model's entry in ResultMessage.ModelUsage. JSON keys are
// the CLI's camelCase keys. Optional keys are pointers, nil when absent.
type ModelUsage struct {
	InputTokens  int `json:"inputTokens"`
	OutputTokens int `json:"outputTokens"`
	// ThinkingTokens is already counted inside OutputTokens.
	ThinkingTokens           *int `json:"thinkingTokens,omitempty"`
	CacheReadInputTokens     int  `json:"cacheReadInputTokens"`
	CacheCreationInputTokens int  `json:"cacheCreationInputTokens"`
	// CacheCreationEphemeral5mInputTokens and CacheCreationEphemeral1hInputTokens
	// split CacheCreationInputTokens by cache lifetime; they can add up to less.
	CacheCreationEphemeral5mInputTokens *int    `json:"cacheCreationEphemeral5mInputTokens,omitempty"`
	CacheCreationEphemeral1hInputTokens *int    `json:"cacheCreationEphemeral1hInputTokens,omitempty"`
	WebSearchRequests                   int     `json:"webSearchRequests"`
	CostUSD                             float64 `json:"costUSD"`
	ContextWindow                       int     `json:"contextWindow"`
	MaxOutputTokens                     int     `json:"maxOutputTokens"`
	// CanonicalModel is the model id used for pricing, which can differ from
	// the map key (provider ids, aliases).
	CanonicalModel *string `json:"canonicalModel,omitempty"`
	// Provider is the API provider, for example "firstParty" or "bedrock".
	Provider  *string         `json:"provider,omitempty"`
	CostBasis *ModelCostBasis `json:"costBasis,omitempty"`
}

// PermissionDenial is one tool call denied during a turn, from the result
// message's permission_denials list.
type PermissionDenial struct {
	ToolName  string         `json:"tool_name"`
	ToolUseID string         `json:"tool_use_id"`
	ToolInput map[string]any `json:"tool_input"`
}

// Type returns the message type for ResultMessage.
func (m *ResultMessage) Type() string {
	return MessageTypeResult
}

// MarshalJSON implements custom JSON marshaling for ResultMessage
func (m *ResultMessage) MarshalJSON() ([]byte, error) {
	type resultMessage ResultMessage
	temp := struct {
		Type string `json:"type"`
		*resultMessage
	}{
		Type:          MessageTypeResult,
		resultMessage: (*resultMessage)(m),
	}
	return json.Marshal(temp)
}

// TextBlock represents text content.
type TextBlock struct {
	MessageType string `json:"type"`
	Text        string `json:"text"`
}

// BlockType returns the content block type for TextBlock.
func (b *TextBlock) BlockType() string {
	return ContentBlockTypeText
}

// ThinkingBlock represents thinking content with signature.
type ThinkingBlock struct {
	MessageType string `json:"type"`
	Thinking    string `json:"thinking"`
	Signature   string `json:"signature"`
}

// BlockType returns the content block type for ThinkingBlock.
func (b *ThinkingBlock) BlockType() string {
	return ContentBlockTypeThinking
}

// ToolUseBlock represents a tool use request.
type ToolUseBlock struct {
	MessageType string         `json:"type"`
	ToolUseID   string         `json:"tool_use_id"`
	Name        string         `json:"name"`
	Input       map[string]any `json:"input"`
}

// BlockType returns the content block type for ToolUseBlock.
func (b *ToolUseBlock) BlockType() string {
	return ContentBlockTypeToolUse
}

// ToolResultBlock represents the result of a tool use.
type ToolResultBlock struct {
	MessageType string      `json:"type"`
	ToolUseID   string      `json:"tool_use_id"`
	Content     interface{} `json:"content"` // string or structured data
	IsError     *bool       `json:"is_error,omitempty"`
}

// BlockType returns the content block type for ToolResultBlock.
func (b *ToolResultBlock) BlockType() string {
	return ContentBlockTypeToolResult
}

// ServerToolUseBlock is a call to a tool that the API runs on the server
// side, such as advisor or web_search. The caller sends no result for it.
type ServerToolUseBlock struct {
	MessageType string         `json:"type"`
	ID          string         `json:"id"`
	Name        ServerToolName `json:"name"`
	Input       map[string]any `json:"input"`
}

// BlockType returns the content block type for ServerToolUseBlock.
func (b *ServerToolUseBlock) BlockType() string {
	return ContentBlockTypeServerToolUse
}

// ServerToolResultBlock is the result of a server-side tool call. Content is
// the raw object from the API; its "type" key names the result schema.
type ServerToolResultBlock struct {
	MessageType string         `json:"type"`
	ToolUseID   string         `json:"tool_use_id"`
	Content     map[string]any `json:"content"`
}

// BlockType returns the content block type for ServerToolResultBlock.
func (b *ServerToolResultBlock) BlockType() string {
	return ContentBlockTypeAdvisorToolResult
}

// RawControlMessage wraps raw control protocol messages for passthrough to the control handler.
// Control messages are not parsed into typed structs by the parser - they are routed directly
// to the control protocol handler which performs its own parsing.
type RawControlMessage struct {
	MessageType string
	Data        map[string]any
}

// Type returns the message type for RawControlMessage.
func (m *RawControlMessage) Type() string {
	return m.MessageType
}

// Rate-limit window status constants. Status and OverageStatus carry one of
// these strings; "allowed" means the message is informational only.
const (
	RateLimitStatusAllowed        = "allowed"
	RateLimitStatusAllowedWarning = "allowed_warning"
	RateLimitStatusRejected       = "rejected"
)

// Rate-limit window constants for RateLimitInfo.RateLimitType. The CLI can
// send other values; they pass through.
const (
	RateLimitTypeFiveHour       = "five_hour"
	RateLimitTypeSevenDay       = "seven_day"
	RateLimitTypeSevenDayOpus   = "seven_day_opus"
	RateLimitTypeSevenDaySonnet = "seven_day_sonnet"
	RateLimitTypeOverage        = "overage"
)

// RateLimitInfo carries the rate-limit window state from a rate_limit_event
// message. The Claude CLI emits one of these as a per-session heartbeat
// regardless of whether the user is actually constrained — check Status to
// decide if action is needed.
type RateLimitInfo struct {
	Status        string `json:"status"`
	ResetsAt      int64  `json:"resetsAt"`
	RateLimitType string `json:"rateLimitType"`
	// Utilization is the used fraction of the window (0.0 to 1.0), nil when absent.
	Utilization           *float64 `json:"utilization,omitempty"`
	OverageStatus         string   `json:"overageStatus,omitempty"`
	OverageResetsAt       int64    `json:"overageResetsAt,omitempty"`
	OverageDisabledReason string   `json:"overageDisabledReason,omitempty"`
	// IsUsingOverage is a Go extra; the Python SDK keeps it only in Raw.
	IsUsingOverage bool `json:"isUsingOverage,omitempty"`
	// Raw is the whole rate_limit_info object, including fields not named here.
	Raw map[string]any `json:"-"`
}

// RateLimitEventMessage is a session heartbeat from the CLI announcing the
// current rate-limit window. Emitted on essentially every session even when
// nothing is constrained — most consumers can simply ignore the message
// unless RateLimitInfo.Status differs from RateLimitStatusAllowed.
type RateLimitEventMessage struct {
	MessageType   string        `json:"type"`
	RateLimitInfo RateLimitInfo `json:"rate_limit_info"`
	UUID          string        `json:"uuid,omitempty"`
	SessionID     string        `json:"session_id,omitempty"`
}

// Type returns the message type for RateLimitEventMessage.
func (m *RateLimitEventMessage) Type() string {
	return MessageTypeRateLimitEvent
}

// ConversationResetMessage reports that the session's conversation was
// replaced without ending the connection, for example after /clear. Later
// ResultMessage totals such as TotalCostUSD start again from zero, and later
// messages carry a new session ID.
type ConversationResetMessage struct {
	MessageType string `json:"type"`
	// NewConversationID identifies the new conversation. It is not the
	// session ID of later messages.
	NewConversationID string `json:"new_conversation_id"`
	UUID              string `json:"uuid"`
	// SessionID is the ID of the session that was reset.
	SessionID string `json:"session_id"`
}

// Type returns the message type for ConversationResetMessage.
func (m *ConversationResetMessage) Type() string {
	return MessageTypeConversationReset
}

// CommandLifecycleState is the state a CommandLifecycleMessage reports.
type CommandLifecycleState string

// CommandLifecycleState values. The CLI can send other values; they pass through.
const (
	// CommandLifecycleQueued: the message is waiting in the CLI's queue.
	CommandLifecycleQueued CommandLifecycleState = "queued"
	// CommandLifecycleStarted: a turn took the message in.
	CommandLifecycleStarted CommandLifecycleState = "started"
	// CommandLifecycleCompleted: the turn that took the message in has ended.
	CommandLifecycleCompleted CommandLifecycleState = "completed"
	// CommandLifecycleCancelled: the message will not run, for example after
	// an interrupt with CancelQueued, or the turn that had it was stopped.
	CommandLifecycleCancelled CommandLifecycleState = "cancelled"
)

// CommandLifecycleMessage reports a state change of a user message the
// client sent with a uuid (StreamMessage.UUID). It is written on the same
// stream as the turn's messages, so it is ordered with them: the cancelled
// state of a queued message comes before the result of the turn an
// interrupt stopped.
type CommandLifecycleMessage struct {
	MessageType string `json:"type"`
	// CommandUUID is the client uuid of the user message.
	CommandUUID string                `json:"command_uuid"`
	State       CommandLifecycleState `json:"state"`
	UUID        string                `json:"uuid,omitempty"`
	SessionID   string                `json:"session_id,omitempty"`
}

// Type returns the message type for CommandLifecycleMessage.
func (m *CommandLifecycleMessage) Type() string {
	return MessageTypeCommandLifecycle
}

// IsAllowed returns true when the rate-limit window is healthy — i.e. the
// heartbeat is informational and the consumer can keep going.
func (m *RateLimitEventMessage) IsAllowed() bool {
	return m.RateLimitInfo.Status == RateLimitStatusAllowed
}

// Stream event type constants for Event["type"] discrimination.
// Use these when type-switching on StreamEvent.Event to handle different event types.
const (
	StreamEventTypeContentBlockStart = "content_block_start"
	StreamEventTypeContentBlockDelta = "content_block_delta"
	StreamEventTypeContentBlockStop  = "content_block_stop"
	StreamEventTypeMessageStart      = "message_start"
	StreamEventTypeMessageDelta      = "message_delta"
	StreamEventTypeMessageStop       = "message_stop"
)

// StreamEvent represents a partial message update during streaming.
// Emitted when IncludePartialMessages is enabled in Options.
//
// The Event field contains varying structure depending on event type:
//   - content_block_start: {"type": "content_block_start", "index": <int>, "content_block": {...}}
//   - content_block_delta: {"type": "content_block_delta", "index": <int>, "delta": {...}}
//   - content_block_stop: {"type": "content_block_stop", "index": <int>}
//   - message_start: {"type": "message_start", "message": {...}}
//   - message_delta: {"type": "message_delta", "delta": {...}, "usage": {...}}
//   - message_stop: {"type": "message_stop"}
//
// Consumer code should type-switch on Event["type"] to handle different event types:
//
//	switch event.Event["type"] {
//	case shared.StreamEventTypeContentBlockDelta:
//	    // Handle content delta
//	case shared.StreamEventTypeMessageStop:
//	    // Handle message completion
//	}
type StreamEvent struct {
	UUID            string         `json:"uuid"`
	SessionID       string         `json:"session_id"`
	Event           map[string]any `json:"event"`
	ParentToolUseID *string        `json:"parent_tool_use_id,omitempty"`
}

// Type returns the message type for StreamEvent.
func (m *StreamEvent) Type() string {
	return MessageTypeStreamEvent
}
