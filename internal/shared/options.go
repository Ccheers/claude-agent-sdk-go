package shared

import (
	"context"
	"fmt"
	"io"
	"reflect"
	"strconv"
)

const (
	// DefaultMaxThinkingTokens was the default for MaxThinkingTokens.
	//
	// Deprecated: NewOptions no longer applies a default, so the CLI chooses.
	DefaultMaxThinkingTokens = 8000
)

// PermissionMode represents the different permission handling modes.
type PermissionMode string

const (
	// PermissionModeDefault is the standard permission handling mode.
	PermissionModeDefault PermissionMode = "default"
	// PermissionModeAcceptEdits automatically accepts all edit permissions.
	PermissionModeAcceptEdits PermissionMode = "acceptEdits"
	// PermissionModePlan enables plan mode for task execution.
	PermissionModePlan PermissionMode = "plan"
	// PermissionModeBypassPermissions bypasses all permission checks.
	PermissionModeBypassPermissions PermissionMode = "bypassPermissions"
	// PermissionModeDontAsk never prompts: a tool call not pre-approved is denied.
	PermissionModeDontAsk PermissionMode = "dontAsk"
	// PermissionModeAuto lets a model classifier approve or deny each tool call.
	PermissionModeAuto PermissionMode = "auto"
)

// SdkBeta represents a beta feature identifier.
// See https://docs.anthropic.com/en/api/beta-headers
type SdkBeta string

const (
	// SdkBetaContext1M enables the 1M context window beta feature.
	SdkBetaContext1M SdkBeta = "context-1m-2025-08-07"
)

// ToolsPreset represents a preset tools configuration.
type ToolsPreset struct {
	Type   string `json:"type"`   // Always "preset"
	Preset string `json:"preset"` // e.g., "claude_code"
}

// SkillsAll is the sentinel string value for Options.Skills that enables every
// discovered Skill. Mirrors the Python SDK's skills="all" value.
const SkillsAll = "all"

// SettingSource represents a settings source location.
type SettingSource string

const (
	// SettingSourceUser loads user-level settings.
	SettingSourceUser SettingSource = "user"
	// SettingSourceProject loads project-level settings.
	SettingSourceProject SettingSource = "project"
	// SettingSourceLocal loads local/workspace-level settings.
	SettingSourceLocal SettingSource = "local"
)

// SandboxNetworkConfig configures network access within sandbox. JSON keys
// are the CLI's sandbox settings keys. A nil pointer or slice is left out, so
// the CLI default (or a value from WithSettings) applies.
type SandboxNetworkConfig struct {
	// AllowedDomains are domains sandboxed commands may reach.
	AllowedDomains []string `json:"allowedDomains,omitempty"`
	// DeniedDomains are always blocked, even when AllowedDomains matches.
	DeniedDomains []string `json:"deniedDomains,omitempty"`
	// StrictAllowlist blocks every domain AllowedDomains does not list.
	StrictAllowlist *bool `json:"strictAllowlist,omitempty"`
	// AllowManagedDomainsOnly, in managed settings, honors only managed AllowedDomains.
	AllowManagedDomainsOnly *bool `json:"allowManagedDomainsOnly,omitempty"`
	// AllowUnixSockets specifies Unix socket paths accessible in sandbox.
	AllowUnixSockets []string `json:"allowUnixSockets,omitempty"`
	// AllowAllUnixSockets allows all Unix sockets (less secure).
	AllowAllUnixSockets *bool `json:"allowAllUnixSockets,omitempty"`
	// AllowLocalBinding allows binding to localhost ports (macOS only).
	AllowLocalBinding *bool `json:"allowLocalBinding,omitempty"`
	// AllowMachLookup lists macOS Mach service names sandboxed commands may look up.
	AllowMachLookup []string `json:"allowMachLookup,omitempty"`
	// HTTPProxyPort is the HTTP proxy port if using custom proxy.
	HTTPProxyPort *int `json:"httpProxyPort,omitempty"`
	// SOCKSProxyPort is the SOCKS5 proxy port if using custom proxy.
	SOCKSProxyPort *int `json:"socksProxyPort,omitempty"`
	// TLSTerminate sets the CA the sandbox proxy uses to terminate TLS.
	TLSTerminate *SandboxTLSTerminate `json:"tlsTerminate,omitempty"`
}

