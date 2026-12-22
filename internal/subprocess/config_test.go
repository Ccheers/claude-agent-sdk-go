package subprocess

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/severity1/claude-agent-sdk-go/internal/shared"
)

// TestTransportEnvironmentSetup tests environment variable and platform compatibility
func TestTransportEnvironmentSetup(t *testing.T) {
	ctx, cancel := setupTransportTestContext(t, 10*time.Second)
	defer cancel()

	transport := setupTransportForTest(t, newTransportMockCLIWithOptions(t, WithEnvironmentCheck()))
	defer disconnectTransportSafely(t, transport)

	// Connection should succeed with proper environment setup
	connectTransportSafely(ctx, t, transport)
	assertTransportConnected(t, transport, true)

	err := transport.Interrupt(ctx)
	assertNoTransportError(t, err)
}

// TestSubprocessEnvironmentVariables tests environment variable passing to subprocess
func TestSubprocessEnvironmentVariables(t *testing.T) {
	// Following client_test.go patterns for test organization
	setupSubprocessTestContext := func(t *testing.T) (context.Context, context.CancelFunc) {
		t.Helper()
		return context.WithTimeout(context.Background(), 5*time.Second)
	}

	tests := []struct {
		name      string
		parentEnv map[string]string
		options   *shared.Options
		validate  func(t *testing.T, env []string)
	}{
		{
			// Python #732: a nested SDK run must not inherit the CLI's guard variable.
			name:      "inherited_claudecode_dropped",
			parentEnv: map[string]string{"CLAUDECODE": "1"},
			options:   &shared.Options{},
			validate: func(t *testing.T, env []string) {
				assertEnvNotContainsKey(t, env, "CLAUDECODE")
			},
		},
		{
			name:      "explicit_claudecode_kept",
			parentEnv: map[string]string{"CLAUDECODE": "1"},
			options:   &shared.Options{ExtraEnv: map[string]string{"CLAUDECODE": "1"}},
			validate: func(t *testing.T, env []string) {
				assertEnvLastValue(t, env, "CLAUDECODE", "1")
			},
		},
		{
			name:    "sdk_version_set",
			options: &shared.Options{},
			validate: func(t *testing.T, env []string) {
				assertEnvLastValue(t, env, "CLAUDE_AGENT_SDK_VERSION", shared.SDKVersion)
			},
		},
		{
			name:    "sdk_version_not_overridable",
			options: &shared.Options{ExtraEnv: map[string]string{"CLAUDE_AGENT_SDK_VERSION": "0.0.0"}},
			validate: func(t *testing.T, env []string) {
				assertEnvLastValue(t, env, "CLAUDE_AGENT_SDK_VERSION", shared.SDKVersion)
			},
		},
		{
			// Python #686: the SDK entrypoint replaces an inherited value.
			name:      "inherited_entrypoint_replaced",
			parentEnv: map[string]string{"CLAUDE_CODE_ENTRYPOINT": "x"},
			options:   &shared.Options{},
			validate: func(t *testing.T, env []string) {
				assertEnvLastValue(t, env, "CLAUDE_CODE_ENTRYPOINT", "sdk-go")
			},
		},
		{
			name:      "extra_env_entrypoint_wins",
			parentEnv: map[string]string{"CLAUDE_CODE_ENTRYPOINT": "x"},
			options:   &shared.Options{ExtraEnv: map[string]string{"CLAUDE_CODE_ENTRYPOINT": "custom"}},
			validate: func(t *testing.T, env []string) {
				assertEnvLastValue(t, env, "CLAUDE_CODE_ENTRYPOINT", "custom")
			},
		},
		{
			name: "custom_env_vars_passed",
			options: &shared.Options{
				ExtraEnv: map[string]string{
					"TEST_VAR": "test_value",
					"DEBUG":    "1",
				},
			},
			validate: func(t *testing.T, env []string) {
				assertEnvContains(t, env, "TEST_VAR=test_value")
				assertEnvContains(t, env, "DEBUG=1")
				assertEnvContains(t, env, "CLAUDE_CODE_ENTRYPOINT=sdk-go")
			},
		},
		{
			name: "system_env_preserved",
			options: &shared.Options{
				ExtraEnv: map[string]string{"CUSTOM": "value"},
			},
			validate: func(t *testing.T, env []string) {
				// Verify system environment is preserved by checking for common env vars
				// Don't rely on PATH alone since it might have platform-specific casing
				systemEnvFound := false
				expectedEnvVars := []string{"PATH", "Path", "HOME", "USERPROFILE", "USER", "USERNAME"}

				for _, expectedVar := range expectedEnvVars {
					if os.Getenv(expectedVar) != "" {
						// Check if this env var exists in the subprocess environment
						for _, envVar := range env {
							if strings.HasPrefix(strings.ToUpper(envVar), strings.ToUpper(expectedVar)+"=") {
								systemEnvFound = true
								break
							}
						}
						if systemEnvFound {
							break
						}
					}
				}

				if !systemEnvFound {
					// Show first few env vars for debugging, but limit to avoid log spam
					envSample := env
					if len(envSample) > 5 {
						envSample = env[:5]
					}
					t.Errorf("Expected system environment to be preserved. System env has PATH=%q, subprocess env sample: %v",
						os.Getenv("PATH"), envSample)
				}

				assertEnvContains(t, env, "CUSTOM=value")
				assertEnvContains(t, env, "CLAUDE_CODE_ENTRYPOINT=sdk-go")
			},
		},
		{
			name:      "inherited_prefix_dropped",
			parentEnv: map[string]string{"SDKTEST_GATEWAY_KEY": "k", "SDKTEST_GATEWAY_URL": "u", "SDKTESTKEEP": "1"},
			options:   &shared.Options{DropInheritedEnvPrefixes: []string{"SDKTEST_"}},
			validate: func(t *testing.T, env []string) {
				assertEnvNotContainsKey(t, env, "SDKTEST_GATEWAY_KEY")
				assertEnvNotContainsKey(t, env, "SDKTEST_GATEWAY_URL")
				assertEnvContains(t, env, "SDKTESTKEEP=1")
			},
		},
		{
			name:      "inherited_name_dropped",
			parentEnv: map[string]string{"SDKTEST_TOKEN": "t", "SDKTEST_TOKEN_FILE": "f"},
			options:   &shared.Options{DropInheritedEnv: []string{"SDKTEST_TOKEN"}},
			validate: func(t *testing.T, env []string) {
				assertEnvNotContainsKey(t, env, "SDKTEST_TOKEN")
				assertEnvContains(t, env, "SDKTEST_TOKEN_FILE=f")
			},
		},
		{
			// The filter covers inherited variables only: an explicit one stays.
			name:      "explicit_env_survives_filter",
			parentEnv: map[string]string{"SDKTEST_GATEWAY_KEY": "inherited"},
			options: &shared.Options{
				DropInheritedEnvPrefixes: []string{"SDKTEST_"},
				DropInheritedEnv:         []string{"SDKTEST_GATEWAY_KEY"},
				ExtraEnv:                 map[string]string{"SDKTEST_GATEWAY_KEY": "explicit"},
			},
			validate: func(t *testing.T, env []string) {
				assertEnvContains(t, env, "SDKTEST_GATEWAY_KEY=explicit")
				for _, e := range env {
					if e == "SDKTEST_GATEWAY_KEY=inherited" {
						t.Errorf("Environment still contains the inherited %s", e)
					}
				}
			},
		},
		{
			// Variables the SDK sets itself are not inherited, so they stay.
			// The prefixes spare CLAUDE_SDK_TEST_*, which selects the mock CLI.
			name:      "sdk_vars_survive_filter",
			parentEnv: map[string]string{"CLAUDE_CODE_ENTRYPOINT": "x", "CLAUDE_CODE_SDKTEST": "1", "CLAUDE_AGENT_SDK_VERSION": "0.0.0"},
			options: &shared.Options{
				DropInheritedEnvPrefixes: []string{"CLAUDE_CODE_", "CLAUDE_AGENT_"},
				EnableFileCheckpointing:  true,
			},
			validate: func(t *testing.T, env []string) {
				assertEnvNotContainsKey(t, env, "CLAUDE_CODE_SDKTEST")
				assertEnvContains(t, env, "CLAUDE_CODE_ENTRYPOINT=sdk-go")
				assertEnvContains(t, env, "CLAUDE_CODE_ENABLE_SDK_FILE_CHECKPOINTING=true")
				assertEnvContains(t, env, "CLAUDE_AGENT_SDK_VERSION="+shared.SDKVersion)
				for _, e := range env {
					if e == "CLAUDE_CODE_ENTRYPOINT=x" {
						t.Errorf("Environment still contains the inherited %s", e)
					}
				}
			},
		},
		{
			name: "nil_extra_env_works",
			options: &shared.Options{
				ExtraEnv: nil,
			},
			validate: func(t *testing.T, env []string) {
				assertEnvContains(t, env, "CLAUDE_CODE_ENTRYPOINT=sdk-go")
			},
		},
		{
			name: "empty_extra_env_works",
			options: &shared.Options{
				ExtraEnv: map[string]string{},
			},
			validate: func(t *testing.T, env []string) {
				assertEnvContains(t, env, "CLAUDE_CODE_ENTRYPOINT=sdk-go")
			},
		},
		{
			name: "proxy_configuration_example",
			options: &shared.Options{
				ExtraEnv: map[string]string{
					"HTTP_PROXY":  "http://proxy.example.com:8080",
					"HTTPS_PROXY": "http://proxy.example.com:8080",
					"NO_PROXY":    "localhost,127.0.0.1",
				},
			},
			validate: func(t *testing.T, env []string) {
				assertEnvContains(t, env, "HTTP_PROXY=http://proxy.example.com:8080")
				assertEnvContains(t, env, "HTTPS_PROXY=http://proxy.example.com:8080")
				assertEnvContains(t, env, "NO_PROXY=localhost,127.0.0.1")
				assertEnvContains(t, env, "CLAUDE_CODE_ENTRYPOINT=sdk-go")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for key, value := range tt.parentEnv {
				t.Setenv(key, value)
			}
			ctx, cancel := setupSubprocessTestContext(t)
			defer cancel()

			transport := New(newTransportMockCLI(t), tt.options, "sdk-go")
			defer func() {
				if transport.IsConnected() {
					_ = transport.Close()
				}
			}()

			err := transport.Connect(ctx)
			assertNoTransportError(t, err)

			if transport.cmd != nil && transport.cmd.Env != nil {
				tt.validate(t, transport.cmd.Env)
			} else {
				t.Error("Expected command environment to be set")
			}
		})
	}
}

