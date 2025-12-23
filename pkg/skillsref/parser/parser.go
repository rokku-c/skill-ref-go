package parser

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/rokku-c/skill-ref-go/pkg/skillsref/skillserr"
)

// FindSkillMD locates SKILL.md (preferring uppercase) within the supplied directory.
func FindSkillMD(skillDir string) (string, error) {
	candidates := []string{"SKILL.md", "skill.md"}
	for _, name := range candidates {
		candidate := filepath.Join(skillDir, name)
		info, err := os.Stat(candidate)
		if err == nil {
			if info.IsDir() {
				continue
			}
			return candidate, nil
		} else if !os.IsNotExist(err) {
			return "", skillserr.New(skillserr.ErrParse, fmt.Sprintf("failed to inspect %s: %v", candidate, err))
		}
	}
	return "", nil
}

// LoadMetadata reads SKILL.md frontmatter into a generic map for further validation.
func LoadMetadata(skillFile string) (map[string]any, string, error) {
	content, err := os.ReadFile(skillFile)
	if err != nil {
		return nil, "", skillserr.New(skillserr.ErrParse, fmt.Sprintf("failed to read %s: %v", skillFile, err))
	}
	metadata, body, err := ParseFrontmatter(string(content))
	if err != nil {
		return nil, "", err
	}
	return metadata, body, nil
}

// ParseFrontmatter splits the YAML frontmatter and parses it into a map.
func ParseFrontmatter(content string) (map[string]any, string, error) {
	if !strings.HasPrefix(content, "---") {
		return nil, "", skillserr.New(skillserr.ErrParse, "SKILL.md must start with YAML frontmatter (---)")
	}

	parts := strings.SplitN(content, "---", 3)
	if len(parts) < 3 {
		return nil, "", skillserr.New(skillserr.ErrParse, "SKILL.md frontmatter not properly closed with ---")
	}

	frontmatter := parts[1]
	body := strings.TrimSpace(parts[2])

	var raw any
	if err := yaml.Unmarshal([]byte(frontmatter), &raw); err != nil {
		return nil, "", skillserr.New(skillserr.ErrParse, fmt.Sprintf("Invalid YAML in frontmatter: %v", err))
	}

	metadata, ok := raw.(map[string]any)
	if !ok {
		return nil, "", skillserr.New(skillserr.ErrParse, "SKILL.md frontmatter must be a YAML mapping")
	}

	if meta, ok := metadata["metadata"].(map[string]any); ok {
		normalized := make(map[string]string, len(meta))
		for k, v := range meta {
			normalized[fmt.Sprint(k)] = fmt.Sprint(v)
		}
		metadata["metadata"] = normalized
	}

	return metadata, body, nil
}
