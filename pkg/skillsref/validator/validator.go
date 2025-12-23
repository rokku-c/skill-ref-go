package validator

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"

	"github.com/rokku-c/skill-ref-go/pkg/skillsref/parser"
)

const (
	maxSkillNameLength   = 64
	maxDescriptionLength = 1024
	maxCompatibilityLen  = 500
)

var (
	allowedFieldNames = []string{
		"allowed-tools",
		"compatibility",
		"description",
		"license",
		"metadata",
		"name",
	}
	allowedFields = func() map[string]struct{} {
		m := make(map[string]struct{}, len(allowedFieldNames))
		for _, name := range allowedFieldNames {
			m[name] = struct{}{}
		}
		return m
	}()
)

// Validate ensures that the provided directory complies with SKILL.md rules.
func Validate(skillDir string) []string {
	info, err := os.Stat(skillDir)
	if err != nil {
		if os.IsNotExist(err) {
			return []string{fmt.Sprintf("Path does not exist: %s", skillDir)}
		}
		return []string{fmt.Sprintf("Failed to access %s: %v", skillDir, err)}
	}

	if !info.IsDir() {
		return []string{fmt.Sprintf("Not a directory: %s", skillDir)}
	}

	skillFile, err := parser.FindSkillMD(skillDir)
	if err != nil {
		return []string{err.Error()}
	}

	if skillFile == "" {
		return []string{"Missing required file: SKILL.md"}
	}

	metadata, _, err := parser.LoadMetadata(skillFile)
	if err != nil {
		return []string{err.Error()}
	}

	return ValidateMetadata(metadata, skillDir)
}

// ValidateMetadata runs validations on already parsed metadata.
func ValidateMetadata(metadata map[string]any, skillDir string) []string {
	if metadata == nil {
		metadata = map[string]any{}
	}

	var problems []string
	problems = append(problems, validateMetadataFields(metadata)...)

	if _, ok := metadata["name"]; !ok {
		problems = append(problems, "Missing required field in frontmatter: name")
	} else {
		problems = append(problems, validateName(metadata["name"], skillDir)...)
	}

	if _, ok := metadata["description"]; !ok {
		problems = append(problems, "Missing required field in frontmatter: description")
	} else {
		problems = append(problems, validateDescription(metadata["description"])...)
	}

	if raw, ok := metadata["compatibility"]; ok {
		problems = append(problems, validateCompatibility(raw)...)
	}

	return problems
}

func validateMetadataFields(metadata map[string]any) []string {
	var extra []string
	for key := range metadata {
		if _, ok := allowedFields[key]; !ok {
			extra = append(extra, key)
		}
	}

	if len(extra) == 0 {
		return nil
	}

	sort.Strings(extra)
	allowedCopy := append([]string(nil), allowedFieldNames...)
	sort.Strings(allowedCopy)

	return []string{fmt.Sprintf(
		"Unexpected fields in frontmatter: %s. Only ['%s'] are allowed.",
		strings.Join(extra, ", "), strings.Join(allowedCopy, "', '"),
	)}
}

func validateName(raw any, skillDir string) []string {
	name, ok := raw.(string)
	if !ok || strings.TrimSpace(name) == "" {
		return []string{"Field 'name' must be a non-empty string"}
	}

	normalized := norm.NFKC.String(strings.TrimSpace(name))
	runeCount := utf8.RuneCountInString(normalized)

	var problems []string

	if runeCount > maxSkillNameLength {
		problems = append(problems, fmt.Sprintf(
			"Skill name '%s' exceeds %d character limit (%d chars)",
			normalized, maxSkillNameLength, runeCount,
		))
	}

	if normalized != strings.ToLower(normalized) {
		problems = append(problems, fmt.Sprintf("Skill name '%s' must be lowercase", normalized))
	}

	if strings.HasPrefix(normalized, "-") || strings.HasSuffix(normalized, "-") {
		problems = append(problems, "Skill name cannot start or end with a hyphen")
	}

	if strings.Contains(normalized, "--") {
		problems = append(problems, "Skill name cannot contain consecutive hyphens")
	}

	if !allSkillRunesValid(normalized) {
		problems = append(problems, fmt.Sprintf(
			"Skill name '%s' contains invalid characters. Only letters, digits, and hyphens are allowed.",
			normalized,
		))
	}

	if skillDir != "" {
		dirName := filepath.Base(filepath.Clean(skillDir))
		dirName = norm.NFKC.String(dirName)
		if dirName != normalized {
			problems = append(problems, fmt.Sprintf(
				"Directory name '%s' must match skill name '%s'",
				filepath.Base(skillDir), normalized,
			))
		}
	}

	return problems
}

func validateDescription(raw any) []string {
	description, ok := raw.(string)
	if !ok || strings.TrimSpace(description) == "" {
		return []string{"Field 'description' must be a non-empty string"}
	}

	desc := strings.TrimSpace(description)
	if utf8.RuneCountInString(desc) > maxDescriptionLength {
		return []string{fmt.Sprintf(
			"Description exceeds %d character limit (%d chars)",
			maxDescriptionLength,
			utf8.RuneCountInString(desc),
		)}
	}

	return nil
}

func validateCompatibility(raw any) []string {
	compatibility, ok := raw.(string)
	if !ok {
		return []string{"Field 'compatibility' must be a string"}
	}

	if utf8.RuneCountInString(compatibility) > maxCompatibilityLen {
		return []string{fmt.Sprintf(
			"Compatibility exceeds %d character limit (%d chars)",
			maxCompatibilityLen,
			utf8.RuneCountInString(compatibility),
		)}
	}

	return nil
}

func allSkillRunesValid(name string) bool {
	for _, r := range name {
		if r == '-' {
			continue
		}
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			continue
		}
		return false
	}
	return true
}
