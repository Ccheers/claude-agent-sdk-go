package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/severity1/claude-agent-sdk-go/internal/shared"
)

// ResolveSettings returns options whose Settings carries Sandbox, so the CLI
// gets one --settings value. The sandbox fields are merged over the sandbox
// object of Settings key by key (nested objects too), so neither replaces
// the other. Settings may be inline JSON or a file path, read as the CLI
// reads it: relative to Cwd, with or without a UTF-8 BOM. A Settings value
// that cannot be read or parsed is an error rather than being dropped,
// because launching without it would lose the caller's other settings.
// Options without Sandbox are returned unchanged; options are not mutated.
func ResolveSettings(options *shared.Options) (*shared.Options, error) {
	if options == nil || options.Sandbox == nil {
		return options, nil
	}
	merged, err := mergeSandboxIntoSettings(options)
	if err != nil {
		return nil, err
	}
	resolved := *options
	resolved.Settings = &merged
	resolved.Sandbox = nil
	return &resolved, nil
}

func mergeSandboxIntoSettings(options *shared.Options) (string, error) {
	settings, err := loadSettingsObject(options)
	if err != nil {
		return "", err
	}
	sandbox, err := jsonObject(options.Sandbox)
	if err != nil {
		return "", fmt.Errorf("failed to encode sandbox settings: %w", err)
	}
	base, _ := settings["sandbox"].(map[string]any)
	settings["sandbox"] = mergeJSONObjects(base, sandbox)

	data, err := json.Marshal(settings)
	if err != nil {
		return "", fmt.Errorf("failed to encode settings: %w", err)
	}
	return string(data), nil
}

// loadSettingsObject decodes options.Settings into an object; nil gives an
// empty object.
func loadSettingsObject(options *shared.Options) (map[string]any, error) {
	if options.Settings == nil {
		return map[string]any{}, nil
	}
	value := strings.TrimSpace(*options.Settings)
	data := []byte(value)
	source := "settings JSON"
	if !strings.HasPrefix(value, "{") {
		path := value
		if !filepath.IsAbs(path) && options.Cwd != nil {
			path = filepath.Join(*options.Cwd, path)
		}
		read, err := os.ReadFile(path) //nolint:gosec // G304: the caller names its own settings file
		if err != nil {
			return nil, fmt.Errorf("failed to read settings file: %w", err)
		}
		data = bytes.TrimPrefix(read, []byte("\xef\xbb\xbf"))
		source = "settings file " + path
	}
	var settings map[string]any
	if err := json.Unmarshal(data, &settings); err != nil {
		return nil, fmt.Errorf("failed to parse %s: %w", source, err)
	}
	if settings == nil {
		return nil, fmt.Errorf("failed to parse %s: not a JSON object", source)
	}
	return settings, nil
}

// jsonObject encodes v and decodes it back as an object, which honors the
// omitempty tags so unset fields are absent.
func jsonObject(v any) (map[string]any, error) {
	data, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	var m map[string]any
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, err
	}
	return m, nil
}

// mergeJSONObjects returns base with overlay's keys set over it. Where both
// hold an object the two are merged; any other value from overlay replaces.
func mergeJSONObjects(base, overlay map[string]any) map[string]any {
	out := make(map[string]any, len(base)+len(overlay))
	for k, v := range base {
		out[k] = v
	}
	for k, v := range overlay {
		baseObj, baseIsObj := out[k].(map[string]any)
		overlayObj, overlayIsObj := v.(map[string]any)
		if baseIsObj && overlayIsObj {
			out[k] = mergeJSONObjects(baseObj, overlayObj)
			continue
		}
		out[k] = v
	}
	return out
}
