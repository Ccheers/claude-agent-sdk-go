package shared

import "context"

// SystemSubtypeElicitationComplete is the system message subtype the CLI
// sends when an MCP server confirms that a URL-mode elicitation is complete.
const SystemSubtypeElicitationComplete = "elicitation_complete"

// ElicitationMode is how an MCP server asks for input.
type ElicitationMode string

// ElicitationMode values.
const (
	// ElicitationModeForm asks for values that match RequestedSchema.
	ElicitationModeForm ElicitationMode = "form"
	// ElicitationModeURL asks the user to open URL, for example to sign in.
	ElicitationModeURL ElicitationMode = "url"
)

// ElicitationAction is the user's answer to an elicitation.
type ElicitationAction string

// ElicitationAction values.
const (
	// ElicitationActionAccept submits Content (form mode) or confirms the URL step.
	ElicitationActionAccept ElicitationAction = "accept"
	// ElicitationActionDecline refuses the request.
	ElicitationActionDecline ElicitationAction = "decline"
	// ElicitationActionCancel dismisses the request without a choice.
	ElicitationActionCancel ElicitationAction = "cancel"
)

// ElicitationRequest is an MCP server's request for user input, from the
// CLI's elicitation control request. Optional fields are nil when absent.
type ElicitationRequest struct {
	// RequestID is the request_id of the control request envelope.
	RequestID string
	// ServerName is the MCP server that asks (mcp_server_name).
	ServerName string
	// Message is the text to show the user.
	Message string
	// Mode is form or url; empty when the server did not say, which MCP
	// treats as form.
	Mode ElicitationMode
	// URL is the page to open in url mode.
	URL *string
	// ElicitationID correlates a url-mode request with the later
	// elicitation_complete system message (see AsElicitationComplete).
	ElicitationID *string
	// RequestedSchema is the JSON Schema of the values to collect in form mode.
	RequestedSchema map[string]any
	// PropertyOrder lists RequestedSchema's top-level property names in the
	// order the server listed them, since a Go map keeps no order.
	PropertyOrder []string
	// Title, DisplayName and Description come from the server's permission
	// display metadata, like the same fields of a can_use_tool request.
	Title       *string
	DisplayName *string
	Description *string
}

// ElicitationResult is the answer sent back for an ElicitationRequest.
type ElicitationResult struct {
	Action ElicitationAction `json:"action"`
	// Content holds the submitted values for an accepted form-mode request.
	Content map[string]any `json:"content,omitempty"`
}

// ElicitationCallback answers an MCP elicitation. It may be called
// concurrently. A returned error is sent to the CLI as an error response.
type ElicitationCallback func(ctx context.Context, request ElicitationRequest) (ElicitationResult, error)

// ElicitationCompleteMessage is the typed form of an elicitation_complete
// system message. The embedded SystemMessage keeps the raw payload. The
// parser returns *SystemMessage, so get this type with AsElicitationComplete.
type ElicitationCompleteMessage struct {
	SystemMessage
	// ServerName is the MCP server that completed the elicitation (mcp_server_name).
	ServerName string
	// ElicitationID matches ElicitationRequest.ElicitationID.
	ElicitationID string
	UUID          string
	SessionID     string
}

// AsElicitationComplete returns the typed form of an elicitation_complete
// message. ok is false for any other subtype or when a field is missing.
func (m *SystemMessage) AsElicitationComplete() (msg *ElicitationCompleteMessage, ok bool) {
	f, err := newTaskFields(m, SystemSubtypeElicitationComplete)
	if err != nil {
		return nil, false
	}
	msg = &ElicitationCompleteMessage{
		SystemMessage: *m,
		ServerName:    f.str("mcp_server_name"),
		ElicitationID: f.str("elicitation_id"),
		UUID:          f.str("uuid"),
		SessionID:     f.str("session_id"),
	}
	if f.err != nil {
		return nil, false
	}
	return msg, true
}
