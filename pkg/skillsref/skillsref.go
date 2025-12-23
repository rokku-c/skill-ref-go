package skillsref

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/rokku-c/skill-ref-go/pkg/skillsref/parser"
	"github.com/rokku-c/skill-ref-go/pkg/skillsref/skillserr"
	"github.com/rokku-c/skill-ref-go/pkg/skillsref/validator"
)

// Validate validates the provided skill directory and returns all failures.
func Validate(skillPath string) []error {
	var errs []error
	for _, msg := range validator.Validate(skillPath) {
		errs = append(errs, errors.New(msg))
	}
	return errs
}

// ReadProperties parses SKILL.md frontmatter into SkillProperties.
func ReadProperties(skillPath string) (SkillProperties, error) {
	_, skillFile, err := resolveSkillInput(skillPath)
	if err != nil {
		return SkillProperties{}, err
	}
	return readPropertiesFromFile(skillFile)
}

func readPropertiesFromFile(skillFile string) (SkillProperties, error) {
	metadata, _, err := parser.LoadMetadata(skillFile)
	if err != nil {
		return SkillProperties{}, err
	}

	props, err := metadataToProperties(metadata)
	if err != nil {
		return SkillProperties{}, err
	}

	return props, nil
}

func metadataToProperties(metadata map[string]any) (SkillProperties, error) {
	name, ok := metadata["name"].(string)
	if !ok || strings.TrimSpace(name) == "" {
		return SkillProperties{}, skillserr.New(skillserr.ErrValidation, "Missing required field in frontmatter: name")
	}

	description, ok := metadata["description"].(string)
	if !ok || strings.TrimSpace(description) == "" {
		return SkillProperties{}, skillserr.New(skillserr.ErrValidation, "Missing required field in frontmatter: description")
	}

	props := SkillProperties{
		Name:        strings.TrimSpace(name),
		Description: strings.TrimSpace(description),
	}

	if license, ok := metadata["license"].(string); ok {
		props.License = strings.TrimSpace(license)
	}

	if compatibility, ok := metadata["compatibility"].(string); ok {
		props.Compatibility = strings.TrimSpace(compatibility)
	}

	if allowed, ok := metadata["allowed-tools"].(string); ok {
		props.AllowedTools = strings.TrimSpace(allowed)
	}

	if meta, ok := metadata["metadata"].(map[string]string); ok && len(meta) > 0 {
		props.Metadata = make(map[string]string, len(meta))
		for k, v := range meta {
			props.Metadata[k] = v
		}
	}

	return props, nil
}

func resolveSkillInput(input string) (string, string, error) {
	info, err := os.Stat(input)
	if err != nil {
		if os.IsNotExist(err) {
			return "", "", skillserr.New(skillserr.ErrParse, fmt.Sprintf("Path does not exist: %s", input))
		}
		return "", "", skillserr.New(skillserr.ErrParse, fmt.Sprintf("Failed to access %s: %v", input, err))
	}

	if info.IsDir() {
		skillFile, err := parser.FindSkillMD(input)
		if err != nil {
			return "", "", err
		}
		if skillFile == "" {
			return "", "", skillserr.New(skillserr.ErrParse, fmt.Sprintf("SKILL.md not found in %s", input))
		}
		return input, skillFile, nil
	}

	if info.Mode().IsRegular() && strings.EqualFold(info.Name(), "skill.md") {
		dir := filepath.Dir(input)
		return dir, input, nil
	}

	return "", "", skillserr.New(skillserr.ErrParse, fmt.Sprintf("Not a skill directory or SKILL.md file: %s", input))
}
