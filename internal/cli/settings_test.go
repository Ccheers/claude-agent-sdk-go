package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/severity1/claude-agent-sdk-go/internal/shared"
)

func TestSandboxSettingsWireShape(t *testing.T) {
	sandbox := &shared.SandboxSettings{
		Enabled:                  boolPtr(true),
		FailIfUnavailable:        boolPtr(true),
		AutoAllowBashIfSandboxed: boolPtr(false),
		AllowUnsandboxedCommands: boolPtr(false),
		Network: &shared.SandboxNetworkConfig{
			AllowedDomains:      []string{"github.com", "*.npmjs.org"},
			DeniedDomains:       []string{"evil.example"},
			StrictAllowlist:     boolPtr(true),
			AllowLocalBinding:   boolPtr(false),
			AllowMachLookup:     []string{"com.apple.x"},
			AllowAllUnixSockets: boolPtr(false),
			TLSTerminate:        &shared.SandboxTLSTerminate{CACertPath: "/ca.pem", CAKeyPath: "/ca.key"},
		},
		Filesystem: &shared.SandboxFilesystemConfig{
			AllowWrite: []string{"/tmp/build"},
			DenyWrite:  []string{"/etc"},
			DenyRead:   []string{"~/.ssh"},
			AllowRead:  []string{"~/.ssh/known_hosts"},
			Disabled:   boolPtr(false),
		},
		EnableWeakerNestedSandbox: boolPtr(false),
		AllowNestedUserNamespaces: boolPtr(true),
		Ripgrep:                   &shared.SandboxRipgrep{Command: "/usr/bin/rg"},
		BwrapPath:                 "/usr/bin/bwrap",
	}
	got := settingsArg(t, BuildCommand("/usr/local/bin/claude", &shared.Options{Sandbox: sandbox}))
	want := `{"sandbox":{"enabled":true,"failIfUnavailable":true,"autoAllowBashIfSandboxed":false,` +
		`"allowUnsandboxedCommands":false,"network":{"allowedDomains":["github.com","*.npmjs.org"],` +
		`"deniedDomains":["evil.example"],"strictAllowlist":true,"allowAllUnixSockets":false,"allowLocalBinding":false,` +
		`"allowMachLookup":["com.apple.x"],"tlsTerminate":{"caCertPath":"/ca.pem","caKeyPath":"/ca.key"}},` +
		`"filesystem":{"allowWrite":["/tmp/build"],"denyWrite":["/etc"],"denyRead":["~/.ssh"],` +
		`"allowRead":["~/.ssh/known_hosts"],"disabled":false},"enableWeakerNestedSandbox":false,` +
		`"allowNestedUserNamespaces":true,"ripgrep":{"command":"/usr/bin/rg"},"bwrapPath":"/usr/bin/bwrap"}}`
	assertJSONEqual(t, got, want)

	// Unset booleans stay out, so the CLI defaults (several are true) apply.
	got = settingsArg(t, BuildCommand("/usr/local/bin/claude", &shared.Options{Sandbox: &shared.SandboxSettings{}}))
	assertJSONEqual(t, got, `{"sandbox":{}}`)
}

func TestSandboxMergesOverSettingsSandbox(t *testing.T) {
	settings := `{"model":"opus","sandbox":{"enabled":true,"excludedCommands":["docker"],` +
		`"network":{"allowedDomains":["a.com"],"allowLocalBinding":true}}}`
	options := &shared.Options{
		Settings: &settings,
		Sandbox: &shared.SandboxSettings{
			AutoAllowBashIfSandboxed: boolPtr(false),
			Network:                  &shared.SandboxNetworkConfig{DeniedDomains: []string{"b.com"}, AllowLocalBinding: boolPtr(false)},
		},
	}
	got := settingsArg(t, BuildCommand("/usr/local/bin/claude", options))
	assertJSONEqual(t, got, `{"model":"opus","sandbox":{"enabled":true,"excludedCommands":["docker"],`+
		`"autoAllowBashIfSandboxed":false,"network":{"allowedDomains":["a.com"],"deniedDomains":["b.com"],`+
		`"allowLocalBinding":false}}}`)
}