// SandboxTLSTerminate sets the CA certificate and key of the sandbox proxy.
type SandboxTLSTerminate struct {
	CACertPath string `json:"caCertPath,omitempty"`
	CAKeyPath  string `json:"caKeyPath,omitempty"`
}

// SandboxFilesystemConfig configures file access of sandboxed commands.
type SandboxFilesystemConfig struct {
	// AllowWrite are extra paths sandboxed commands may write.
	AllowWrite []string `json:"allowWrite,omitempty"`
	// DenyWrite are paths sandboxed commands may not write.
	DenyWrite []string `json:"denyWrite,omitempty"`
	// DenyRead are paths sandboxed commands may not read.
	DenyRead []string `json:"denyRead,omitempty"`
	// AllowRead are paths readable again inside a DenyRead path.
	AllowRead []string `json:"allowRead,omitempty"`
	// AllowManagedReadPathsOnly, in managed settings, honors only managed AllowRead.
	AllowManagedReadPathsOnly *bool `json:"allowManagedReadPathsOnly,omitempty"`
	// Disabled turns filesystem restrictions off.
	Disabled *bool `json:"disabled,omitempty"`
}

// SandboxIgnoreViolations specifies patterns to ignore during sandbox violations.
type SandboxIgnoreViolations struct {
	// File paths for which violations should be ignored.
	File []string `json:"file,omitempty"`
	// Network hosts for which violations should be ignored.
	Network []string `json:"network,omitempty"`
}

// SandboxRipgrep sets the ripgrep command the sandbox runs for searches.
type SandboxRipgrep struct {
	Command string   `json:"command"`
	Args    []string `json:"args,omitempty"`
}

// SandboxSettings configures sandbox behavior for bash command execution.
// JSON keys are the CLI's sandbox settings keys. Booleans are pointers so
// that false can be sent (several default to true in the CLI); nil leaves
// the key out. WithSandbox merges these fields over the sandbox object of
// WithSettings, key by key.
type SandboxSettings struct {
	// Enabled enables bash sandboxing (macOS/Linux only).
	Enabled *bool `json:"enabled,omitempty"`
	// FailIfUnavailable makes the CLI fail instead of running commands
	// unsandboxed when the sandbox cannot start.
	FailIfUnavailable *bool `json:"failIfUnavailable,omitempty"`
	// AutoAllowBashIfSandboxed auto-approves bash when sandboxed.
	AutoAllowBashIfSandboxed *bool `json:"autoAllowBashIfSandboxed,omitempty"`
	// AllowUnsandboxedCommands allows commands to bypass sandbox.
	AllowUnsandboxedCommands *bool `json:"allowUnsandboxedCommands,omitempty"`
	// Network configures network access in sandbox.
	Network *SandboxNetworkConfig `json:"network,omitempty"`
	// Filesystem configures file access in sandbox.
	Filesystem *SandboxFilesystemConfig `json:"filesystem,omitempty"`
	// IgnoreViolations configures which violations to ignore.
	IgnoreViolations *SandboxIgnoreViolations `json:"ignoreViolations,omitempty"`
	// EnableWeakerNestedSandbox for unprivileged Docker (Linux only).
	EnableWeakerNestedSandbox *bool `json:"enableWeakerNestedSandbox,omitempty"`
	// AllowNestedUserNamespaces lets sandboxed commands create user namespaces (Linux).
	AllowNestedUserNamespaces *bool `json:"allowNestedUserNamespaces,omitempty"`
	// EnableWeakerNetworkIsolation relaxes network isolation where the full one cannot run.
	EnableWeakerNetworkIsolation *bool `json:"enableWeakerNetworkIsolation,omitempty"`
	// AllowAppleEvents lets sandboxed commands send Apple Events (macOS).
	AllowAppleEvents *bool `json:"allowAppleEvents,omitempty"`
	// ExcludedCommands are commands that always bypass sandbox automatically.
	ExcludedCommands []string `json:"excludedCommands,omitempty"`
	// Ripgrep overrides the ripgrep command.
	Ripgrep *SandboxRipgrep `json:"ripgrep,omitempty"`
	// BwrapPath is the bubblewrap binary to use (Linux).
	BwrapPath string `json:"bwrapPath,omitempty"`
	// SocatPath is the socat binary to use (Linux).
	SocatPath string `json:"socatPath,omitempty"`
}

