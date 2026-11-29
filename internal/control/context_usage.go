package control

// SubtypeGetContextUsage requests a breakdown of the context window.
const SubtypeGetContextUsage = "get_context_usage"

// ContextUsageDetail selects how get_context_usage counts tokens.
type ContextUsageDetail string

// ContextUsageDetail values.
const (
	// ContextUsageDetailFull counts each category with the token-count API (the CLI default).
	ContextUsageDetailFull ContextUsageDetail = "full"
	// ContextUsageDetailSummary answers from the last response's usage and
	// local estimates, without per-category token-count calls.
	ContextUsageDetailSummary ContextUsageDetail = "summary"
)

// GetContextUsageRequest requests a breakdown of the context window.
type GetContextUsageRequest struct {
	// Subtype is always SubtypeGetContextUsage.
	Subtype string `json:"subtype"`
	// Detail is omitted when empty, so the CLI uses full.
	Detail ContextUsageDetail `json:"detail,omitempty"`
}

// ContextUsageOptions configures GetContextUsage.
type ContextUsageOptions struct {
	// Detail is full or summary; empty lets the CLI choose (full).
	Detail ContextUsageDetail
}

// ContextUsageCategoryKind classifies a context usage row.
type ContextUsageCategoryKind string

// ContextUsageCategoryKind values.
const (
	// ContextUsageCategoryKindUsed is content that occupies the window.
	ContextUsageCategoryKindUsed ContextUsageCategoryKind = "used"
	// ContextUsageCategoryKindFree is the remaining window.
	ContextUsageCategoryKindFree ContextUsageCategoryKind = "free"
	// ContextUsageCategoryKindBuffer is the compaction reserve.
	ContextUsageCategoryKindBuffer ContextUsageCategoryKind = "buffer"
	// ContextUsageCategoryKindDeferred is tool schemas kept out of the window.
	ContextUsageCategoryKindDeferred ContextUsageCategoryKind = "deferred"
)

// ContextUsage is the CLI's answer to get_context_usage: what fills the
// context window, by category. JSON keys are the CLI's. Optional parts are
// nil when the CLI left them out.
type ContextUsage struct {
	Categories   []ContextUsageCategory `json:"categories"`
	TotalTokens  int                    `json:"totalTokens"`
	MaxTokens    int                    `json:"maxTokens"`
	RawMaxTokens int                    `json:"rawMaxTokens"`
	Percentage   float64                `json:"percentage"`
	// GridRows is the /context grid, row by row.
	GridRows      [][]ContextUsageGridCell   `json:"gridRows"`
	Model         string                     `json:"model"`
	MemoryFiles   []ContextUsageMemoryFile   `json:"memoryFiles"`
	McpTools      []ContextUsageMcpTool      `json:"mcpTools"`
	Agents        []ContextUsageAgent        `json:"agents"`
	APIUsage      *ContextUsageAPIUsage      `json:"apiUsage"`
	SlashCommands *ContextUsageSlashCommands `json:"slashCommands,omitempty"`
	Skills        *ContextUsageSkills        `json:"skills,omitempty"`
	// McpInstructions is the mcp_instructions row by server.
	McpInstructions      []ContextUsageServerTokens    `json:"mcpInstructions,omitempty"`
	DeferredBuiltinTools []ContextUsageDeferredTool    `json:"deferredBuiltinTools,omitempty"`
	SystemTools          []ContextUsageNamedTokens     `json:"systemTools,omitempty"`
	SystemPromptSections []ContextUsageNamedTokens     `json:"systemPromptSections,omitempty"`
	MessageBreakdown     *ContextUsageMessageBreakdown `json:"messageBreakdown,omitempty"`
	AutoCompactThreshold *int                          `json:"autoCompactThreshold,omitempty"`
	IsAutoCompactEnabled bool                          `json:"isAutoCompactEnabled"`
}

// ContextUsageCategory is one row of ContextUsage.Categories.
type ContextUsageCategory struct {
	// ID names the row stably (for example "system_prompt", "messages",
	// "free_space"); nil from older CLIs. Match on it, not on Name.
	ID         *string                  `json:"id,omitempty"`
	Name       string                   `json:"name"`
	Tokens     int                      `json:"tokens"`
	Color      string                   `json:"color"`
	IsDeferred *bool                    `json:"isDeferred,omitempty"`
	Kind       ContextUsageCategoryKind `json:"kind"`
}

