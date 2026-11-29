package claudecode

import (
	"context"
	"fmt"

	"github.com/severity1/claude-agent-sdk-go/internal/control"
)

// InterruptOptions configures Client.InterruptWithOptions.
type InterruptOptions = control.InterruptOptions

// ContextUsageOptions configures Client.GetContextUsage.
type ContextUsageOptions = control.ContextUsageOptions

// ContextUsageDetail selects how GetContextUsage counts tokens: full or summary.
type ContextUsageDetail = control.ContextUsageDetail

// ContextUsage is a breakdown of the context window by category.
type ContextUsage = control.ContextUsage

// ContextUsageCategory and the other ContextUsage parts.
type (
	ContextUsageCategory         = control.ContextUsageCategory
	ContextUsageCategoryKind     = control.ContextUsageCategoryKind
	ContextUsageGridCell         = control.ContextUsageGridCell
	ContextUsageMemoryFile       = control.ContextUsageMemoryFile
	ContextUsageMcpTool          = control.ContextUsageMcpTool
	ContextUsageServerTokens     = control.ContextUsageServerTokens
	ContextUsageDeferredTool     = control.ContextUsageDeferredTool
	ContextUsageNamedTokens      = control.ContextUsageNamedTokens
	ContextUsageAgent            = control.ContextUsageAgent
	ContextUsageSlashCommands    = control.ContextUsageSlashCommands
	ContextUsageSkills           = control.ContextUsageSkills
	ContextUsageSkill            = control.ContextUsageSkill
	ContextUsageMessageBreakdown = control.ContextUsageMessageBreakdown
	ContextUsageToolCalls        = control.ContextUsageToolCalls
	ContextUsageAPIUsage         = control.ContextUsageAPIUsage
)

// FlagSettings is a partial settings object for Client.ApplyFlagSettings.
type FlagSettings = control.FlagSettings

// McpAuthenticateOptions configures Client.McpAuthenticate.
type McpAuthenticateOptions = control.McpAuthenticateOptions

// McpAuthenticateResult is the answer to Client.McpAuthenticate.
type McpAuthenticateResult = control.McpAuthenticateResult

// McpRedirectScheme says which redirect URI an MCP sign-in uses.
type McpRedirectScheme = control.McpRedirectScheme

// TaskOutput is the end of a background task's output (Client.GetTaskOutput).
type TaskOutput = control.TaskOutput

// Session control constants.
const (
	ContextUsageDetailFull    = control.ContextUsageDetailFull
	ContextUsageDetailSummary = control.ContextUsageDetailSummary

	ContextUsageCategoryKindUsed     = control.ContextUsageCategoryKindUsed
	ContextUsageCategoryKindFree     = control.ContextUsageCategoryKindFree
	ContextUsageCategoryKindBuffer   = control.ContextUsageCategoryKindBuffer
	ContextUsageCategoryKindDeferred = control.ContextUsageCategoryKindDeferred

	McpRedirectSchemeLocalhost = control.McpRedirectSchemeLocalhost
	McpRedirectSchemeCustom    = control.McpRedirectSchemeCustom

	SubtypeGetContextUsage      = control.SubtypeGetContextUsage
	SubtypeSetMaxThinkingTokens = control.SubtypeSetMaxThinkingTokens
	SubtypeApplyFlagSettings    = control.SubtypeApplyFlagSettings
	SubtypeMcpAuthenticate      = control.SubtypeMcpAuthenticate
	SubtypeMcpOAuthCallbackURL  = control.SubtypeMcpOAuthCallbackURL
	SubtypeMcpClearAuth         = control.SubtypeMcpClearAuth
	SubtypeGetTaskOutput        = control.SubtypeGetTaskOutput
)

// sessionController is implemented by transports that send the session
// control requests below. It is separate from Transport so a custom
// Transport written before these requests existed still compiles; the
// subprocess transport implements it.
type sessionController interface {
	InterruptWithOptions(ctx context.Context, opts InterruptOptions) error
	GetContextUsage(ctx context.Context, opts ContextUsageOptions) (*ContextUsage, error)
	SetMaxThinkingTokens(ctx context.Context, maxThinkingTokens *int) error
	ApplyFlagSettings(ctx context.Context, settings FlagSettings) error
	McpAuthenticate(ctx context.Context, serverName string, opts McpAuthenticateOptions) (*McpAuthenticateResult, error)
	McpSubmitOAuthCallbackURL(ctx context.Context, serverName, callbackURL string) error
	McpClearAuth(ctx context.Context, serverName string) error
	GetTaskOutput(ctx context.Context, taskID string) (*TaskOutput, error)
}