func TestResolveSettingsReadsSettingsFile(t *testing.T) {
	dir := t.TempDir()
	content := "\xef\xbb\xbf" + `{"permissions":{"allow":["Read"]},"sandbox":{"excludedCommands":["git"]}}`
	if err := os.WriteFile(filepath.Join(dir, "settings.json"), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	relative := "settings.json"
	options := &shared.Options{
		Settings: &relative,
		Cwd:      &dir,
		Sandbox:  &shared.SandboxSettings{Enabled: boolPtr(true)},
	}

	resolved, err := ResolveSettings(options)
	if err != nil {
		t.Fatalf("ResolveSettings: %v", err)
	}
	if resolved.Sandbox != nil || options.Sandbox == nil || *options.Settings != relative {
		t.Error("ResolveSettings must clear Sandbox on the copy and leave the input unchanged")
	}
	assertJSONEqual(t, *resolved.Settings,
		`{"permissions":{"allow":["Read"]},"sandbox":{"excludedCommands":["git"],"enabled":true}}`)

	// BuildCommand on the resolved options emits that value once.
	cmd := BuildCommand("/usr/local/bin/claude", resolved)
	if strings.Count(strings.Join(cmd, "\x00"), settingsFlag) != 1 {
		t.Errorf("want one --settings flag in %v", cmd)
	}
	assertJSONEqual(t, settingsArg(t, cmd), *resolved.Settings)
}

func TestResolveSettingsErrors(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "absent.json")
	badJSON := `{"model":`
	dir := t.TempDir()
	notObject := filepath.Join(dir, "list.json")
	if err := os.WriteFile(notObject, []byte(`[1]`), 0o600); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name     string
		settings string
		want     string
	}{
		{"missing file", missing, "failed to read settings file"},
		{"invalid inline JSON", badJSON, "failed to parse settings JSON"},
		{"file holds no object", notObject, "failed to parse settings file"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			settings := tt.settings
			_, err := ResolveSettings(&shared.Options{
				Settings: &settings,
				Sandbox:  &shared.SandboxSettings{Enabled: boolPtr(true)},
			})
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("error = %v, want one containing %q", err, tt.want)
			}
		})
	}
}

func TestResolveSettingsWithoutSandbox(t *testing.T) {
	path := "/does/not/matter.json"
	options := &shared.Options{Settings: &path}
	resolved, err := ResolveSettings(options)
	if err != nil || resolved != options {
		t.Errorf("ResolveSettings = %v, %v; want the options unchanged", resolved, err)
	}
	cmd := BuildCommand("/usr/local/bin/claude", options)
	if settingsArg(t, cmd) != path {
		t.Errorf("--settings = %q, want the path as given", settingsArg(t, cmd))
	}
}

// TestBuildCommandSettingsFileWithSandbox covers a direct BuildCommand
// caller: the file is read, so the path is not lost.
func TestBuildCommandSettingsFileWithSandbox(t *testing.T) {
	path := filepath.Join(t.TempDir(), "s.json")
	if err := os.WriteFile(path, []byte(`{"model":"opus"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	options := &shared.Options{Settings: &path, Sandbox: &shared.SandboxSettings{Enabled: boolPtr(false)}}
	assertJSONEqual(t, settingsArg(t, BuildCommand("/usr/local/bin/claude", options)),
		`{"model":"opus","sandbox":{"enabled":false}}`)
}

func TestExplicitEmptySettingSourcesSurviveSkills(t *testing.T) {
	tests := []struct {
		name   string
		skills any
	}{
		{"skills list", []string{"pdf"}},
		{"skills all", shared.SkillsAll},
		{"skills disabled", []string{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			options := &shared.Options{Skills: tt.skills, SettingSources: []shared.SettingSource{}}
			cmd := BuildCommand("/usr/local/bin/claude", options)
			var got []string
			for _, arg := range cmd {
				if strings.HasPrefix(arg, "--setting-sources") {
					got = append(got, arg)
				}
			}
			if !reflect.DeepEqual(got, []string{"--setting-sources="}) {
				t.Errorf("setting-sources args = %v, want [--setting-sources=]", got)
			}
		})
	}
}

// settingsArg returns the value of the only --settings flag in cmd.
func settingsArg(t *testing.T, cmd []string) string {
	t.Helper()
	var values []string
	for i, arg := range cmd {
		if arg == settingsFlag && i+1 < len(cmd) {
			values = append(values, cmd[i+1])
		}
	}
	if len(values) != 1 {
		t.Fatalf("want one --settings flag, got %d in %v", len(values), cmd)
	}
	return values[0]
}

func assertJSONEqual(t *testing.T, got, want string) {
	t.Helper()
	var gotValue, wantValue any
	if err := json.Unmarshal([]byte(got), &gotValue); err != nil {
		t.Fatalf("got %q is not JSON: %v", got, err)
	}
	if err := json.Unmarshal([]byte(want), &wantValue); err != nil {
		t.Fatalf("want %q is not JSON: %v", want, err)
	}
	if !reflect.DeepEqual(gotValue, wantValue) {
		t.Errorf("JSON = %s\nwant   %s", got, want)
	}
}