// ContextUsageGridCell is one square of the /context grid.
type ContextUsageGridCell struct {
	Color          string  `json:"color"`
	IsFilled       bool    `json:"isFilled"`
	CategoryName   string  `json:"categoryName"`
	Tokens         int     `json:"tokens"`
	Percentage     float64 `json:"percentage"`
	SquareFullness float64 `json:"squareFullness"`
}

// ContextUsageMemoryFile is a loaded memory file such as CLAUDE.md.
type ContextUsageMemoryFile struct {
	Path   string `json:"path"`
	Type   string `json:"type"`
	Tokens int    `json:"tokens"`
}

// ContextUsageMcpTool is one MCP tool's share of the window.
type ContextUsageMcpTool struct {
	Name       string `json:"name"`
	ServerName string `json:"serverName"`
	Tokens     int    `json:"tokens"`
	IsLoaded   *bool  `json:"isLoaded,omitempty"`
}

// ContextUsageServerTokens is one MCP server's share of a row.
type ContextUsageServerTokens struct {
	ServerName string `json:"serverName"`
	Tokens     int    `json:"tokens"`
}

// ContextUsageDeferredTool is a built-in tool whose schema can be deferred.
type ContextUsageDeferredTool struct {
	Name     string `json:"name"`
	Tokens   int    `json:"tokens"`
	IsLoaded bool   `json:"isLoaded"`
}

// ContextUsageNamedTokens is a named token count.
type ContextUsageNamedTokens struct {
	Name   string `json:"name"`
	Tokens int    `json:"tokens"`
}

// ContextUsageAgent is one agent definition's share of the window.
type ContextUsageAgent struct {
	AgentType string  `json:"agentType"`
	Source    string  `json:"source"`
	PluginID  *string `json:"pluginId,omitempty"`
	Path      *string `json:"path,omitempty"`
	Tokens    int     `json:"tokens"`
}

// ContextUsageSlashCommands counts the slash commands in the window.
type ContextUsageSlashCommands struct {
	TotalCommands    int `json:"totalCommands"`
	IncludedCommands int `json:"includedCommands"`
	Tokens           int `json:"tokens"`
}

// ContextUsageSkills counts the Skills in the window.
type ContextUsageSkills struct {
	TotalSkills      int                 `json:"totalSkills"`
	IncludedSkills   int                 `json:"includedSkills"`
	Tokens           int                 `json:"tokens"`
	SkillFrontmatter []ContextUsageSkill `json:"skillFrontmatter"`
}

// ContextUsageSkill is one Skill's frontmatter share of the window.
type ContextUsageSkill struct {
	Name       string  `json:"name"`
	Source     string  `json:"source"`
	PluginName *string `json:"pluginName,omitempty"`
	PluginID   *string `json:"pluginId,omitempty"`
	Path       *string `json:"path,omitempty"`
	Tokens     int     `json:"tokens"`
}

// ContextUsageMessageBreakdown splits the messages row.
type ContextUsageMessageBreakdown struct {
	ToolCallTokens          int                       `json:"toolCallTokens"`
	ToolResultTokens        int                       `json:"toolResultTokens"`
	AttachmentTokens        int                       `json:"attachmentTokens"`
	AssistantMessageTokens  int                       `json:"assistantMessageTokens"`
	UserMessageTokens       int                       `json:"userMessageTokens"`
	RedirectedContextTokens int                       `json:"redirectedContextTokens"`
	UnattributedTokens      int                       `json:"unattributedTokens"`
	ToolCallsByType         []ContextUsageToolCalls   `json:"toolCallsByType"`
	AttachmentsByType       []ContextUsageNamedTokens `json:"attachmentsByType"`
}

// ContextUsageToolCalls is one tool's calls and results in the messages row.
type ContextUsageToolCalls struct {
	Name         string `json:"name"`
	CallTokens   int    `json:"callTokens"`
	ResultTokens int    `json:"resultTokens"`
}

// ContextUsageAPIUsage is the usage of the last API response.
type ContextUsageAPIUsage struct {
	InputTokens              int `json:"input_tokens"`
	OutputTokens             int `json:"output_tokens"`
	CacheCreationInputTokens int `json:"cache_creation_input_tokens"`
	CacheReadInputTokens     int `json:"cache_read_input_tokens"`
}
