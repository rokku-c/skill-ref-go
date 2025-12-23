package skillsref

import (
	"html"
	"path/filepath"
	"strings"
)

// Generate the <available_skills> XML block for inclusion in agent prompts.
//
// This XML format is what Anthropic uses and recommends for Claude models.
// Skill Clients may format skill information differently to suit their
// models or preferences.
//
// Args:
//
//	skill_dirs: List of paths to skill directories
//
// Returns:
//
//	XML string with <available_skills> block containing each skill's
//	name, description, and location.
//
// Example output:
//
//	<available_skills>
//	<skill>
//	<name>pdf-reader</name>
//	<description>Read and extract text from PDF files</description>
//	<location>/path/to/pdf-reader/SKILL.md</location>
//	</skill>
//	</available_skills>
func ToPrompt(skillPaths []string) (string, error) {
	if len(skillPaths) == 0 {
		return "<available_skills>\n</available_skills>", nil
	}

	var builder strings.Builder
	builder.WriteString("<available_skills>\n")

	for _, input := range skillPaths {
		_, skillFile, err := resolveSkillInput(input)
		if err != nil {
			return "", err
		}

		props, err := readPropertiesFromFile(skillFile)
		if err != nil {
			return "", err
		}

		location := skillFile
		if abs, err := filepath.Abs(skillFile); err == nil {
			location = abs
		}

		builder.WriteString("<skill>\n")

		builder.WriteString("<name>\n")
		builder.WriteString(html.EscapeString(props.Name))
		builder.WriteString("\n</name>\n")

		builder.WriteString("<description>\n")
		builder.WriteString(html.EscapeString(props.Description))
		builder.WriteString("\n</description>\n")

		builder.WriteString("<location>\n")
		builder.WriteString(location)
		builder.WriteString("\n</location>\n")

		builder.WriteString("</skill>\n")
	}

	builder.WriteString("</available_skills>")
	return builder.String(), nil
}