// TestEnvEntryDropped pins how the inherited-environment filter matches names.
func TestEnvEntryDropped(t *testing.T) {
	tests := []struct {
		name     string
		goos     string
		entry    string
		prefixes []string
		names    []string
		want     bool
	}{
		{"no_filter", "linux", "ANTHROPIC_API_KEY=k", nil, nil, false},
		{"prefix_match", "linux", "ANTHROPIC_API_KEY=k", []string{"ANTHROPIC_"}, nil, true},
		{"prefix_must_lead_the_name", "linux", "MY_ANTHROPIC_KEY=k", []string{"ANTHROPIC_"}, nil, false},
		{"prefix_not_matched_in_value", "linux", "OTHER=ANTHROPIC_x", []string{"ANTHROPIC_"}, nil, false},
		{"name_match", "linux", "HTTPS_PROXY=http://p", nil, []string{"HTTPS_PROXY"}, true},
		{"name_is_exact", "linux", "HTTPS_PROXY_EXTRA=1", nil, []string{"HTTPS_PROXY"}, false},
		{"case_sensitive_off_windows", "linux", "https_proxy=http://p", nil, []string{"HTTPS_PROXY"}, false},
		{"windows_ignores_case_name", "windows", "Https_Proxy=http://p", nil, []string{"HTTPS_PROXY"}, true},
		{"windows_ignores_case_prefix", "windows", "Anthropic_Api_Key=k", []string{"anthropic_"}, nil, true},
		{"empty_prefix_matches_nothing", "linux", "PATH=/bin", []string{""}, nil, false},
		{"empty_value", "linux", "ANTHROPIC_API_KEY=", []string{"ANTHROPIC_"}, nil, true},
		{"windows_drive_entry_kept", "windows", "=C:=C:\\dir", []string{"C"}, []string{"C:"}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := envEntryDropped(tt.goos, tt.entry, tt.prefixes, tt.names); got != tt.want {
				t.Errorf("envEntryDropped(%q, %q, %v, %v) = %v, want %v",
					tt.goos, tt.entry, tt.prefixes, tt.names, got, tt.want)
			}
		})
	}
}