// SdkPluginType represents the type of SDK plugin.
type SdkPluginType string

const (
	// SdkPluginTypeLocal represents a local plugin loaded from the filesystem.
	SdkPluginTypeLocal SdkPluginType = "local"
)

// SdkPluginConfig represents a plugin configuration.
type SdkPluginConfig struct {
	// Type is the plugin type (currently only "local" is supported).
	Type SdkPluginType `json:"type"`
	// Path is the filesystem path to the plugin directory.
	Path string `json:"path"`
}

// OutputFormat specifies the format for structured output.
// Wire format: {"type": "json_schema", "schema": {...}}
type OutputFormat struct {
	Type   string         `json:"type"`   // Always "json_schema"
	Schema map[string]any `json:"schema"` // JSON Schema definition
}

// AgentModel represents the model to use for an agent.
type AgentModel string

const (
	// AgentModelSonnet specifies Claude Sonnet model for the agent.
	AgentModelSonnet AgentModel = "sonnet"
	// AgentModelOpus specifies Claude Opus model for the agent.
	AgentModelOpus AgentModel = "opus"
	// AgentModelHaiku specifies Claude Haiku model for the agent.
	AgentModelHaiku AgentModel = "haiku"
	// AgentModelInherit specifies the agent should inherit the parent's model.
	AgentModelInherit AgentModel = "inherit"
)

// EffortLevel controls how many tokens Claude spends per response, trading off
// thoroughness against token efficiency. Maps to the CLI's --effort flag.
type EffortLevel string

const (
	// EffortLow minimizes token usage.
	EffortLow EffortLevel = "low"
	// EffortMedium balances token usage and thoroughness.
	EffortMedium EffortLevel = "medium"
	// EffortHigh favors thoroughness over token efficiency.
	EffortHigh EffortLevel = "high"
	// EffortXHigh requests the highest effort (model-dependent).
	EffortXHigh EffortLevel = "xhigh"
	// EffortMax requests maximum effort (model-dependent, session-only).
	EffortMax EffortLevel = "max"
)

// ThinkingDisplay controls how the CLI returns thinking content.
type ThinkingDisplay string

const (
	// ThinkingDisplaySummarized returns a summary of the thinking.
	ThinkingDisplaySummarized ThinkingDisplay = "summarized"
	// ThinkingDisplayOmitted omits the thinking content.
	ThinkingDisplayOmitted ThinkingDisplay = "omitted"
	// ThinkingDisplayHighlights returns one short title per stretch of
	// thinking. The API accepts it only from sessions Anthropic hosts;
	// elsewhere the CLI falls back to omitted.
	ThinkingDisplayHighlights ThinkingDisplay = "highlights"
)

// ThinkingConfig controls extended thinking. The implementations are
// ThinkingConfigAdaptive, ThinkingConfigEnabled and ThinkingConfigDisabled.
type ThinkingConfig interface {
	thinkingArgs() []string
}

// ThinkingConfigAdaptive lets the model decide how much to think.
type ThinkingConfigAdaptive struct {
	Display ThinkingDisplay
}

// ThinkingConfigEnabled sets a fixed token budget for thinking.
type ThinkingConfigEnabled struct {
	BudgetTokens int
	Display      ThinkingDisplay
}

// ThinkingConfigDisabled turns thinking off.
type ThinkingConfigDisabled struct{}

func (c ThinkingConfigAdaptive) thinkingArgs() []string {
	return appendThinkingDisplay([]string{"--thinking", "adaptive"}, c.Display)
}

func (c ThinkingConfigEnabled) thinkingArgs() []string {
	return appendThinkingDisplay([]string{"--max-thinking-tokens", strconv.Itoa(c.BudgetTokens)}, c.Display)
}

func (ThinkingConfigDisabled) thinkingArgs() []string {
	return []string{"--thinking", "disabled"}
}

func appendThinkingDisplay(args []string, display ThinkingDisplay) []string {
	if display == "" {
		return args
	}
	return append(args, "--thinking-display", string(display))
}

