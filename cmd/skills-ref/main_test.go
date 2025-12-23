package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestValidateCommand(t *testing.T) {
	skillDir := writeSkill(t, "my-skill")
	stdout, stderr := &bytes.Buffer{}, &bytes.Buffer{}
	code := run([]string{"validate", skillDir}, stdout, stderr)
	if code != 0 {
		t.Fatalf("expected success, stderr=%s", stderr.String())
	}
	if !strings.Contains(stdout.String(), "Valid skill") {
		t.Fatalf("missing success message: %s", stdout.String())
	}
}

func TestValidateCommandFailure(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "missing")
	stdout, stderr := &bytes.Buffer{}, &bytes.Buffer{}
	code := run([]string{"validate", dir}, stdout, stderr)
	if code == 0 {
		t.Fatalf("expected non-zero exit code")
	}
	if !strings.Contains(stderr.String(), "Validation failed") {
		t.Fatalf("expected validation failure message: %s", stderr.String())
	}
}

func TestReadPropertiesCommand(t *testing.T) {
	skillDir := writeSkill(t, "another-skill")
	skillFile := filepath.Join(skillDir, "SKILL.md")
	stdout, stderr := &bytes.Buffer{}, &bytes.Buffer{}
	code := run([]string{"read-properties", skillFile}, stdout, stderr)
	if code != 0 {
		t.Fatalf("expected success, stderr=%s", stderr.String())
	}
	if !strings.Contains(stdout.String(), "\"name\": \"another-skill\"") {
		t.Fatalf("expected JSON output, got %s", stdout.String())
	}
}

func TestToPromptCommand(t *testing.T) {
	skillA := writeSkill(t, "skill-a")
	skillB := writeSkill(t, "skill-b")
	stdout, stderr := &bytes.Buffer{}, &bytes.Buffer{}
	code := run([]string{"to-prompt", skillA, skillB}, stdout, stderr)
	if code != 0 {
		t.Fatalf("expected success, stderr=%s", stderr.String())
	}
	if strings.Count(stdout.String(), "<skill>") != 2 {
		t.Fatalf("expected two skills in prompt, got %s", stdout.String())
	}
}

func writeSkill(t *testing.T, name string) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), name)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	content := "---\nname: " + name + "\ndescription: Test skill\n---\nBody\n"
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(content), 0o644); err != nil {
		t.Fatalf("write skill: %v", err)
	}
	return dir
}