// TestTransportWorkingDirectory tests that working directory is set via exec.Cmd.Dir
func TestTransportWorkingDirectory(t *testing.T) {
	ctx, cancel := setupTransportTestContext(t, 5*time.Second)
	defer cancel()

	tests := []struct {
		name     string
		setup    func() *Transport
		validate func(*testing.T, *Transport)
	}{
		{
			name: "working_directory_set_via_cmd_dir",
			setup: func() *Transport {
				cwd := t.TempDir()
				options := &shared.Options{
					Cwd: &cwd,
				}
				return New(newTransportMockCLI(t), options, "sdk-go")
			},
			validate: func(t *testing.T, transport *Transport) {
				t.Helper()
				if transport.cmd == nil {
					t.Fatal("Expected command to be initialized after Connect()")
				}
				expectedCwd := *transport.options.Cwd
				if transport.cmd.Dir != expectedCwd {
					t.Errorf("Expected cmd.Dir to be %s, got %s", expectedCwd, transport.cmd.Dir)
				}
			},
		},
		{
			name: "no_working_directory_when_cwd_nil",
			setup: func() *Transport {
				options := &shared.Options{
					Cwd: nil,
				}
				return New(newTransportMockCLI(t), options, "sdk-go")
			},
			validate: func(t *testing.T, transport *Transport) {
				t.Helper()
				if transport.cmd == nil {
					t.Fatal("Expected command to be initialized after Connect()")
				}
				if transport.cmd.Dir != "" {
					t.Errorf("Expected cmd.Dir to be empty when Cwd is nil, got %s", transport.cmd.Dir)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			transport := tt.setup()
			defer disconnectTransportSafely(t, transport)

			// Connect to initialize the command
			err := transport.Connect(ctx)
			assertNoTransportError(t, err)

			// Validate working directory was set correctly via cmd.Dir
			tt.validate(t, transport)
		})
	}
}

// TestTransportMcpServerConfiguration tests MCP server config file generation
func TestTransportMcpServerConfiguration(t *testing.T) {
	// Generous timeout: 6 subtests share this context, and each spawns the
	// test binary as mock CLI. Under -race that's slower than the legacy
	// bash fixture, so the budget needs headroom to avoid late-subtest
	// timeouts.
	ctx, cancel := setupTransportTestContext(t, 30*time.Second)
	defer cancel()

	tests := []struct {
		name     string
		setup    func() *Transport
		validate func(*testing.T, *Transport)
	}{
		{
			name: "mcp_config_file_generated",
			setup: func() *Transport {
				mcpServers := map[string]shared.McpServerConfig{
					"test-server": &shared.McpStdioServerConfig{
						Type:    shared.McpServerTypeStdio,
						Command: "node",
						Args:    []string{"test-server.js"},
						Env:     map[string]string{"TEST_VAR": "test_value"},
					},
				}
				options := &shared.Options{
					McpServers: mcpServers,
				}
				return New(newTransportMockCLI(t), options, "sdk-go")
			},
			validate: func(t *testing.T, transport *Transport) {
				t.Helper()
				if transport.mcpConfigPath == "" {
					t.Fatal("Expected MCP config file to be generated")
				}

				// Read and verify the generated config file
				configData, err := os.ReadFile(transport.mcpConfigPath)
				if err != nil {
					t.Fatalf("Failed to read MCP config file: %v", err)
				}

				// Verify it's valid JSON
				var config map[string]interface{}
				if err := json.Unmarshal(configData, &config); err != nil {
					t.Fatalf("MCP config is not valid JSON: %v", err)
				}

				// Verify structure
				mcpServers, ok := config["mcpServers"].(map[string]interface{})
				if !ok {
					t.Fatal("MCP config missing 'mcpServers' key")
				}

				testServer, ok := mcpServers["test-server"].(map[string]interface{})
				if !ok {
					t.Fatal("MCP config missing 'test-server'")
				}

				if testServer["command"] != "node" {
					t.Errorf("Expected command 'node', got %v", testServer["command"])
				}
			},
		},
		{
			name: "mcp_config_file_cleaned_up",
			setup: func() *Transport {
				mcpServers := map[string]shared.McpServerConfig{
					"cleanup-test": &shared.McpStdioServerConfig{
						Type:    shared.McpServerTypeStdio,
						Command: "echo",
						Args:    []string{"test"},
					},
				}
				options := &shared.Options{
					McpServers: mcpServers,
				}
				return New(newTransportMockCLI(t), options, "sdk-go")
			},
			validate: func(t *testing.T, transport *Transport) {
				t.Helper()
				if transport.mcpConfigPath == "" {
					t.Fatal("Expected MCP config file to be generated")
				}

				configPath := transport.mcpConfigPath

				// Verify file exists while transport is connected
				if _, err := os.Stat(configPath); os.IsNotExist(err) {
					t.Error("MCP config file should exist while transport is connected")
				}

				// Close transport and verify cleanup
				if err := transport.Close(); err != nil {
					t.Errorf("Failed to close transport: %v", err)
				}

				// Verify file is deleted after cleanup
				if _, err := os.Stat(configPath); !os.IsNotExist(err) {
					t.Error("MCP config file should be deleted after transport Close()")
				}
			},
		},
		{
			name: "no_mcp_config_when_servers_empty",
			setup: func() *Transport {
				options := &shared.Options{
					McpServers: nil,
				}
				return New(newTransportMockCLI(t), options, "sdk-go")
			},
			validate: func(t *testing.T, transport *Transport) {
				t.Helper()
				if transport.mcpConfigPath != "" {
					t.Error("MCP config file should not be generated when McpServers is empty")
				}
			},
		},
		{
			name: "stdio_alwaysLoad_propagates_to_config_file",
			setup: func() *Transport {
				mcpServers := map[string]shared.McpServerConfig{
					"always-loaded": &shared.McpStdioServerConfig{
						Type:       shared.McpServerTypeStdio,
						Command:    "node",
						AlwaysLoad: true,
					},
					"deferred": &shared.McpStdioServerConfig{
						Type:    shared.McpServerTypeStdio,
						Command: "node",
					},
				}
				options := &shared.Options{McpServers: mcpServers}
				return New(newTransportMockCLI(t), options, "sdk-go")
			},
			validate: func(t *testing.T, transport *Transport) {
				t.Helper()
				if transport.mcpConfigPath == "" {
					t.Fatal("Expected MCP config file to be generated")
				}
				configData, err := os.ReadFile(transport.mcpConfigPath)
				if err != nil {
					t.Fatalf("Failed to read MCP config file: %v", err)
				}
				var config map[string]interface{}
				if err := json.Unmarshal(configData, &config); err != nil {
					t.Fatalf("MCP config is not valid JSON: %v", err)
				}
				servers := config["mcpServers"].(map[string]interface{})

				always := servers["always-loaded"].(map[string]interface{})
				if always["alwaysLoad"] != true {
					t.Errorf("Expected alwaysLoad=true on always-loaded server, got %v", always["alwaysLoad"])
				}

				deferred := servers["deferred"].(map[string]interface{})
				if _, present := deferred["alwaysLoad"]; present {
					t.Errorf("Expected alwaysLoad to be omitted when false, got %v", deferred["alwaysLoad"])
				}
			},
		},
		{
			name: "sdk_alwaysLoad_propagates_to_config_file",
			setup: func() *Transport {
				mcpServers := map[string]shared.McpServerConfig{
					"sdk-server": &shared.McpSdkServerConfig{
						Type:       shared.McpServerTypeSdk,
						Name:       "sdk-server",
						AlwaysLoad: true,
					},
					"sdk-deferred": &shared.McpSdkServerConfig{
						Type: shared.McpServerTypeSdk,
						Name: "sdk-deferred",
					},
				}
				options := &shared.Options{McpServers: mcpServers}
				return New(newTransportMockCLI(t), options, "sdk-go")
			},
			validate: func(t *testing.T, transport *Transport) {
				t.Helper()
				if transport.mcpConfigPath == "" {
					t.Fatal("Expected MCP config file to be generated")
				}
				configData, err := os.ReadFile(transport.mcpConfigPath)
				if err != nil {
					t.Fatalf("Failed to read MCP config file: %v", err)
				}
				var config map[string]interface{}
				if err := json.Unmarshal(configData, &config); err != nil {
					t.Fatalf("MCP config is not valid JSON: %v", err)
				}
				servers := config["mcpServers"].(map[string]interface{})

				always := servers["sdk-server"].(map[string]interface{})
				if always["alwaysLoad"] != true {
					t.Errorf("Expected alwaysLoad=true on sdk-server, got %v", always["alwaysLoad"])
				}
				if always["type"] != string(shared.McpServerTypeSdk) {
					t.Errorf("Expected type=%q, got %v", shared.McpServerTypeSdk, always["type"])
				}

				deferred := servers["sdk-deferred"].(map[string]interface{})
				if _, present := deferred["alwaysLoad"]; present {
					t.Errorf("Expected alwaysLoad to be omitted when false, got %v", deferred["alwaysLoad"])
				}
			},
		},
		{
			name: "mcp_config_added_to_extra_args",
			setup: func() *Transport {
				mcpServers := map[string]shared.McpServerConfig{
					"args-test": &shared.McpStdioServerConfig{
						Type:    shared.McpServerTypeStdio,
						Command: "test",
					},
				}
				options := &shared.Options{
					McpServers: mcpServers,
					ExtraArgs:  map[string]*string{"existing": stringPtr("value")},
				}
				return New(newTransportMockCLI(t), options, "sdk-go")
			},
			validate: func(t *testing.T, transport *Transport) {
				t.Helper()
				// Verify the command includes --mcp-config flag
				if transport.cmd == nil {
					t.Fatal("Expected command to be initialized")
				}

				cmdStr := strings.Join(transport.cmd.Args, " ")
				if !strings.Contains(cmdStr, "--mcp-config") {
					t.Errorf("Expected command to contain --mcp-config flag, got: %s", cmdStr)
				}

				// Verify original ExtraArgs was not mutated
				if transport.options.ExtraArgs["mcp-config"] != nil {
					t.Error("Original options.ExtraArgs should not be mutated")
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			transport := tt.setup()
			// Note: cleanup is handled in the validate function for cleanup test
			if tt.name != "mcp_config_file_cleaned_up" {
				defer disconnectTransportSafely(t, transport)
			}

			// Connect to trigger MCP config generation
			err := transport.Connect(ctx)
			assertNoTransportError(t, err)

			// Run validation
			tt.validate(t, transport)
		})
	}
}

// assertEnvContains checks if environment slice contains a key=value pair
func assertEnvContains(t *testing.T, env []string, expected string) {
	t.Helper()
	for _, e := range env {
		if e == expected {
			return
		}
	}
	t.Errorf("Environment missing %s. Available: %v", expected, env)
}

// assertEnvNotContainsKey checks that no entry in env sets key
func assertEnvNotContainsKey(t *testing.T, env []string, key string) {
	t.Helper()
	for _, e := range env {
		if strings.HasPrefix(e, key+"=") {
			t.Errorf("Environment contains %s, expected it to be absent", e)
		}
	}
}

// assertEnvLastValue checks the last entry for key, which is the value exec uses
func assertEnvLastValue(t *testing.T, env []string, key, expected string) {
	t.Helper()
	found := false
	last := ""
	for _, e := range env {
		if strings.HasPrefix(e, key+"=") {
			found = true
			last = strings.TrimPrefix(e, key+"=")
		}
	}
	if !found {
		t.Errorf("Environment missing key %s", key)
		return
	}
	if last != expected {
		t.Errorf("Expected last %s=%q, got %q", key, expected, last)
	}
}

func stringPtr(s string) *string {
	return &s
}

// TestConnectFailsOnUnreadableSettingsWithSandbox pins that a WithSettings
// value WithSandbox cannot merge into fails Connect instead of being dropped.
func TestConnectFailsOnUnreadableSettingsWithSandbox(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "absent.json")
	enabled := true
	transport := New("/nonexistent/claude", &shared.Options{
		Settings: &missing,
		Sandbox:  &shared.SandboxSettings{Enabled: &enabled},
	}, "sdk-go")
	err := transport.Connect(context.Background())
	var connErr *shared.ConnectionError
	if !errors.As(err, &connErr) || !strings.Contains(err.Error(), "failed to load settings") {
		t.Fatalf("Connect error = %v, want a ConnectionError about settings", err)
	}
	if transport.IsConnected() {
		t.Error("transport is connected after the failure")
	}
}

// TestGenerateMcpConfigFileRemoteServerAuth pins the CLI keys of the oauth
// and headersHelper fields of SSE and HTTP servers.
func TestGenerateMcpConfigFileRemoteServerAuth(t *testing.T) {
	transport := New("/usr/bin/claude", &shared.Options{McpServers: map[string]shared.McpServerConfig{
		"linear": &shared.McpHTTPServerConfig{
			Type:          shared.McpServerTypeHTTP,
			URL:           "https://mcp.linear.app/mcp",
			HeadersHelper: "/usr/local/bin/linear-token",
			OAuth: &shared.McpOAuthConfig{
				ClientID:              "client-1",
				CallbackPort:          53682,
				AuthServerMetadataURL: "https://auth.linear.app/.well-known/oauth-authorization-server",
				Scopes:                "read write",
			},
		},
		"events": &shared.McpSSEServerConfig{
			Type:  shared.McpServerTypeSSE,
			URL:   "https://events.example.com/sse",
			OAuth: &shared.McpOAuthConfig{ClientID: "client-2"},
		},
		"plain": &shared.McpHTTPServerConfig{Type: shared.McpServerTypeHTTP, URL: "https://x.example.com/mcp"},
	}}, "sdk-go")
	path, err := transport.generateMcpConfigFile()
	if err != nil {
		t.Fatalf("generateMcpConfigFile: %v", err)
	}
	defer transport.cleanup()

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var got, want map[string]any
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	_ = json.Unmarshal([]byte(`{"mcpServers":{
		"linear":{"type":"http","url":"https://mcp.linear.app/mcp","headersHelper":"/usr/local/bin/linear-token",
			"oauth":{"clientId":"client-1","callbackPort":53682,
				"authServerMetadataUrl":"https://auth.linear.app/.well-known/oauth-authorization-server","scopes":"read write"}},
		"events":{"type":"sse","url":"https://events.example.com/sse","oauth":{"clientId":"client-2"}},
		"plain":{"type":"http","url":"https://x.example.com/mcp"}}}`), &want)
	if !reflect.DeepEqual(got, want) {
		t.Errorf("config = %s", data)
	}
}

// mcpConfigTestServers is one remote server whose headers carry a token, the
// reason the config file must be private and must not outlive the transport.
func mcpConfigTestServers() map[string]shared.McpServerConfig {
	return map[string]shared.McpServerConfig{
		"tools": &shared.McpHTTPServerConfig{
			Type:    shared.McpServerTypeHTTP,
			URL:     "http://127.0.0.1:1/mcp",
			Headers: map[string]string{"x-token": "secret"},
		},
	}
}

// TestMcpConfigPath pins where the MCP config file is written when the caller
// names a path, its permissions, and that the transport removes it.
func TestMcpConfigPath(t *testing.T) {
	path := filepath.Join(t.TempDir(), "mcp.json")
	// A stale, world-readable file at the path is replaced, not reused.
	if err := os.WriteFile(path, []byte("stale"), 0o644); err != nil { //nolint:gosec // G306: the test needs a loose mode
		t.Fatal(err)
	}
	transport := New("/usr/bin/claude", &shared.Options{
		McpServers:    mcpConfigTestServers(),
		McpConfigPath: &path,
	}, "sdk-go")

	opts, err := transport.prepareMcpConfig()
	if err != nil {
		t.Fatalf("prepareMcpConfig: %v", err)
	}
	if got := opts.ExtraArgs["mcp-config"]; got == nil || *got != path {
		t.Fatalf("--mcp-config = %v, want %q", got, path)
	}

	data, err := os.ReadFile(path) //nolint:gosec // G304: path is under t.TempDir
	if err != nil {
		t.Fatal(err)
	}
	var config struct {
		McpServers map[string]struct {
			Headers map[string]string `json:"headers"`
		} `json:"mcpServers"`
	}
	if err := json.Unmarshal(data, &config); err != nil {
		t.Fatalf("config is not valid JSON: %v (%s)", err, data)
	}
	if got := config.McpServers["tools"].Headers["x-token"]; got != "secret" {
		t.Errorf("headers x-token = %q, want %q", got, "secret")
	}
	if runtime.GOOS != windowsOS {
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if mode := info.Mode().Perm(); mode != 0o600 {
			t.Errorf("file mode = %o, want 600", mode)
		}
	}

	transport.cleanup()
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Errorf("config file still exists after cleanup (stat error: %v)", err)
	}
}

