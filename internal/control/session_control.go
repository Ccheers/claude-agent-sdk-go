package control

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/severity1/claude-agent-sdk-go/internal/shared"
)

// Request subtypes for session controls sent to the CLI.
const (
	// SubtypeSetMaxThinkingTokens changes the thinking budget at runtime.
	SubtypeSetMaxThinkingTokens = "set_max_thinking_tokens"
	// SubtypeApplyFlagSettings merges settings into the flag settings layer.
	SubtypeApplyFlagSettings = "apply_flag_settings"
	// SubtypeMcpAuthenticate starts the OAuth sign-in of an MCP server.
	SubtypeMcpAuthenticate = "mcp_authenticate"
	// SubtypeMcpOAuthCallbackURL submits the redirect URL of an MCP sign-in.
	SubtypeMcpOAuthCallbackURL = "mcp_oauth_callback_url"
	// SubtypeMcpClearAuth removes the stored OAuth tokens of an MCP server.
	SubtypeMcpClearAuth = "mcp_clear_auth"
	// SubtypeGetTaskOutput reads the end of a background task's output.
	SubtypeGetTaskOutput = "get_task_output"
)

// defaultControlTimeout bounds requests the CLI answers at once.
const defaultControlTimeout = 5 * time.Second

// contextUsageTimeout is longer because a full breakdown calls the
// token-count API once per category.
const contextUsageTimeout = 60 * time.Second

// InterruptOptions configures InterruptWithOptions.
type InterruptOptions struct {
	// SpareBackgroundTasks ends the turn but leaves running background agents
	// and workflows alone, as an interrupt does for a client that declared
	// a per-task stop (WithPerTaskStopAffordance). A running observer still
	// stops.
	SpareBackgroundTasks bool
	// CancelQueued also cancels the user messages still waiting in the CLI's
	// queue that the stopped turn has not taken in, so they do not run later
	// as turns of their own. The CLI closes each with a "cancelled"
	// CommandLifecycleMessage. Queued messages without a uuid, such as
	// background task notifications, are dropped as well. Without it they
	// stay queued and run after the stopped turn ends.
	CancelQueued bool
}

// SetMaxThinkingTokensRequest changes the thinking budget at runtime.
type SetMaxThinkingTokensRequest struct {
	// Subtype is always SubtypeSetMaxThinkingTokens.
	Subtype string `json:"subtype"`
	// MaxThinkingTokens has no omitempty: nil sends null, which resets the
	// budget to the session default.
	MaxThinkingTokens *int `json:"max_thinking_tokens"`
}

// FlagSettings is a partial settings object for ApplyFlagSettings. Each
// call shallow-merges its top-level keys into the flag settings layer,
// which sits above user, project and local settings and below managed
// policy. A nil field is left out and leaves the key as it is.
type FlagSettings struct {
	// EffortLevel sets the session effort. EffortMax is accepted here
	// (session only). Clearing it returns to the model's default effort.
	EffortLevel *shared.EffortLevel `json:"effortLevel,omitempty"`
	// Model sets the model. Clearing it returns to Claude Code's default
	// model, not to the Model option.
	Model *string `json:"model,omitempty"`
	// Agent sets the main-thread agent. Clearing it removes the agent.
	Agent *string `json:"agent,omitempty"`
	// Ultracode turns ultracode on or off and keeps the effort level. An
	// EffortLevel change sent without Ultracode turns ultracode off.
	Ultracode *bool `json:"ultracode,omitempty"`
	// Clear names top-level keys to remove from the flag layer, so lower
	// sources apply again. They are sent as null. A key may not also be set.
	Clear []string `json:"-"`
	// Extra sets other top-level keys of the Claude Code settings schema
	// (for example "permissions" or "outputStyle") to raw JSON values. The
	// schema has many keys and grows with the CLI, so they pass through.
	Extra map[string]json.RawMessage `json:"-"`
}

// MarshalJSON writes the typed fields, Extra and Clear as one object. A key
// set in more than one of them is an error.
func (s FlagSettings) MarshalJSON() ([]byte, error) {
	type typedFields FlagSettings
	raw, err := json.Marshal(typedFields(s))
	if err != nil {
		return nil, err
	}
	out := map[string]json.RawMessage{}
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	for key, value := range s.Extra {
		if _, dup := out[key]; dup {
			return nil, fmt.Errorf("flag settings key %q is set twice", key)
		}
		out[key] = value
	}
	for _, key := range s.Clear {
		if _, dup := out[key]; dup {
			return nil, fmt.Errorf("flag settings key %q is both set and cleared", key)
		}
		out[key] = json.RawMessage("null")
	}
	return json.Marshal(out)
}

