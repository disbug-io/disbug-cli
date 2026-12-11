package configure

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

var pluginDir = filepath.Join("..", "..", "plugin")

// The plugin folder carries its own copy of the skill, because a plugin
// directory installs only that folder. The two files must stay identical.
func TestPluginSkillMatchesBundledSkill(t *testing.T) {
	want, err := bundledFiles.ReadFile("assets/using-disbug/SKILL.md")
	if err != nil {
		t.Fatalf("read bundled skill: %v", err)
	}

	pluginSkill := filepath.Join(pluginDir, "skills", "using-disbug", "SKILL.md")
	got, err := os.ReadFile(pluginSkill)
	if err != nil {
		t.Fatalf("read plugin skill: %v", err)
	}

	if !bytes.Equal(got, want) {
		t.Fatalf("%s differs from internal/configure/assets/using-disbug/SKILL.md; copy the bundled file over it", pluginSkill)
	}
}

func TestClaudePluginManifestHasOnlyStrictSupportedFields(t *testing.T) {
	manifestPath := filepath.Join(pluginDir, ".claude-plugin", "plugin.json")
	data, err := os.ReadFile(manifestPath)
	if err != nil {
		t.Fatalf("read Claude plugin manifest: %v", err)
	}

	var manifest map[string]json.RawMessage
	if err := json.Unmarshal(data, &manifest); err != nil {
		t.Fatalf("parse Claude plugin manifest: %v", err)
	}

	unsupported := []string{"icon", "documentationUrl", "supportUrl", "privacyPolicyUrl"}
	for _, field := range unsupported {
		if _, ok := manifest[field]; ok {
			t.Errorf("%s contains Claude-unsupported field %q", manifestPath, field)
		}
	}
}

func TestPluginMCPDiscoveryFilesMatch(t *testing.T) {
	claudePath := filepath.Join(pluginDir, ".mcp.json")
	grokPath := filepath.Join(pluginDir, "mcp.json")

	claudeConfig := readPluginFile(t, claudePath)
	grokConfig := readPluginFile(t, grokPath)
	if !bytes.Equal(grokConfig, claudeConfig) {
		t.Fatalf("%s differs from %s; Claude and Grok must discover the same MCP entry", grokPath, claudePath)
	}

	var config struct {
		MCPServers map[string]struct {
			Command string   `json:"command"`
			Args    []string `json:"args"`
		} `json:"mcpServers"`
	}
	if err := json.Unmarshal(claudeConfig, &config); err != nil {
		t.Fatalf("parse plugin MCP config: %v", err)
	}

	disbug, ok := config.MCPServers["disbug"]
	if !ok {
		t.Fatal("plugin MCP config has no disbug server")
	}
	if disbug.Command != "disbug" || !reflect.DeepEqual(disbug.Args, []string{"mcp"}) {
		t.Fatalf("disbug MCP entry = command %q args %q, want command %q args %q", disbug.Command, disbug.Args, "disbug", []string{"mcp"})
	}
}

func readPluginFile(t *testing.T, path string) []byte {
	t.Helper()

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return data
}
