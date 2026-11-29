package control

import (
	"context"
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/severity1/claude-agent-sdk-go/internal/shared"
)

// cliContextUsageResponse is a get_context_usage answer in the shape CLI 2.1.326 sends.
const cliContextUsageResponse = `{"categories":[` +
	`{"id":"system_prompt","name":"System prompt","tokens":3100,"color":"promptBorder","kind":"used"},` +
	`{"id":"mcp_tools_deferred","name":"MCP tools (deferred)","tokens":900,"color":"inactive","isDeferred":true,"kind":"deferred"},` +
	`{"name":"Free space","tokens":180000,"color":"promptBorder","kind":"free"}],` +
	`"totalTokens":20000,"maxTokens":200000,"rawMaxTokens":200000,"percentage":10,` +
	`"gridRows":[[{"color":"promptBorder","isFilled":true,"categoryName":"System prompt","tokens":3100,"percentage":1.55,"squareFullness":1}]],` +
	`"model":"claude-opus-4-7","memoryFiles":[{"path":"/repo/CLAUDE.md","type":"Project","tokens":812}],` +
	`"mcpTools":[{"name":"mcp__github__search","serverName":"github","tokens":420,"isLoaded":false}],` +
	`"mcpInstructions":[{"serverName":"github","tokens":60}],` +
	`"agents":[{"agentType":"reviewer","source":"projectSettings","path":"/repo/.claude/agents/reviewer.md","tokens":90}],` +
	`"slashCommands":{"totalCommands":12,"includedCommands":10,"tokens":300},` +
	`"skills":{"totalSkills":2,"includedSkills":1,"tokens":150,"skillFrontmatter":[{"name":"pdf","source":"userSettings","tokens":150}]},` +
	`"autoCompactThreshold":167000,"isAutoCompactEnabled":true,` +
	`"messageBreakdown":{"toolCallTokens":100,"toolResultTokens":200,"attachmentTokens":0,"assistantMessageTokens":300,` +
	`"userMessageTokens":50,"redirectedContextTokens":0,"unattributedTokens":5,` +
	`"toolCallsByType":[{"name":"Read","callTokens":40,"resultTokens":180}],"attachmentsByType":[]},` +
	`"apiUsage":{"input_tokens":12,"output_tokens":310,"cache_creation_input_tokens":2048,"cache_read_input_tokens":10240}}`

