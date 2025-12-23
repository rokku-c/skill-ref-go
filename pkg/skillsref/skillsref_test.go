package skillsref_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rokku-c/skill-ref-go/pkg/skillsref"
)

func TestReadProperties(t *testing.T) {
	dir := writeSkill(t, "my-skill", "license: MIT\nallowed-tools: Bash(jq:*)\nmetadata:\n  author: Test\n")
	props, err := skillsref.ReadProperties(dir)
	if err != nil {
		t.Fatalf("ReadProperties returned error: %v", err)
	}
	if props.Name != "my-skill" || props.Description != "Test skill" {
		t.Fatalf("unexpected props: %+v", props)
	}
	if props.License != "MIT" {
		t.Fatalf("expected license, got %+v", props)
	}
	if props.AllowedTools == "" {
		t.Fatalf("expected allowed tools to be populated")
	}
	if props.Metadata["author"] != "Test" {
		t.Fatalf("expected metadata to be normalized")
	}
}

func TestReadPropertiesFromFilePath(t *testing.T) {
	dir := writeSkill(t, "my-skill", "")
	skillFile := filepath.Join(dir, "SKILL.md")
	props, err := skillsref.ReadProperties(skillFile)
	if err != nil {
		t.Fatalf("ReadProperties returned error: %v", err)
	}
	if props.Name != "my-skill" {
		t.Fatalf("unexpected props: %+v", props)
	}
}

func TestToPrompt(t *testing.T) {
	skillA := writeSkill(t, "skill-a", "")
	skillB := writeSkill(t, "skill-b", "description: Second skill\n")

	prompt, err := skillsref.ToPrompt([]string{skillA, skillB})
	if err != nil {
		t.Fatalf("ToPrompt failed: %v", err)
	}
	if !strings.Contains(prompt, "<available_skills>") || !strings.Contains(prompt, "</available_skills>") {
		t.Fatalf("prompt missing wrapper: %s", prompt)
	}
	if strings.Count(prompt, "<skill>") != 2 {
		t.Fatalf("expected two skill entries, got %s", prompt)
	}
}

func TestToPromptEscapes(t *testing.T) {
	dir := writeSkill(t, "special-skill", "description: Use <foo> & <bar>\n")
	prompt, err := skillsref.ToPrompt([]string{dir})
	if err != nil {
		t.Fatalf("ToPrompt failed: %v", err)
	}
	if strings.Contains(prompt, "<foo>") {
		t.Fatalf("expected description to be escaped: %s", prompt)
	}
	if !strings.Contains(prompt, "&lt;foo&gt;") {
		t.Fatalf("missing escaped content: %s", prompt)
	}
}

func writeSkill(t *testing.T, name string, extra string) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), name)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	content := "---\n"
	if !hasKey(extra, "name") {
		content += "name: " + name + "\n"
	}
	if !hasKey(extra, "description") {
		content += "description: Test skill\n"
	}
	content += extra
	content += "---\nBody\n"
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(content), 0o644); err != nil {
		t.Fatalf("write skill: %v", err)
	}
	return dir
}

func hasKey(content, key string) bool {
	if content == "" {
		return false
	}
	for _, line := range strings.Split(content, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, key+":") {
			return true
		}
	}
	return false
}
