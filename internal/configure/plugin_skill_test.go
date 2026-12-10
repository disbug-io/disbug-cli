package configure

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

// The plugin folder carries its own copy of the skill, because a plugin
// directory installs only that folder. The two files must stay identical.
func TestPluginSkillMatchesBundledSkill(t *testing.T) {
	want, err := bundledFiles.ReadFile("assets/using-disbug/SKILL.md")
	if err != nil {
		t.Fatalf("read bundled skill: %v", err)
	}

	pluginSkill := filepath.Join("..", "..", "plugin", "skills", "using-disbug", "SKILL.md")
	got, err := os.ReadFile(pluginSkill)
	if err != nil {
		t.Fatalf("read plugin skill: %v", err)
	}

	if !bytes.Equal(got, want) {
		t.Fatalf("%s differs from internal/configure/assets/using-disbug/SKILL.md; copy the bundled file over it", pluginSkill)
	}
}