// ThinkingArgs returns the CLI flags for cfg, or nil when cfg is nil or a
// typed nil pointer.
func ThinkingArgs(cfg ThinkingConfig) []string {
	if cfg == nil {
		return nil
	}
	if v := reflect.ValueOf(cfg); v.Kind() == reflect.Ptr && v.IsNil() {
		return nil
	}
	return cfg.thinkingArgs()
}

// Options configures the Claude Agent SDK behavior.
type Options struct {
	// Tool Control
	AllowedTools    []string `json:"allowed_tools,omitempty"`
	DisallowedTools []string `json:"disallowed_tools,omitempty"`

	// Tools configures available tools.
	// Can be []string (list of tool names) or ToolsPreset (preset configuration).
	Tools any `json:"tools,omitempty"`

	// Beta Features
	Betas []SdkBeta `json:"betas,omitempty"`

	// System Prompts & Model
	SystemPrompt       *string `json:"system_prompt,omitempty"`
	AppendSystemPrompt *string `json:"append_system_prompt,omitempty"`
	Model              *string `json:"model,omitempty"`
	FallbackModel      *string `json:"fallback_model,omitempty"`
	Effort             *string `json:"effort,omitempty"`
	// Thinking controls extended thinking and takes precedence over MaxThinkingTokens.
	Thinking ThinkingConfig `json:"-"`
	// MaxThinkingTokens sets a thinking budget when Thinking is nil; 0 means unset.
	MaxThinkingTokens int `json:"max_thinking_tokens,omitempty"`
	// ThinkingDisplay sets how thinking content comes back (--thinking-display)
	// and leaves the thinking mode to the CLI. A Display set on Thinking takes
	// precedence. Empty leaves the CLI default.
	ThinkingDisplay ThinkingDisplay `json:"thinking_display,omitempty"`

	// Budget & Billing
	MaxBudgetUSD *float64 `json:"max_budget_usd,omitempty"`
	User         *string  `json:"user,omitempty"`

	// Buffer Configuration (internal)
	MaxBufferSize *int `json:"max_buffer_size,omitempty"`

	// Permission & Safety System
	PermissionMode           *PermissionMode `json:"permission_mode,omitempty"`
	PermissionPromptToolName *string         `json:"permission_prompt_tool_name,omitempty"`

	// Session & State Management
	ContinueConversation bool            `json:"continue_conversation,omitempty"`
	Resume               *string         `json:"resume,omitempty"`
	ResumeSessionAt      *string         `json:"resume_session_at,omitempty"`
	ResumeDropsTurn      *string         `json:"resume_drops_turn,omitempty"`
	MaxTurns             int             `json:"max_turns,omitempty"`
	Settings             *string         `json:"settings,omitempty"`
	ForkSession          bool            `json:"fork_session,omitempty"`
	SettingSources       []SettingSource `json:"setting_sources,omitempty"`

	// SessionID is the ID the CLI gives the session (--session-id). It must
	// be a UUID. Nil or empty lets the CLI choose one. With Resume and
	// ForkSession it names the forked copy.
	SessionID *string `json:"session_id,omitempty"`

	// Autocompact sets the context size at which the CLI compacts the
	// conversation by itself (--autocompact): "auto", or a token count such
	// as "600000". Nil or empty keeps the CLI default.
	Autocompact *string `json:"autocompact,omitempty"`

	// Skills controls which filesystem-discovered Skills are exposed to the model.
	// Accepts the string "all" (SkillsAll) to enable every discovered Skill, a
	// []string of Skill names to enable only those, or an empty []string{} to
	// disable all. When non-nil and SettingSources is unset, SettingSources
	// defaults to [user, project] so the CLI discovers installed Skills.
	// Matches the Python SDK's skills option (see _apply_skills_defaults).
	Skills any `json:"skills,omitempty"`

	// Partial Message Streaming
	IncludePartialMessages bool `json:"include_partial_messages,omitempty"`

	// PerTaskStopAffordance declares on initialize that the caller lets the
	// user stop each background task (StopTask), so an interrupt spares
	// running background agents and workflows instead of killing them.
	PerTaskStopAffordance bool `json:"per_task_stop_affordance,omitempty"`

	// EnableFileCheckpointing enables file change tracking for rewind support.
	// When enabled, files can be rewound to their state at any user message
	// using Client.RewindFiles().
	EnableFileCheckpointing bool `json:"enable_file_checkpointing,omitempty"`

	// Agent Definitions
	Agents map[string]AgentDefinition `json:"agents,omitempty"`

	// File System & Context
	Cwd     *string  `json:"cwd,omitempty"`
	AddDirs []string `json:"add_dirs,omitempty"`

	// MCP Integration
	McpServers map[string]McpServerConfig `json:"mcp_servers,omitempty"`

	// McpConfigPath is where the SDK writes the MCP config file it passes to
	// the CLI as --mcp-config. Nil or empty writes a temporary file in the
	// system temp directory. The file is only written when McpServers is set,
	// is readable by the owner alone, and is removed when the transport closes.
	McpConfigPath *string `json:"mcp_config_path,omitempty"`

	// StrictMcpConfig makes the CLI use only the MCP servers of McpServers
	// (--strict-mcp-config) and ignore every other MCP configuration, such
	// as the user's and the project's.
	StrictMcpConfig bool `json:"strict_mcp_config,omitempty"`

	// Sandbox Configuration
	Sandbox *SandboxSettings `json:"sandbox,omitempty"`

	// Plugin Configurations
	Plugins []SdkPluginConfig `json:"plugins,omitempty"`

	// Extensibility
	ExtraArgs map[string]*string `json:"extra_args,omitempty"`

	// ExtraEnv specifies additional environment variables for the subprocess.
	// These are merged with the system environment variables.
	ExtraEnv map[string]string `json:"extra_env,omitempty"`

	// DropInheritedEnvPrefixes drops every variable the subprocess would
	// inherit from this process whose name starts with one of these prefixes.
	// ExtraEnv and the variables the SDK sets itself are added afterwards, so
	// they are never dropped.
	DropInheritedEnvPrefixes []string `json:"drop_inherited_env_prefixes,omitempty"`

	// DropInheritedEnv drops the inherited variables with exactly these names.
	// It follows the same rules as DropInheritedEnvPrefixes.
	DropInheritedEnv []string `json:"drop_inherited_env,omitempty"`

	// OutputFormat specifies structured output format with JSON schema.
	// When set, Claude's response will conform to the provided schema.
	OutputFormat *OutputFormat `json:"output_format,omitempty"`

	// CLI Path (for testing and custom installations)
	CLIPath *string `json:"cli_path,omitempty"`

	// DebugWriter specifies where to write debug output from the CLI subprocess.
	// If nil (default), stderr is isolated to a temporary file to prevent deadlocks.
	// Common values: os.Stderr, io.Discard, or a custom io.Writer.
	DebugWriter io.Writer `json:"-"` // Not serialized

	// StderrCallback receives CLI stderr output line-by-line.
	// If set, takes precedence over DebugWriter for stderr handling.
	// Each line is stripped of trailing whitespace and empty lines are skipped.
	// Callback panics are silently recovered to prevent crashing the SDK.
	StderrCallback func(string) `json:"-"` // Not serialized

	// CanUseTool is invoked when CLI requests permission to use a tool.
	// The callback receives the tool name, input parameters, and permission context.
	// Return PermissionResultAllow to permit, PermissionResultDeny to deny.
	// If nil, all tool requests are denied (secure default).
	// Callback panics are recovered to prevent crashing the SDK.
	// Note: The actual types are defined in internal/control to avoid import cycles.
	// Use the claudecode package's WithCanUseTool option for type-safe configuration.
	CanUseTool func(
		ctx context.Context,
		toolName string,
		input map[string]any,
		permCtx any, // Actually control.ToolPermissionContext
	) (any, error) `json:"-"` // Not serialized

	// OnElicitation answers MCP elicitation requests (an MCP server asking
	// the user for input). If nil, every elicitation is declined.
	// Use the claudecode package's WithOnElicitation option.
	OnElicitation ElicitationCallback `json:"-"` // Not serialized

	// Hooks contains lifecycle event hook registrations.
	// The actual type is map[control.HookEvent][]control.HookMatcher.
	// Stored as any to avoid import cycles with internal/control package.
	// Use the claudecode package's WithHook option for type-safe configuration.
	Hooks any `json:"-"` // Not serialized
}

