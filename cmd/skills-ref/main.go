package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/rokku-c/skill-ref-go/pkg/skillsref"
)

const usage = `Reference library for Agent Skills.

Commands:
  validate <skill-path>
  read-properties <skill-path>
  to-prompt <skill-path> [<skill-path>...]`

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, usage)
		return 1
	}

	switch args[0] {
	case "validate":
		return runValidate(args[1:], stdout, stderr)
	case "read-properties":
		return runReadProperties(args[1:], stdout, stderr)
	case "to-prompt":
		return runToPrompt(args[1:], stdout, stderr)
	case "-h", "--help", "help":
		fmt.Fprintln(stdout, usage)
		return 0
	default:
		fmt.Fprintf(stderr, "Unknown command: %s\n\n%s\n", args[0], usage)
		return 1
	}
}

func runValidate(args []string, stdout, stderr io.Writer) int {
	if len(args) != 1 {
		fmt.Fprintln(stderr, "Usage: skills-ref validate <skill-path>")
		return 1
	}

	skillPath := normalizeSkillPath(args[0])
	errors := skillsref.Validate(skillPath)
	if len(errors) > 0 {
		fmt.Fprintf(stderr, "Validation failed for %s:\n", skillPath)
		for _, err := range errors {
			fmt.Fprintf(stderr, "  - %s\n", err)
		}
		return 1
	}

	fmt.Fprintf(stdout, "Valid skill: %s\n", skillPath)
	return 0
}

func runReadProperties(args []string, stdout, stderr io.Writer) int {
	if len(args) != 1 {
		fmt.Fprintln(stderr, "Usage: skills-ref read-properties <skill-path>")
		return 1
	}

	skillPath := normalizeSkillPath(args[0])
	props, err := skillsref.ReadProperties(skillPath)
	if err != nil {
		fmt.Fprintf(stderr, "Error: %s\n", err)
		return 1
	}

	data, err := json.MarshalIndent(props, "", "  ")
	if err != nil {
		fmt.Fprintf(stderr, "Error: failed to encode JSON: %v\n", err)
		return 1
	}

	fmt.Fprintln(stdout, string(data))
	return 0
}

func runToPrompt(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, "Usage: skills-ref to-prompt <skill-path> [<skill-path>...]")
		return 1
	}

	normalized := make([]string, 0, len(args))
	for _, arg := range args {
		normalized = append(normalized, normalizeSkillPath(arg))
	}

	prompt, err := skillsref.ToPrompt(normalized)
	if err != nil {
		fmt.Fprintf(stderr, "Error: %s\n", err)
		return 1
	}

	fmt.Fprintln(stdout, prompt)
	return 0
}

func normalizeSkillPath(path string) string {
	if strings.EqualFold(filepath.Base(path), "skill.md") {
		return filepath.Dir(path)
	}
	return path
}