func TestProtocolSessionControlWire(t *testing.T) {
	effort := shared.EffortMax
	budget := 4096
	tests := []struct {
		name     string
		call     func(ctx context.Context, p *Protocol) (any, error)
		response string
		wantWire string
		want     any
	}{
		{
			name:     "interrupt",
			call:     func(ctx context.Context, p *Protocol) (any, error) { return nil, p.Interrupt(ctx) },
			wantWire: `{"subtype":"interrupt"}`,
		},
		{
			name: "interrupt_spare_background_tasks",
			call: func(ctx context.Context, p *Protocol) (any, error) {
				return nil, p.InterruptWithOptions(ctx, InterruptOptions{SpareBackgroundTasks: true})
			},
			response: `{"still_queued":[]}`,
			wantWire: `{"subtype":"interrupt","spare_background_tasks":true}`,
		},
		{
			name: "interrupt_cancel_queued",
			call: func(ctx context.Context, p *Protocol) (any, error) {
				return nil, p.InterruptWithOptions(ctx, InterruptOptions{CancelQueued: true})
			},
			response: `{"still_queued":[],"cancelled":["u1"]}`,
			wantWire: `{"subtype":"interrupt","cancel_queued":true}`,
		},
		{
			name: "get_context_usage_default",
			call: func(ctx context.Context, p *Protocol) (any, error) {
				return p.GetContextUsage(ctx, ContextUsageOptions{})
			},
			response: `{"categories":[],"totalTokens":1,"maxTokens":2,"rawMaxTokens":2,"percentage":50,` +
				`"gridRows":[],"model":"m","memoryFiles":[],"mcpTools":[],"agents":[],"isAutoCompactEnabled":false,"apiUsage":null}`,
			wantWire: `{"subtype":"get_context_usage"}`,
			want: &ContextUsage{
				Categories: []ContextUsageCategory{}, TotalTokens: 1, MaxTokens: 2, RawMaxTokens: 2, Percentage: 50,
				GridRows: [][]ContextUsageGridCell{}, Model: "m", MemoryFiles: []ContextUsageMemoryFile{},
				McpTools: []ContextUsageMcpTool{}, Agents: []ContextUsageAgent{},
			},
		},
		{
			name: "get_context_usage_summary",
			call: func(ctx context.Context, p *Protocol) (any, error) {
				return p.GetContextUsage(ctx, ContextUsageOptions{Detail: ContextUsageDetailSummary})
			},
			response: `{"categories":[],"gridRows":[],"model":"m","memoryFiles":[],"mcpTools":[],"agents":[],"apiUsage":null}`,
			wantWire: `{"subtype":"get_context_usage","detail":"summary"}`,
			want: &ContextUsage{
				Categories: []ContextUsageCategory{}, GridRows: [][]ContextUsageGridCell{}, Model: "m",
				MemoryFiles: []ContextUsageMemoryFile{}, McpTools: []ContextUsageMcpTool{}, Agents: []ContextUsageAgent{},
			},
		},
		{
			name:     "set_max_thinking_tokens",
			call:     func(ctx context.Context, p *Protocol) (any, error) { return nil, p.SetMaxThinkingTokens(ctx, &budget) },
			wantWire: `{"subtype":"set_max_thinking_tokens","max_thinking_tokens":4096}`,
		},
		{
			name:     "set_max_thinking_tokens_reset",
			call:     func(ctx context.Context, p *Protocol) (any, error) { return nil, p.SetMaxThinkingTokens(ctx, nil) },
			wantWire: `{"subtype":"set_max_thinking_tokens","max_thinking_tokens":null}`,
		},
		{
			name: "apply_flag_settings",
			call: func(ctx context.Context, p *Protocol) (any, error) {
				return nil, p.ApplyFlagSettings(ctx, FlagSettings{
					EffortLevel: &effort,
					Clear:       []string{"model"},
					Extra:       map[string]json.RawMessage{"permissions": json.RawMessage(`{"deny":["Bash(rm:*)"]}`)},
				})
			},
			wantWire: `{"subtype":"apply_flag_settings","settings":{"effortLevel":"max","model":null,"permissions":{"deny":["Bash(rm:*)"]}}}`,
		},
		{
			name: "mcp_authenticate",
			call: func(ctx context.Context, p *Protocol) (any, error) {
				return p.McpAuthenticate(ctx, "linear", McpAuthenticateOptions{})
			},
			response: `{"authUrl":"https://auth.example.com/authorize?x=1","requiresUserAction":true,` +
				`"callbackExpected":true,"redirectScheme":"localhost","state":"st-1","callbackPort":53682}`,
			wantWire: `{"subtype":"mcp_authenticate","serverName":"linear"}`,
			want: &McpAuthenticateResult{
				AuthURL: strPtr("https://auth.example.com/authorize?x=1"), RequiresUserAction: true, CallbackExpected: true,
				RedirectScheme: schemePtr(McpRedirectSchemeLocalhost), State: strPtr("st-1"), CallbackPort: intPtr(53682),
			},
		},
		{
			name: "mcp_authenticate_custom_redirect",
			call: func(ctx context.Context, p *Protocol) (any, error) {
				return p.McpAuthenticate(ctx, "linear", McpAuthenticateOptions{
					RedirectURI: "https://app.example.com/cb", RedirectURIOnly: true,
				})
			},
			response: `{"requiresUserAction":false,"callbackExpected":false}`,
			wantWire: `{"subtype":"mcp_authenticate","serverName":"linear","redirectUri":"https://app.example.com/cb","redirectUriOnly":true}`,
			want:     &McpAuthenticateResult{},
		},
		{
			name: "mcp_oauth_callback_url",
			call: func(ctx context.Context, p *Protocol) (any, error) {
				return nil, p.McpSubmitOAuthCallbackURL(ctx, "linear", "https://app.example.com/cb?code=abc")
			},
			wantWire: `{"subtype":"mcp_oauth_callback_url","serverName":"linear","callbackUrl":"https://app.example.com/cb?code=abc"}`,
		},
		{
			name:     "mcp_clear_auth",
			call:     func(ctx context.Context, p *Protocol) (any, error) { return nil, p.McpClearAuth(ctx, "linear") },
			response: `{}`,
			wantWire: `{"subtype":"mcp_clear_auth","serverName":"linear"}`,
		},
		{
			name:     "get_task_output",
			call:     func(ctx context.Context, p *Protocol) (any, error) { return p.GetTaskOutput(ctx, "b7k2") },
			response: `{"output":"line 1\nline 2\n","total_bytes":20480,"truncated":true}`,
			wantWire: `{"subtype":"get_task_output","task_id":"b7k2"}`,
			want:     &TaskOutput{Output: "line 1\nline 2\n", TotalBytes: 20480, Truncated: true},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, wire, err := runControlCall(t, tt.call, func(m *controlMockTransport, id string) {
				var response any
				if tt.response != "" {
					_ = json.Unmarshal([]byte(tt.response), &response)
				}
				m.injectResponse(id, response)
			})
			assertControlNoError(t, err)
			if wire != tt.wantWire {
				t.Errorf("request = %s\nwant      %s", wire, tt.wantWire)
			}
			if tt.want != nil && !reflect.DeepEqual(got, tt.want) {
				t.Errorf("result = %#v\nwant %#v", got, tt.want)
			}
		})
	}
}