// McpServerType represents the type of MCP server.
type McpServerType string

const (
	// McpServerTypeStdio represents a stdio-based MCP server.
	McpServerTypeStdio McpServerType = "stdio"
	// McpServerTypeSSE represents a Server-Sent Events MCP server.
	McpServerTypeSSE McpServerType = "sse"
	// McpServerTypeHTTP represents an HTTP-based MCP server.
	McpServerTypeHTTP McpServerType = "http"
)

// McpServerConfig represents MCP server configuration.
type McpServerConfig interface {
	GetType() McpServerType
}

// McpStdioServerConfig configures an MCP stdio server.
type McpStdioServerConfig struct {
	Type    McpServerType     `json:"type"`
	Command string            `json:"command"`
	Args    []string          `json:"args,omitempty"`
	Env     map[string]string `json:"env,omitempty"`
	// AlwaysLoad, when true, opts the server out of tool-search deferral so
	// all of its tools are always available without a ToolSearch round-trip.
	// Requires Claude Code CLI 2.1.121 or later.
	AlwaysLoad bool `json:"alwaysLoad,omitempty"`
}

// GetType returns the server type for McpStdioServerConfig.
func (c *McpStdioServerConfig) GetType() McpServerType {
	return McpServerTypeStdio
}

// McpOAuthConfig configures the OAuth sign-in of an SSE or HTTP MCP server.
// JSON keys are the CLI's. Empty fields are left out, so the CLI discovers
// them (dynamic client registration, server metadata).
type McpOAuthConfig struct {
	// ClientID is a pre-registered OAuth client id.
	ClientID string `json:"clientId,omitempty"`
	// CallbackPort fixes the port of the CLI's localhost redirect listener,
	// for a client registered with a fixed redirect URI. 0 lets the CLI choose.
	CallbackPort int `json:"callbackPort,omitempty"`
	// AuthServerMetadataURL is the https URL of the authorization server
	// metadata, for a server that does not publish it where discovery looks.
	AuthServerMetadataURL string `json:"authServerMetadataUrl,omitempty"`
	// Scopes is the OAuth scope to request: one string, space-separated.
	Scopes string `json:"scopes,omitempty"`
}