// TestMcpConfigPathRelative pins that a relative path reaches the CLI as an
// absolute one: the CLI runs in Options.Cwd, not in this process's directory.
func TestMcpConfigPathRelative(t *testing.T) {
	dir := t.TempDir()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Chdir(wd) }()

	rel := "mcp.json"
	transport := New("/usr/bin/claude", &shared.Options{
		McpServers:    mcpConfigTestServers(),
		McpConfigPath: &rel,
	}, "sdk-go")
	opts, err := transport.prepareMcpConfig()
	if err != nil {
		t.Fatalf("prepareMcpConfig: %v", err)
	}
	defer transport.cleanup()

	got := opts.ExtraArgs["mcp-config"]
	if got == nil || !filepath.IsAbs(*got) || filepath.Base(*got) != rel {
		t.Fatalf("--mcp-config = %v, want an absolute path to %s", got, rel)
	}
	if _, err := os.Stat(*got); err != nil {
		t.Errorf("config file not written at %s: %v", *got, err)
	}
}

// TestMcpConfigPathErrors pins that a path that cannot be created fails the
// connection and that a path without servers writes nothing.
func TestMcpConfigPathErrors(t *testing.T) {
	t.Run("missing_directory", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "absent", "mcp.json")
		transport := New("/usr/bin/claude", &shared.Options{
			McpServers:    mcpConfigTestServers(),
			McpConfigPath: &path,
		}, "sdk-go")
		if _, err := transport.prepareMcpConfig(); err == nil {
			transport.cleanup()
			t.Fatal("prepareMcpConfig() error = nil, want an error for a missing directory")
		}
	})

	t.Run("no_servers_writes_nothing", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "mcp.json")
		transport := New("/usr/bin/claude", &shared.Options{McpConfigPath: &path}, "sdk-go")
		opts, err := transport.prepareMcpConfig()
		if err != nil {
			t.Fatalf("prepareMcpConfig: %v", err)
		}
		if _, ok := opts.ExtraArgs["mcp-config"]; ok {
			t.Error("--mcp-config set without MCP servers")
		}
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Errorf("config file written without MCP servers (stat error: %v)", err)
		}
	})
}

