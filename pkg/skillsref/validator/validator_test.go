package validator_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rokku-c/skill-ref-go/pkg/skillsref/validator"
)

func TestValidateSuccess(t *testing.T) {
	skillDir := writeSkill(t, "my-skill", "license: MIT\n")
	if problems := validator.Validate(skillDir); len(problems) != 0 {
		t.Fatalf("expected no problems, got %v", problems)
	}
}

func TestValidateMissingPath(t *testing.T) {
	if problems := validator.Validate(filepath.Join(t.TempDir(), "missing")); len(problems) != 1 || !strings.Contains(problems[0], "does not exist") {
		t.Fatalf("expected missing path error, got %v", problems)
	}
}

func TestValidateNotDirectory(t *testing.T) {
	file := filepath.Join(t.TempDir(), "file.txt")
	if err := os.WriteFile(file, []byte("test"), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}
	if problems := validator.Validate(file); len(problems) != 1 || !strings.Contains(problems[0], "Not a directory") {
		t.Fatalf("expected not directory error, got %v", problems)
	}
}

func TestValidateMissingSkillMD(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "my-skill")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if problems := validator.Validate(dir); len(problems) != 1 || !strings.Contains(problems[0], "Missing required file") {
		t.Fatalf("expected missing SKILL.md error, got %v", problems)
	}
}

func TestValidateNameUppercase(t *testing.T) {
	dir := writeSkill(t, "MySkill", "")
	problems := validator.Validate(dir)
	if len(problems) == 0 {
		t.Fatalf("expected problems for uppercase name")
	}
	var found bool
	for _, p := range problems {
		if strings.Contains(p, "lowercase") {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected lowercase error, got %v", problems)
	}
}

func TestValidateDescriptionTooLong(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "my-skill")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	content := fmt.Sprintf("---\nname: my-skill\ndescription: %s\n---\nBody\n", strings.Repeat("x", 1100))
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(content), 0o644); err != nil {
		t.Fatalf("write skill: %v", err)
	}
	problems := validator.Validate(dir)
	if len(problems) == 0 {
		t.Fatalf("expected description length error")
	}
}

func TestValidateUnexpectedField(t *testing.T) {
	dir := writeSkill(t, "my-skill", "unknown: value\n")
	problems := validator.Validate(dir)
	if len(problems) == 0 || !strings.Contains(problems[0], "Unexpected fields") {
		t.Fatalf("expected unexpected field error, got %v", problems)
	}
}

func TestValidateAllowedToolsAccepted(t *testing.T) {
	dir := writeSkill(t, "my-skill", "allowed-tools: Bash(jq:*)\n")
	if problems := validator.Validate(dir); len(problems) != 0 {
		t.Fatalf("expected allowed-tools to be accepted, got %v", problems)
	}
}

func TestValidateI18NName(t *testing.T) {
	dir := writeSkill(t, "技能", "")
	if problems := validator.Validate(dir); len(problems) != 0 {
		t.Fatalf("expected unicode name to be accepted, got %v", problems)
	}
}

func writeSkill(t *testing.T, name string, extra string, args ...any) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), name)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	formatted := ""
	if len(extra) > 0 {
		formatted = fmt.Sprintf(extra, args...)
	}

	body := "---\n"
	if !hasKey(formatted, "name") {
		body += "name: " + name + "\n"
	}
	if !hasKey(formatted, "description") {
		body += "description: Test skill\n"
	}
	body += formatted
	body += "---\nBody\n"
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(body), 0o644); err != nil {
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