// ApplyFlagSettingsRequest merges settings into the flag settings layer.
type ApplyFlagSettingsRequest struct {
	// Subtype is always SubtypeApplyFlagSettings.
	Subtype  string       `json:"subtype"`
	Settings FlagSettings `json:"settings"`
}

// McpAuthenticateOptions configures McpAuthenticate.
type McpAuthenticateOptions struct {
	// RedirectURI is the OAuth redirect URI to register instead of the CLI's
	// localhost listener. The CLI falls back to localhost when the
	// authorization server rejects it, unless RedirectURIOnly is set.
	RedirectURI string
	// RedirectURIOnly fails instead of falling back to localhost.
	RedirectURIOnly bool
}

// McpAuthenticateRequest starts the OAuth sign-in of an MCP server.
type McpAuthenticateRequest struct {
	// Subtype is always SubtypeMcpAuthenticate.
	Subtype         string `json:"subtype"`
	ServerName      string `json:"serverName"`
	RedirectURI     string `json:"redirectUri,omitempty"`
	RedirectURIOnly bool   `json:"redirectUriOnly,omitempty"`
}

// McpRedirectScheme says which redirect URI an MCP sign-in uses.
type McpRedirectScheme string

// McpRedirectScheme values.
const (
	// McpRedirectSchemeLocalhost is the CLI's own localhost listener.
	McpRedirectSchemeLocalhost McpRedirectScheme = "localhost"
	// McpRedirectSchemeCustom is the RedirectURI the caller passed.
	McpRedirectSchemeCustom McpRedirectScheme = "custom"
)

// McpAuthenticateResult is the CLI's answer to mcp_authenticate.
type McpAuthenticateResult struct {
	// AuthURL is the page the user must open to sign in; nil when no user
	// action is needed (the server already has valid tokens).
	AuthURL *string `json:"authUrl,omitempty"`
	// RequiresUserAction is true when the user must open AuthURL.
	RequiresUserAction bool `json:"requiresUserAction"`
	// CallbackExpected is true when the sign-in finishes on a redirect: with
	// RedirectScheme custom, pass the redirect URL to McpSubmitOAuthCallbackURL.
	CallbackExpected bool               `json:"callbackExpected"`
	RedirectScheme   *McpRedirectScheme `json:"redirectScheme,omitempty"`
	// State is the OAuth state of this sign-in attempt.
	State *string `json:"state,omitempty"`
	// CallbackPort is the localhost listener port when RedirectScheme is localhost.
	CallbackPort *int `json:"callbackPort,omitempty"`
}

// McpOAuthCallbackURLRequest submits the redirect URL of an MCP sign-in.
type McpOAuthCallbackURLRequest struct {
	// Subtype is always SubtypeMcpOAuthCallbackURL.
	Subtype     string `json:"subtype"`
	ServerName  string `json:"serverName"`
	CallbackURL string `json:"callbackUrl"`
}

// McpClearAuthRequest removes the stored OAuth tokens of an MCP server.
type McpClearAuthRequest struct {
	// Subtype is always SubtypeMcpClearAuth.
	Subtype    string `json:"subtype"`
	ServerName string `json:"serverName"`
}

// GetTaskOutputRequest reads the end of a background task's output.
type GetTaskOutputRequest struct {
	// Subtype is always SubtypeGetTaskOutput.
	Subtype string `json:"subtype"`
	TaskID  string `json:"task_id"`
}

// TaskOutput is the CLI's answer to get_task_output.
type TaskOutput struct {
	// Output is the end of the output (at most the last 8 KiB), as UTF-8,
	// escape sequences included; empty when nothing was written yet.
	Output string `json:"output"`
	// TotalBytes is the size of the whole output.
	TotalBytes int `json:"total_bytes"`
	// Truncated is true when Output holds only the end of the output.
	Truncated bool `json:"truncated"`
}

// InterruptWithOptions sends an interrupt control request with options.
func (p *Protocol) InterruptWithOptions(ctx context.Context, opts InterruptOptions) error {
	_, err := p.SendControlRequest(ctx, InterruptRequest{
		Subtype:              SubtypeInterrupt,
		SpareBackgroundTasks: opts.SpareBackgroundTasks,
		CancelQueued:         opts.CancelQueued,
	}, defaultControlTimeout)
	return err
}

// GetContextUsage returns a breakdown of the current context window.
func (p *Protocol) GetContextUsage(ctx context.Context, opts ContextUsageOptions) (*ContextUsage, error) {
	result, err := p.SendControlRequest(ctx, GetContextUsageRequest{
		Subtype: SubtypeGetContextUsage,
		Detail:  opts.Detail,
	}, contextUsageTimeout)
	if err != nil {
		return nil, err
	}
	var usage ContextUsage
	if err := decodeControlResponse(SubtypeGetContextUsage, result, &usage); err != nil {
		return nil, err
	}
	return &usage, nil
}