func TestProtocolGetContextUsageFullResponse(t *testing.T) {
	got, _, err := runControlCall(t, func(ctx context.Context, p *Protocol) (any, error) {
		return p.GetContextUsage(ctx, ContextUsageOptions{Detail: ContextUsageDetailFull})
	}, func(m *controlMockTransport, id string) {
		var response any
		_ = json.Unmarshal([]byte(cliContextUsageResponse), &response)
		m.injectResponse(id, response)
	})
	assertControlNoError(t, err)
	usage := got.(*ContextUsage)

	if len(usage.Categories) != 3 || *usage.Categories[0].ID != "system_prompt" ||
		usage.Categories[1].Kind != ContextUsageCategoryKindDeferred || !*usage.Categories[1].IsDeferred ||
		usage.Categories[2].ID != nil {
		t.Errorf("categories = %#v", usage.Categories)
	}
	if usage.TotalTokens != 20000 || usage.MaxTokens != 200000 || usage.Percentage != 10 || usage.Model != "claude-opus-4-7" {
		t.Errorf("totals = %d %d %v %s", usage.TotalTokens, usage.MaxTokens, usage.Percentage, usage.Model)
	}
	if usage.GridRows[0][0].SquareFullness != 1 || usage.MemoryFiles[0].Tokens != 812 ||
		*usage.McpTools[0].IsLoaded || usage.McpInstructions[0].ServerName != "github" ||
		*usage.Agents[0].Path != "/repo/.claude/agents/reviewer.md" {
		t.Errorf("parts = %#v", usage)
	}
	if usage.SlashCommands.IncludedCommands != 10 || usage.Skills.SkillFrontmatter[0].Name != "pdf" ||
		*usage.AutoCompactThreshold != 167000 || !usage.IsAutoCompactEnabled {
		t.Errorf("commands/skills = %#v %#v", usage.SlashCommands, usage.Skills)
	}
	if usage.MessageBreakdown.ToolCallsByType[0].ResultTokens != 180 || usage.APIUsage.CacheReadInputTokens != 10240 {
		t.Errorf("breakdown/apiUsage = %#v %#v", usage.MessageBreakdown, usage.APIUsage)
	}
}

