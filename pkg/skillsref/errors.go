package skillsref

import "github.com/rokku-c/skill-ref-go/pkg/skillsref/skillserr"

// SkillError exposes the common error structure used by parser and validator packages.
type SkillError = skillserr.SkillError

var (
	// ErrParse identifies failures that happen while reading SKILL.md.
	ErrParse = skillserr.ErrParse
	// ErrValidation identifies failures that happen while validating metadata.
	ErrValidation = skillserr.ErrValidation
)