// SetMaxThinkingTokens sets the thinking budget for the rest of the session.
// nil resets it to the session default.
func (p *Protocol) SetMaxThinkingTokens(ctx context.Context, maxThinkingTokens *int) error {
	_, err := p.SendControlRequest(ctx, SetMaxThinkingTokensRequest{
		Subtype:           SubtypeSetMaxThinkingTokens,
		MaxThinkingTokens: maxThinkingTokens,
	}, defaultControlTimeout)
	return err
}

// ApplyFlagSettings merges settings into the flag settings layer.
func (p *Protocol) ApplyFlagSettings(ctx context.Context, settings FlagSettings) error {
	// Marshal first so a conflicting key fails before anything is sent.
	if _, err := json.Marshal(settings); err != nil {
		return fmt.Errorf("apply flag settings: %w", err)
	}
	_, err := p.SendControlRequest(ctx, ApplyFlagSettingsRequest{
		Subtype:  SubtypeApplyFlagSettings,
		Settings: settings,
	}, defaultControlTimeout)
	return err
}

// McpAuthenticate starts the OAuth sign-in of an HTTP or SSE MCP server.
func (p *Protocol) McpAuthenticate(ctx context.Context, serverName string, opts McpAuthenticateOptions) (*McpAuthenticateResult, error) {
	if serverName == "" {
		return nil, fmt.Errorf("mcp authenticate: server name is empty")
	}
	result, err := p.SendControlRequest(ctx, McpAuthenticateRequest{
		Subtype:         SubtypeMcpAuthenticate,
		ServerName:      serverName,
		RedirectURI:     opts.RedirectURI,
		RedirectURIOnly: opts.RedirectURIOnly,
	}, mcpControlTimeout)
	if err != nil {
		return nil, err
	}
	var auth McpAuthenticateResult
	if err := decodeControlResponse(SubtypeMcpAuthenticate, result, &auth); err != nil {
		return nil, err
	}
	return &auth, nil
}

// McpSubmitOAuthCallbackURL finishes an MCP sign-in with the full redirect
// URL the browser reached. It returns once the token exchange completes.
func (p *Protocol) McpSubmitOAuthCallbackURL(ctx context.Context, serverName, callbackURL string) error {
	if serverName == "" {
		return fmt.Errorf("mcp oauth callback url: server name is empty")
	}
	if callbackURL == "" {
		return fmt.Errorf("mcp oauth callback url: callback url is empty")
	}
	_, err := p.SendControlRequest(ctx, McpOAuthCallbackURLRequest{
		Subtype:     SubtypeMcpOAuthCallbackURL,
		ServerName:  serverName,
		CallbackURL: callbackURL,
	}, mcpControlTimeout)
	return err
}

// McpClearAuth removes the stored OAuth tokens of an HTTP or SSE MCP server.
func (p *Protocol) McpClearAuth(ctx context.Context, serverName string) error {
	if serverName == "" {
		return fmt.Errorf("mcp clear auth: server name is empty")
	}
	_, err := p.SendControlRequest(ctx, McpClearAuthRequest{
		Subtype:    SubtypeMcpClearAuth,
		ServerName: serverName,
	}, mcpControlTimeout)
	return err
}

// GetTaskOutput reads the end of a background shell or Monitor task's output.
func (p *Protocol) GetTaskOutput(ctx context.Context, taskID string) (*TaskOutput, error) {
	if taskID == "" {
		return nil, fmt.Errorf("get task output: task id is empty")
	}
	result, err := p.SendControlRequest(ctx, GetTaskOutputRequest{
		Subtype: SubtypeGetTaskOutput,
		TaskID:  taskID,
	}, defaultControlTimeout)
	if err != nil {
		return nil, err
	}
	var output TaskOutput
	if err := decodeControlResponse(SubtypeGetTaskOutput, result, &output); err != nil {
		return nil, err
	}
	return &output, nil
}

// decodeControlResponse decodes the response payload SendControlRequest
// returned (decoded JSON) into target.
func decodeControlResponse(subtype string, result any, target any) error {
	if result == nil {
		return fmt.Errorf("%s response: CLI returned empty response", subtype)
	}
	data, err := json.Marshal(result)
	if err != nil {
		return fmt.Errorf("marshal %s response: %w", subtype, err)
	}
	if err := json.Unmarshal(data, target); err != nil {
		return fmt.Errorf("unmarshal %s response: %w", subtype, err)
	}
	return nil
}