// McpSSEServerConfig configures an MCP Server-Sent Events server.
type McpSSEServerConfig struct {
	Type    McpServerType     `json:"type"`
	URL     string            `json:"url"`
	Headers map[string]string `json:"headers,omitempty"`
	// HeadersHelper is a command that prints a JSON object of HTTP headers
	// (for example a short-lived token); the CLI runs it and adds them.
	HeadersHelper string `json:"headersHelper,omitempty"`
	// OAuth configures the OAuth sign-in for a server that needs one.
	OAuth *McpOAuthConfig `json:"oauth,omitempty"`
	// AlwaysLoad, when true, opts the server out of tool-search deferral so
	// all of its tools are always available without a ToolSearch round-trip.
	// Requires Claude Code CLI 2.1.121 or later.
	AlwaysLoad bool `json:"alwaysLoad,omitempty"`
}

// GetType returns the server type for McpSSEServerConfig.
func (c *McpSSEServerConfig) GetType() McpServerType {
	return McpServerTypeSSE
}

// McpHTTPServerConfig configures an MCP HTTP server.
type McpHTTPServerConfig struct {
	Type    McpServerType     `json:"type"`
	URL     string            `json:"url"`
	Headers map[string]string `json:"headers,omitempty"`
	// HeadersHelper is a command that prints a JSON object of HTTP headers
	// (for example a short-lived token); the CLI runs it and adds them.
	HeadersHelper string `json:"headersHelper,omitempty"`
	// OAuth configures the OAuth sign-in for a server that needs one.
	OAuth *McpOAuthConfig `json:"oauth,omitempty"`
	// AlwaysLoad, when true, opts the server out of tool-search deferral so
	// all of its tools are always available without a ToolSearch round-trip.
	// Requires Claude Code CLI 2.1.121 or later.
	AlwaysLoad bool `json:"alwaysLoad,omitempty"`
}

// GetType returns the server type for McpHTTPServerConfig.
func (c *McpHTTPServerConfig) GetType() McpServerType {
	return McpServerTypeHTTP
}

// McpServerTypeSdk represents an in-process SDK MCP server.
const McpServerTypeSdk McpServerType = "sdk"

