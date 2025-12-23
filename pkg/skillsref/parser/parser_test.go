package parser_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rokku-c/skill-ref-go/pkg/skillsref/parser"
	"github.com/rokku-c/skill-ref-go/pkg/skillsref/skillserr"
)

func TestParseFrontmatter(t *testing.T) {
	content := "---\nname: my-skill\ndescription: test\n---\nBody\n"
	metadata, body, err := parser.ParseFrontmatter(content)
	if err != nil {
		t.Fatalf("ParseFrontmatter returned error: %v", err)
	}
	if metadata["name"].(string) != "my-skill" {
		t.Fatalf("unexpected name: %+v", metadata["name"])
	}
	if metadata["description"].(string) != "test" {
		t.Fatalf("unexpected description: %+v", metadata["description"])
	}
	if body != "Body" {
		t.Fatalf("unexpected body: %q", body)
	}
}

func TestParseFrontmatterErrors(t *testing.T) {
	cases := []struct {
		name    string
		content string
		wantMsg string
	}{
		{"missing", "# no frontmatter", "frontmatter"},
		{"unclosed", "---\nname: test", "not properly closed"},
		{"invalid", "---\nname: [oops\n---\nbody", "Invalid YAML"},
		{"non-map", "---\n- list\n- items\n---\nbody", "must be a YAML mapping"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, _, err := parser.ParseFrontmatter(tc.content)
			if err == nil {
				t.Fatalf("expected error")
			}
			if !strings.Contains(err.Error(), tc.wantMsg) {
				t.Fatalf("expected message containing %q, got %v", tc.wantMsg, err)
			}
		})
	}
}

func TestFindSkillMDPreferences(t *testing.T) {
	dir := t.TempDir()
	upper := filepath.Join(dir, "SKILL.md")
	lower := filepath.Join(dir, "skill.md")

	if err := os.WriteFile(lower, []byte("lower"), 0o644); err != nil {
		t.Fatalf("write lower: %v", err)
	}
	if err := os.WriteFile(upper, []byte("upper"), 0o644); err != nil {
		t.Fatalf("write upper: %v", err)
	}

	found, err := parser.FindSkillMD(dir)
	if err != nil {
		t.Fatalf("FindSkillMD returned error: %v", err)
	}
	if filepath.Base(found) != "SKILL.md" {
		t.Fatalf("expected SKILL.md, got %s", found)
	}
}

func TestFindSkillMDLowercase(t *testing.T) {
	dir := t.TempDir()
	lower := filepath.Join(dir, "skill.md")
	if err := os.WriteFile(lower, []byte("lower"), 0o644); err != nil {
		t.Fatalf("write lower: %v", err)
	}

	found, err := parser.FindSkillMD(dir)
	if err != nil {
		t.Fatalf("FindSkillMD returned error: %v", err)
	}
	if found == "" {
		t.Fatalf("expected to find skill.md")
	}
}

func TestLoadMetadataMissing(t *testing.T) {
	dir := t.TempDir()
	_, _, err := parser.LoadMetadata(filepath.Join(dir, "SKILL.md"))
	if err == nil {
		t.Fatalf("expected error when reading missing file")
	}
	if !errors.Is(err, skillserr.ErrParse) {
		t.Fatalf("expected ErrParse, got %v", err)
	}
}
