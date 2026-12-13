// Package control provides the SDK control protocol for bidirectional communication with Claude CLI.
// This package enables features like tool permission callbacks, hook callbacks, and MCP message routing.
package control

import (
	"context"
	"encoding/json"

	"github.com/severity1/claude-agent-sdk-go/internal/shared"
)

// Message type constants for control protocol discrimination.
const (
	// MessageTypeControlRequest is sent TO the CLI to request an action.
	MessageTypeControlRequest = "control_request"
	// MessageTypeControlResponse is received FROM the CLI as a response.
	MessageTypeControlResponse = "control_response"
)

// Request subtype constants.
const (
	// SubtypeInterrupt requests interruption of current operation.
	SubtypeInterrupt = "interrupt"
	// SubtypeCanUseTool requests permission to use a tool.
	SubtypeCanUseTool = "can_use_tool"
	// SubtypeInitialize performs the control protocol handshake.
	SubtypeInitialize = "initialize"
	// SubtypeSetPermissionMode changes the permission mode at runtime.
	SubtypeSetPermissionMode = "set_permission_mode"
	// SubtypeSetModel changes the AI model at runtime.
	SubtypeSetModel = "set_model"
	// SubtypeHookCallback invokes a registered hook callback.
	SubtypeHookCallback = "hook_callback"
	// SubtypeMcpMessage routes an MCP message to an SDK MCP server.
	SubtypeMcpMessage = "mcp_message"
	// SubtypeRewindFiles requests file rewind to a specific user message state.
	SubtypeRewindFiles = "rewind_files"
	// SubtypeStopTask stops a single running task.
	SubtypeStopTask = "stop_task"
	// SubtypeMcpReconnect reconnects one MCP server.
	SubtypeMcpReconnect = "mcp_reconnect"
	// SubtypeMcpToggle enables or disables one MCP server.
	SubtypeMcpToggle = "mcp_toggle"
)

// Response subtype constants for control responses.
const (
	// ResponseSubtypeSuccess indicates the request succeeded.
	ResponseSubtypeSuccess = "success"
	// ResponseSubtypeError indicates the request failed.
	ResponseSubtypeError = "error"
)

// SDKControlRequest represents a control request sent TO the CLI.
// This is the envelope that wraps all control request types.
type SDKControlRequest struct {
	// Type is always MessageTypeControlRequest.
	Type string `json:"type"`
	// RequestID is a unique identifier for request/response correlation.
	// Format: req_{counter}_{random_hex}
	RequestID string `json:"request_id"`
	// Request contains the actual request payload (InterruptRequest, InitializeRequest, etc.).
	Request any `json:"request"`
}

// SDKControlResponse represents a control response received FROM the CLI.
// This is the envelope that wraps all control response types.
type SDKControlResponse struct {
	// Type is always MessageTypeControlResponse.
	Type string `json:"type"`
	// Response contains the actual response data.
	Response Response `json:"response"`
}

// Response is the inner response structure within SDKControlResponse.
type Response struct {
	// Subtype is either ResponseSubtypeSuccess or ResponseSubtypeError.
	Subtype string `json:"subtype"`
	// RequestID matches the request that this response is for.
	RequestID string `json:"request_id"`
	// Response contains the response data (only for success).
	Response any `json:"response,omitempty"`
	// Error contains the error message (only for error).
	Error string `json:"error,omitempty"`

	// failure is set locally when the stream ended before the CLI answered.
	failure error
}

// InterruptRequest requests interruption of the current operation.
type InterruptRequest struct {
	// Subtype is always SubtypeInterrupt.
	Subtype string `json:"subtype"`
	// SpareBackgroundTasks ends the turn but keeps running background agents
	// and workflows. Omitted when false, so a plain interrupt is unchanged.
	SpareBackgroundTasks bool `json:"spare_background_tasks,omitempty"`
	// CancelQueued also cancels the queued user messages the stopped turn has
	// not taken in. Omitted when false.
	CancelQueued bool `json:"cancel_queued,omitempty"`
}