// McpServer is the interface for in-process SDK MCP servers.
// Implementations must be thread-safe as methods may be called concurrently.
type McpServer interface {
	// Name returns the server name.
	Name() string
	// Version returns the server version.
	Version() string
	// ListTools returns the available tools.
	ListTools(ctx context.Context) ([]McpToolDefinition, error)
	// CallTool executes a tool by name with the given arguments.
	CallTool(ctx context.Context, name string, args map[string]any) (*McpToolResult, error)
}

// McpSdkServerConfig configures an in-process SDK MCP server.
// The Instance field contains the actual server implementation and is
// excluded from JSON serialization (not sent to CLI).
type McpSdkServerConfig struct {
	Type     McpServerType `json:"type"`
	Name     string        `json:"name"`
	Instance McpServer     `json:"-"` // Excluded from CLI serialization
	// AlwaysLoad, when true, opts the server out of tool-search deferral so
	// all of its tools are always available without a ToolSearch round-trip.
	// Requires Claude Code CLI 2.1.121 or later.
	AlwaysLoad bool `json:"alwaysLoad,omitempty"`
}

// GetType returns the server type for McpSdkServerConfig.
func (c *McpSdkServerConfig) GetType() McpServerType {
	return McpServerTypeSdk
}

// ToolAnnotations carries optional MCP-spec behavioral hints attached by
// a tool author when defining an SDK MCP tool. Sent to the CLI as part of
// the JSONRPC tools/list response under the "annotations" key.
//
// All fields are pointers so unset fields are omitted from the wire format.
// See MCP spec:
// https://modelcontextprotocol.io/specification/2025-03-26/server/tools#tool
//
// This is the authoring counterpart to McpToolAnnotations in the control
// package, which describes annotations as reported back by the CLI in
// GetMcpStatus responses. The two are kept separate because the CLI strips
// the "Hint" suffix on status responses, so the wire field sets differ.
type ToolAnnotations struct {
	Title           *string `json:"title,omitempty"`
	ReadOnlyHint    *bool   `json:"readOnlyHint,omitempty"`
	DestructiveHint *bool   `json:"destructiveHint,omitempty"`
	IdempotentHint  *bool   `json:"idempotentHint,omitempty"`
	OpenWorldHint   *bool   `json:"openWorldHint,omitempty"`
}

// McpToolDefinition describes a tool exposed by an MCP server.
type McpToolDefinition struct {
	Name        string           `json:"name"`
	Description string           `json:"description"`
	InputSchema map[string]any   `json:"inputSchema"`
	Annotations *ToolAnnotations `json:"annotations,omitempty"`
}

// McpToolResult represents the result of a tool call.
type McpToolResult struct {
	Content []McpContent `json:"content"`
	IsError bool         `json:"isError,omitempty"`
}

// McpContent represents content returned by a tool.
// Supports both text and image content types.
type McpContent struct {
	Type     string `json:"type"` // "text" or "image"
	Text     string `json:"text,omitempty"`
	Data     string `json:"data,omitempty"`     // base64 for images
	MimeType string `json:"mimeType,omitempty"` // for images
}

// Validate checks the options for valid values and constraints.
func (o *Options) Validate() error {
	// Validate MaxThinkingTokens
	if o.MaxThinkingTokens < 0 {
		return fmt.Errorf("MaxThinkingTokens must be non-negative, got %d", o.MaxThinkingTokens)
	}

	// Validate MaxTurns
	if o.MaxTurns < 0 {
		return fmt.Errorf("MaxTurns must be non-negative, got %d", o.MaxTurns)
	}

	// Validate tool conflicts (same tool in both allowed and disallowed)
	allowedSet := make(map[string]bool)
	for _, tool := range o.AllowedTools {
		allowedSet[tool] = true
	}

	for _, tool := range o.DisallowedTools {
		if allowedSet[tool] {
			return fmt.Errorf("tool '%s' cannot be in both AllowedTools and DisallowedTools", tool)
		}
	}

	return nil
}

// NewOptions creates Options with default values.
func NewOptions() *Options {
	return &Options{
		AllowedTools:    []string{},
		DisallowedTools: []string{},
		Betas:           []SdkBeta{},
		AddDirs:         []string{},
		McpServers:      make(map[string]McpServerConfig),
		Plugins:         []SdkPluginConfig{},
		ExtraArgs:       make(map[string]*string),
		ExtraEnv:        make(map[string]string),
	}
}