// liveSessionController returns the live transport as a sessionController.
func (c *ClientImpl) liveSessionController(ctx context.Context) (sessionController, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	transport, err := c.liveTransport()
	if err != nil {
		return nil, err
	}
	controller, ok := transport.(sessionController)
	if !ok {
		return nil, fmt.Errorf("transport %T does not support session control requests", transport)
	}
	return controller, nil
}

// InterruptWithOptions interrupts the current turn like Interrupt, with
// options. With SpareBackgroundTasks the turn ends but running background
// agents and workflows keep running; stop them one by one with StopTask.
func (c *ClientImpl) InterruptWithOptions(ctx context.Context, opts InterruptOptions) error {
	controller, err := c.liveSessionController(ctx)
	if err != nil {
		return err
	}
	return controller.InterruptWithOptions(ctx, opts)
}

// GetContextUsage returns a breakdown of the current context window by
// category (system prompt, tools, MCP tools, memory files, messages, ...).
func (c *ClientImpl) GetContextUsage(ctx context.Context, opts ContextUsageOptions) (*ContextUsage, error) {
	controller, err := c.liveSessionController(ctx)
	if err != nil {
		return nil, err
	}
	return controller.GetContextUsage(ctx, opts)
}

// SetMaxThinkingTokens sets the thinking budget for the rest of the session.
// nil resets it to the session default. Prefer WithThinking at connect time.
func (c *ClientImpl) SetMaxThinkingTokens(ctx context.Context, maxThinkingTokens *int) error {
	controller, err := c.liveSessionController(ctx)
	if err != nil {
		return err
	}
	return controller.SetMaxThinkingTokens(ctx, maxThinkingTokens)
}

// ApplyFlagSettings merges settings into the flag settings layer, the layer
// WithSettings sets at connect time. Successive calls replace whole
// top-level keys. The CLI rejects the whole call, and applies none of it,
// when a value would make it discard the flag layer.
//
// Example - change the effort level mid-session:
//
//	level := claudecode.EffortHigh
//	err := client.ApplyFlagSettings(ctx, claudecode.FlagSettings{EffortLevel: &level})
func (c *ClientImpl) ApplyFlagSettings(ctx context.Context, settings FlagSettings) error {
	controller, err := c.liveSessionController(ctx)
	if err != nil {
		return err
	}
	return controller.ApplyFlagSettings(ctx, settings)
}

// McpAuthenticate starts the OAuth sign-in of an HTTP or SSE MCP server, for
// example one whose GetMcpStatus status is needs-auth. When the result says
// RequiresUserAction, have the user open AuthURL. With a custom redirect URI
// pass the URL the browser lands on to McpSubmitOAuthCallbackURL.
func (c *ClientImpl) McpAuthenticate(ctx context.Context, serverName string, opts McpAuthenticateOptions) (*McpAuthenticateResult, error) {
	controller, err := c.liveSessionController(ctx)
	if err != nil {
		return nil, err
	}
	return controller.McpAuthenticate(ctx, serverName, opts)
}

// McpSubmitOAuthCallbackURL finishes an MCP sign-in started by McpAuthenticate
// with the full redirect URL, including its code parameter.
func (c *ClientImpl) McpSubmitOAuthCallbackURL(ctx context.Context, serverName, callbackURL string) error {
	controller, err := c.liveSessionController(ctx)
	if err != nil {
		return err
	}
	return controller.McpSubmitOAuthCallbackURL(ctx, serverName, callbackURL)
}

// McpClearAuth removes the stored OAuth tokens of an HTTP or SSE MCP server.
func (c *ClientImpl) McpClearAuth(ctx context.Context, serverName string) error {
	controller, err := c.liveSessionController(ctx)
	if err != nil {
		return err
	}
	return controller.McpClearAuth(ctx, serverName)
}

// GetTaskOutput reads the end (at most 8 KiB) of a background shell or
// Monitor task's output, by the task ID from its TaskStartedMessage. It
// works while the task runs and once after it ends.
func (c *ClientImpl) GetTaskOutput(ctx context.Context, taskID string) (*TaskOutput, error) {
	controller, err := c.liveSessionController(ctx)
	if err != nil {
		return nil, err
	}
	return controller.GetTaskOutput(ctx, taskID)
}