// InitializeRequest performs the control protocol handshake.
// This must be sent before any other control requests in streaming mode.
//
// Hooks intentionally lacks omitempty: the wire body always carries the
// `"hooks"` key, set to `null` when no hooks are registered. Agents uses
// omitempty so the key is absent when no agents are configured.
type InitializeRequest struct {
	// Subtype is always SubtypeInitialize.
	Subtype string `json:"subtype"`
	// Hooks contains hook registrations keyed by event type.
	// Format: {"PreToolUse": [...], "PostToolUse": [...]}
	// Always emitted: nil renders as `"hooks":null` on the wire.
	Hooks map[string][]HookMatcherConfig `json:"hooks"`
	// Agents contains agent definitions keyed by name, sent via stdin
	// to bypass platform ARG_MAX limits. The value for each agent is a
	// map of the agent fields that are set (see agentsToMap).
	Agents map[string]any `json:"agents,omitempty"`
	// Skills filters the discovered Skills. A pointer keeps an empty list
	// (disable all) distinct from absent (no filter), as in Python.
	Skills *[]string `json:"skills,omitempty"`
	// PerTaskStopAffordance declares that this client can stop each
	// background task (StopTask), so an interrupt spares running background
	// agents and workflows. Omitted when false: the CLI then fails closed
	// and an interrupt kills them.
	PerTaskStopAffordance bool `json:"perTaskStopAffordance,omitempty"`
}

// InitializeResponse contains the CLI's response to initialization.
type InitializeResponse struct {
	// SupportedCommands lists the control commands supported by this CLI version.
	SupportedCommands []string `json:"supported_commands,omitempty"`
	// Commands lists the slash commands and skills the session can run.
	Commands []SlashCommand `json:"commands,omitempty"`
	// Models lists the models the session can select, for example with SetModel.
	Models []ModelInfo `json:"models,omitempty"`
	// Account says how the CLI is signed in. It is nil when the CLI sent none.
	Account *AccountInfo `json:"account,omitempty"`
	// Raw is the whole response as decoded JSON. Read it for the fields
	// without a typed form above, such as agents, output_style or pid.
	Raw map[string]any `json:"-"`
}

// SlashCommand is one slash command or skill of the initialize response.
type SlashCommand struct {
	// Name is the command name without the leading slash.
	Name string `json:"name"`
	// Description says what the command does.
	Description string `json:"description"`
	// ArgumentHint is the hint for the command's arguments, such as "<file>".
	ArgumentHint string `json:"argumentHint,omitempty"`
	// Aliases are other names that run the same command.
	Aliases []string `json:"aliases,omitempty"`
}

// ModelInfo is one selectable model of the initialize response.
type ModelInfo struct {
	// Value is the identifier to select the model with: an alias such as
	// "default", "sonnet" or "opus[1m]", or a full model ID.
	Value string `json:"value"`
	// ResolvedModel is the model ID that Value resolves to, when the CLI knows it.
	ResolvedModel string `json:"resolvedModel,omitempty"`
	// DisplayName is the name to show a user.
	DisplayName string `json:"displayName"`
	// Description describes the model.
	Description string `json:"description"`
	// SupportsEffort says whether the model takes an effort level.
	SupportsEffort bool `json:"supportsEffort,omitempty"`
	// SupportedEffortLevels lists the effort levels the model takes.
	SupportedEffortLevels []shared.EffortLevel `json:"supportedEffortLevels,omitempty"`
	// SupportsAdaptiveThinking says whether the model decides itself when
	// and how much to think.
	SupportsAdaptiveThinking bool `json:"supportsAdaptiveThinking,omitempty"`
	// SupportsFastMode says whether the model has a fast mode.
	SupportsFastMode bool `json:"supportsFastMode,omitempty"`
	// SupportsAutoMode says whether the model can run in auto permission mode.
	SupportsAutoMode bool `json:"supportsAutoMode,omitempty"`
}

// APIProvider is the API backend the CLI talks to.
type APIProvider string

// APIProvider values.
const (
	APIProviderFirstParty           APIProvider = "firstParty"
	APIProviderBedrock              APIProvider = "bedrock"
	APIProviderVertex               APIProvider = "vertex"
	APIProviderFoundry              APIProvider = "foundry"
	APIProviderAnthropicAws         APIProvider = "anthropicAws"
	APIProviderAnthropicGoogleCloud APIProvider = "anthropicGoogleCloud"
	APIProviderMantle               APIProvider = "mantle"
	APIProviderGateway              APIProvider = "gateway"
)

// AccountInfo is the account of the initialize response. Every field is
// optional: a CLI that is not signed in, or that uses an API key or a
// third-party provider, leaves most of them empty.
type AccountInfo struct {
	// Email is the signed-in user's email address.
	Email string `json:"email,omitempty"`
	// Organization is the signed-in user's organization.
	Organization string `json:"organization,omitempty"`
	// SubscriptionType is the plan of a subscription sign-in, such as "max".
	SubscriptionType string `json:"subscriptionType,omitempty"`
	// TokenSource names where the auth token comes from, such as the
	// environment variable that holds it. It is "none" without a token.
	TokenSource string `json:"tokenSource,omitempty"`
	// APIKeySource names where the API key comes from.
	APIKeySource string `json:"apiKeySource,omitempty"`
	// APIProvider is the API backend in use.
	APIProvider APIProvider `json:"apiProvider,omitempty"`
}