func TestProtocolSessionControlErrors(t *testing.T) {
	t.Run("cli error", func(t *testing.T) {
		_, _, err := runControlCall(t, func(ctx context.Context, p *Protocol) (any, error) {
			return p.GetTaskOutput(ctx, "nope")
		}, func(m *controlMockTransport, id string) { m.injectErrorResponse(id, "Unknown task: nope") })
		if err == nil || !strings.Contains(err.Error(), "Unknown task: nope") {
			t.Errorf("error = %v", err)
		}
	})

	effort := shared.EffortLow
	local := []struct {
		name string
		call func(ctx context.Context, p *Protocol) error
		want string
	}{
		{"empty server name", func(ctx context.Context, p *Protocol) error {
			_, err := p.McpAuthenticate(ctx, "", McpAuthenticateOptions{})
			return err
		}, "server name is empty"},
		{"empty callback url", func(ctx context.Context, p *Protocol) error {
			return p.McpSubmitOAuthCallbackURL(ctx, "s", "")
		}, "callback url is empty"},
		{"empty clear auth server", func(ctx context.Context, p *Protocol) error {
			return p.McpClearAuth(ctx, "")
		}, "server name is empty"},
		{"empty task id", func(ctx context.Context, p *Protocol) error {
			_, err := p.GetTaskOutput(ctx, "")
			return err
		}, "task id is empty"},
		{"set and cleared", func(ctx context.Context, p *Protocol) error {
			return p.ApplyFlagSettings(ctx, FlagSettings{EffortLevel: &effort, Clear: []string{"effortLevel"}})
		}, `"effortLevel" is both set and cleared`},
		{"set twice", func(ctx context.Context, p *Protocol) error {
			return p.ApplyFlagSettings(ctx, FlagSettings{
				EffortLevel: &effort,
				Extra:       map[string]json.RawMessage{"effortLevel": json.RawMessage(`"high"`)},
			})
		}, `"effortLevel" is set twice`},
	}
	for _, tt := range local {
		t.Run(tt.name, func(t *testing.T) {
			transport := newControlMockTransport()
			protocol := NewProtocol(transport)
			err := tt.call(context.Background(), protocol)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("error = %v, want one containing %q", err, tt.want)
			}
			if n := transport.getWriteCount(); n != 0 {
				t.Errorf("%d requests written, want none", n)
			}
		})
	}
}

func TestInitializeSendsPerTaskStopAffordance(t *testing.T) {
	for _, declared := range []bool{true, false} {
		ctx, cancel := setupControlTestContext(t, 5*time.Second)
		transport := newControlMockTransport()
		protocol := NewProtocol(transport, WithPerTaskStopAffordance(declared))
		assertControlNoError(t, protocol.Start(ctx))

		go func() {
			req, ok := transport.waitForFirstWrite(time.Now().Add(4 * time.Second))
			if ok {
				transport.injectResponse(req.RequestID, map[string]any{})
			}
		}()
		_, err := protocol.Initialize(ctx)
		assertControlNoError(t, err)

		req, _ := transport.waitForFirstWrite(time.Now())
		body := req.Request.(map[string]any)
		value, present := body["perTaskStopAffordance"]
		if declared && value != true {
			t.Errorf("declared: perTaskStopAffordance = %v, want true", value)
		}
		if !declared && present {
			t.Errorf("not declared: perTaskStopAffordance present (%v), want absent", value)
		}
		_ = protocol.Close()
		cancel()
	}
}

// runControlCall runs call against a started protocol, answers its control
// request with respond and returns the call's result and the request body.
func runControlCall(
	t *testing.T,
	call func(ctx context.Context, p *Protocol) (any, error),
	respond func(m *controlMockTransport, requestID string),
) (any, string, error) {
	t.Helper()
	ctx, cancel := setupControlTestContext(t, 5*time.Second)
	defer cancel()

	transport := newControlMockTransport()
	protocol := NewProtocol(transport)
	assertControlNoError(t, protocol.Start(ctx))
	defer func() { _ = protocol.Close() }()

	wire := make(chan string, 1)
	go func() {
		data, ok := transport.waitForWrite(time.Now().Add(4*time.Second), func([]byte) bool { return true })
		if !ok {
			wire <- ""
			return
		}
		var raw struct {
			RequestID string          `json:"request_id"`
			Request   json.RawMessage `json:"request"`
		}
		_ = json.Unmarshal(data, &raw)
		wire <- string(raw.Request)
		respond(transport, raw.RequestID)
	}()

	got, err := call(ctx, protocol)
	return got, <-wire, err
}

func schemePtr(s McpRedirectScheme) *McpRedirectScheme { return &s }

func intPtr(i int) *int { return &i }