// TestMcpConfigFileRemoved pins that the transport removes the MCP config
// file it wrote, for the default temporary file and for a caller's path,
// both on Close and when Connect fails after writing it.
func TestMcpConfigFileRemoved(t *testing.T) {
	assertGone := func(t *testing.T, path string) {
		t.Helper()
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Errorf("config file %s still exists (stat error: %v)", path, err)
		}
	}

	t.Run("default_temp_file_on_close", func(t *testing.T) {
		ctx, cancel := setupTransportTestContext(t, 10*time.Second)
		defer cancel()
		transport := New(newTransportMockCLI(t), &shared.Options{McpServers: mcpConfigTestServers()}, "sdk-go")
		connectTransportSafely(ctx, t, transport)
		if transport.mcpConfigPath == "" {
			t.Fatal("no MCP config file after Connect")
		}
		path := transport.mcpConfigPath
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("config file missing while connected: %v", err)
		}
		if err := transport.Close(); err != nil {
			t.Fatalf("Close: %v", err)
		}
		assertGone(t, path)
	})

	t.Run("caller_path_on_close", func(t *testing.T) {
		ctx, cancel := setupTransportTestContext(t, 10*time.Second)
		defer cancel()
		path := filepath.Join(t.TempDir(), "mcp.json")
		transport := New(newTransportMockCLI(t), &shared.Options{
			McpServers:    mcpConfigTestServers(),
			McpConfigPath: &path,
		}, "sdk-go")
		connectTransportSafely(ctx, t, transport)
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("config file missing while connected: %v", err)
		}
		if err := transport.Close(); err != nil {
			t.Fatalf("Close: %v", err)
		}
		assertGone(t, path)
	})

	t.Run("caller_removes_after_handshake", func(t *testing.T) {
		ctx, cancel := setupTransportTestContext(t, 10*time.Second)
		defer cancel()
		path := filepath.Join(t.TempDir(), "mcp.json")
		transport := New(newTransportMockCLI(t), &shared.Options{
			McpServers:    mcpConfigTestServers(),
			McpConfigPath: &path,
		}, "sdk-go")
		connectTransportSafely(ctx, t, transport)
		defer disconnectTransportSafely(t, transport)

		if err := os.Remove(path); err != nil {
			t.Fatalf("握手后删除 MCP 配置文件: %v", err)
		}
		assertGone(t, path)
		assertNoTransportError(t, transport.Interrupt(ctx))
	})

	t.Run("connect_fails_on_working_directory", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "mcp.json")
		cwd := filepath.Join(t.TempDir(), "absent")
		transport := New(newTransportMockCLI(t), &shared.Options{
			McpServers:    mcpConfigTestServers(),
			McpConfigPath: &path,
			Cwd:           &cwd,
		}, "sdk-go")
		if err := transport.Connect(context.Background()); err == nil {
			_ = transport.Close()
			t.Fatal("Connect() error = nil, want a working directory error")
		}
		assertGone(t, path)
	})
}