// ParseInitializeResponse returns the typed form of an initialize response
// decoded from JSON. It is lenient: a field of an unexpected shape is left
// empty, so a CLI that changes one field does not fail the handshake. Raw is
// result itself, not a copy.
func ParseInitializeResponse(result map[string]any) *InitializeResponse {
	resp := &InitializeResponse{Raw: result}
	if cmds, ok := result["supported_commands"].([]any); ok {
		for _, cmd := range cmds {
			if cmdStr, ok := cmd.(string); ok {
				resp.SupportedCommands = append(resp.SupportedCommands, cmdStr)
			}
		}
	}
	decodeJSONField(result["commands"], &resp.Commands)
	decodeJSONField(result["models"], &resp.Models)
	if _, ok := result["account"].(map[string]any); ok {
		var account AccountInfo
		if decodeJSONField(result["account"], &account) {
			resp.Account = &account
		}
	}
	return resp
}

// decodeJSONField decodes one value that encoding/json produced into a typed
// target and reports whether it fit. On failure it resets the target.
func decodeJSONField[T any](value any, target *T) bool {
	if value == nil {
		return false
	}
	data, err := json.Marshal(value)
	if err == nil {
		err = json.Unmarshal(data, target)
	}
	if err != nil {
		var zero T
		*target = zero
		return false
	}
	return true
}

// SetPermissionModeRequest changes the permission mode at runtime.
type SetPermissionModeRequest struct {
	// Subtype is always SubtypeSetPermissionMode.
	Subtype string `json:"subtype"`
	// Mode is the new permission mode to set.
	Mode string `json:"mode"`
}

// SetModelRequest changes the AI model at runtime.
type SetModelRequest struct {
	// Subtype is always SubtypeSetModel.
	Subtype string `json:"subtype"`
	// Model is the new model to use. Use nil to reset to default.
	// Examples: "claude-sonnet-4-5", "claude-opus-4-1-20250805"
	Model *string `json:"model"`
}

// RewindFilesRequest requests rewinding files to a specific user message state.
type RewindFilesRequest struct {
	// Subtype is always SubtypeRewindFiles ("rewind_files").
	Subtype string `json:"subtype"`
	// UserMessageID is the UUID of the user message to rewind to.
	// This should be obtained from UserMessage.UUID received during the session.
	UserMessageID string `json:"user_message_id"`
}

// StopTaskRequest stops a single running task.
type StopTaskRequest struct {
	// Subtype is always SubtypeStopTask ("stop_task").
	Subtype string `json:"subtype"`
	// TaskID is the task_id from the task's task_started system message.
	TaskID string `json:"task_id"`
}

// McpReconnectRequest asks the CLI to reconnect one MCP server.
type McpReconnectRequest struct {
	// Subtype is always SubtypeMcpReconnect ("mcp_reconnect").
	Subtype    string `json:"subtype"`
	ServerName string `json:"serverName"`
}

// McpToggleRequest enables or disables one MCP server.
type McpToggleRequest struct {
	// Subtype is always SubtypeMcpToggle ("mcp_toggle").
	Subtype    string `json:"subtype"`
	ServerName string `json:"serverName"`
	// Enabled has no omitempty: false must reach the CLI.
	Enabled bool `json:"enabled"`
}

// PermissionUpdateType specifies the type of permission update.
type PermissionUpdateType string

const (
	// PermissionUpdateTypeAddRules adds new permission rules.
	PermissionUpdateTypeAddRules PermissionUpdateType = "addRules"
	// PermissionUpdateTypeReplaceRules replaces all permission rules.
	PermissionUpdateTypeReplaceRules PermissionUpdateType = "replaceRules"
	// PermissionUpdateTypeRemoveRules removes specified permission rules.
	PermissionUpdateTypeRemoveRules PermissionUpdateType = "removeRules"
	// PermissionUpdateTypeSetMode sets the permission mode.
	PermissionUpdateTypeSetMode PermissionUpdateType = "setMode"
	// PermissionUpdateTypeAddDirectories adds directories to allowed list.
	PermissionUpdateTypeAddDirectories PermissionUpdateType = "addDirectories"
	// PermissionUpdateTypeRemoveDirectories removes directories from allowed list.
	PermissionUpdateTypeRemoveDirectories PermissionUpdateType = "removeDirectories"
)

// PermissionRuleValue represents a permission rule.
// JSON tags use camelCase to match CLI protocol.
type PermissionRuleValue struct {
	// ToolName is the name of the tool this rule applies to.
	ToolName string `json:"toolName"`
	// RuleContent is the optional rule content (e.g., path pattern).
	RuleContent *string `json:"ruleContent,omitempty"`
}

// PermissionUpdate represents a dynamic permission rule update.
type PermissionUpdate struct {
	// Type is the kind of permission update.
	Type PermissionUpdateType `json:"type"`
	// Rules are the permission rules to add/replace/remove.
	Rules []PermissionRuleValue `json:"rules,omitempty"`
	// Behavior is the permission behavior (allow/deny).
	Behavior *string `json:"behavior,omitempty"`
	// Mode is the permission mode to set.
	Mode *string `json:"mode,omitempty"`
	// Directories are the directories to add/remove.
	Directories []string `json:"directories,omitempty"`
	// Destination specifies where the update applies (session/user/project).
	Destination *string `json:"destination,omitempty"`
}

// ToolPermissionContext provides context for permission callbacks.
type ToolPermissionContext struct {
	// Signal is reserved for future abort signal support (currently unused).
	Signal any `json:"-"`
	// Suggestions contains permission suggestions from CLI.
	Suggestions []PermissionUpdate `json:"suggestions,omitempty"`
	// ToolUseID is the tool_use id of the call being asked about (the request's
	// tool_use_id), the same id the assistant message's tool_use block and the
	// later tool_result carry. Empty when the CLI sent none.
	ToolUseID string `json:"tool_use_id,omitempty"`
}

// PermissionResult is the interface for permission callback results.
// Go idiom: unexported marker method for sealed interface pattern.
type PermissionResult interface {
	permissionResult() // Marker method - unexported, lowercase
}

// PermissionResultAllow permits tool execution with optional modifications.
// Behavior field is always "allow" - this is the discriminator for CLI.
type PermissionResultAllow struct {
	// Behavior is always "allow".
	Behavior string `json:"behavior"`
	// UpdatedInput contains the modified tool input (optional).
	UpdatedInput map[string]any `json:"updatedInput,omitempty"`
	// UpdatedPermissions contains dynamic permission updates (optional).
	UpdatedPermissions []PermissionUpdate `json:"updatedPermissions,omitempty"`
}

// permissionResult implements PermissionResult marker interface.
func (PermissionResultAllow) permissionResult() {}

// NewPermissionResultAllow creates an Allow result with proper defaults.
// Go idiom: constructor functions for types with required fields.
func NewPermissionResultAllow() PermissionResultAllow {
	return PermissionResultAllow{Behavior: "allow"}
}

// PermissionResultDeny prevents tool execution.
// Behavior field is always "deny" - this is the discriminator for CLI.
type PermissionResultDeny struct {
	// Behavior is always "deny".
	Behavior string `json:"behavior"`
	// Message is the reason for denial.
	Message string `json:"message,omitempty"`
	// Interrupt indicates whether to interrupt the session.
	Interrupt bool `json:"interrupt,omitempty"`
}

// permissionResult implements PermissionResult marker interface.
func (PermissionResultDeny) permissionResult() {}

// NewPermissionResultDeny creates a Deny result with proper defaults.
func NewPermissionResultDeny(message string) PermissionResultDeny {
	return PermissionResultDeny{Behavior: "deny", Message: message}
}

// CanUseToolCallback is invoked when CLI requests permission to use a tool.
// Go idiom: context.Context as first parameter, (result, error) return.
// The callback must be thread-safe as it may be invoked concurrently.
//
// Parameters:
//   - ctx: Context for cancellation and timeouts
//   - toolName: Name of the tool being requested (e.g., "Read", "Write", "Bash")
//   - input: Tool input parameters as a map
//   - permCtx: Context with permission suggestions from CLI
//
// Returns:
//   - PermissionResult: Either PermissionResultAllow or PermissionResultDeny
//   - error: Non-nil if the callback encounters an error
type CanUseToolCallback func(
	ctx context.Context,
	toolName string,
	input map[string]any,
	permCtx ToolPermissionContext,
) (PermissionResult, error)

// SubtypeGetMcpStatus is the control request subtype for querying MCP server status.
// Wire value: {"subtype": "mcp_status"}.
const SubtypeGetMcpStatus = "mcp_status"

// GetMcpStatusRequest requests the status of all configured MCP servers.
type GetMcpStatusRequest struct {
	Subtype string `json:"subtype"`
}

// NewGetMcpStatusRequest creates a properly initialized GetMcpStatusRequest.
func NewGetMcpStatusRequest() GetMcpStatusRequest {
	return GetMcpStatusRequest{Subtype: SubtypeGetMcpStatus}
}

// McpServerConnectionStatus represents the connection state of an MCP server.
type McpServerConnectionStatus string

const (
	// McpServerConnectionStatusConnected indicates the server is connected and ready.
	McpServerConnectionStatusConnected McpServerConnectionStatus = "connected"
	// McpServerConnectionStatusFailed indicates the server failed to connect.
	McpServerConnectionStatusFailed McpServerConnectionStatus = "failed"
	// McpServerConnectionStatusNeedsAuth indicates the server requires authentication.
	McpServerConnectionStatusNeedsAuth McpServerConnectionStatus = "needs-auth"
	// McpServerConnectionStatusPending indicates the server connection is in progress.
	McpServerConnectionStatusPending McpServerConnectionStatus = "pending"
	// McpServerConnectionStatusDisabled indicates the server is disabled.
	McpServerConnectionStatusDisabled McpServerConnectionStatus = "disabled"
)

// McpServerInfo contains version information about a connected MCP server.
type McpServerInfo struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

// McpToolAnnotations describes behavioral hints for an MCP tool.
// All fields are optional (pointer) to distinguish "not set" from false.
type McpToolAnnotations struct {
	ReadOnly    *bool `json:"readOnly,omitempty"`
	Destructive *bool `json:"destructive,omitempty"`
	OpenWorld   *bool `json:"openWorld,omitempty"`
}

// McpToolInfo describes a tool exposed by an MCP server.
type McpToolInfo struct {
	Name        string              `json:"name"`
	Description *string             `json:"description,omitempty"`
	Annotations *McpToolAnnotations `json:"annotations,omitempty"`
}

// McpServerStatusConfig is a flat struct covering all server config variants
// (stdio/sse/http/sdk/claudeai-proxy), discriminated by Type.
type McpServerStatusConfig struct {
	Type    string            `json:"type"`
	Command *string           `json:"command,omitempty"`
	Args    []string          `json:"args,omitempty"`
	URL     *string           `json:"url,omitempty"`
	Headers map[string]string `json:"headers,omitempty"`
	Env     map[string]string `json:"env,omitempty"`
	Name    *string           `json:"name,omitempty"`
	ID      *string           `json:"id,omitempty"`
}

// MCP server config type constants for McpServerStatusConfig.Type.
const (
	McpServerConfigTypeStdio    = "stdio"
	McpServerConfigTypeSSE      = "sse"
	McpServerConfigTypeHTTP     = "http"
	McpServerConfigTypeSDK      = "sdk"
	McpServerConfigTypeClaudeAI = "claudeai-proxy"
)

// McpServerStatus contains the full status of a single MCP server.
type McpServerStatus struct {
	Name   string                    `json:"name"`
	Status McpServerConnectionStatus `json:"status"`
	// ServerInfo contains version info. Only non-nil when Status is McpServerConnectionStatusConnected.
	ServerInfo *McpServerInfo `json:"serverInfo,omitempty"`
	// Error contains the error message. Only non-nil when Status is McpServerConnectionStatusFailed.
	Error  *string                `json:"error,omitempty"`
	Config *McpServerStatusConfig `json:"config,omitempty"`
	Scope  *string                `json:"scope,omitempty"`
	// Tools lists tools exposed by this server. Only populated when Status is McpServerConnectionStatusConnected.
	Tools []McpToolInfo `json:"tools,omitempty"`
}

// McpStatusResponse is the response payload for a GetMcpStatus request.
type McpStatusResponse struct {
	McpServers []McpServerStatus `json:"mcpServers"`
}

// Type aliases for MCP types from shared package.
// Using type aliases (not type definitions) ensures interface compatibility:
// shared.McpServer and control.McpServer are the same type, so transport can
// pass shared.McpServer to control.WithSdkMcpServers().
type (
	// McpServer is the interface for in-process SDK MCP servers.
	McpServer = shared.McpServer
	// McpToolDefinition describes a tool exposed by an MCP server.
	McpToolDefinition = shared.McpToolDefinition
	// McpToolResult represents the result of a tool call.
	McpToolResult = shared.McpToolResult
	// McpContent represents content returned by a tool.
	McpContent = shared.McpContent
	// ToolAnnotations carries MCP-spec behavioral hints attached to an SDK MCP tool.
	// Distinct from McpToolAnnotations above, which is the CLI-stripped response
	// shape returned by GetMcpStatus.
	ToolAnnotations = shared.ToolAnnotations
)
