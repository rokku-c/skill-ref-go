package skillserr

import "errors"

var (
	// ErrParse is used when SKILL.md parsing fails.
	ErrParse = errors.New("skillsref: parse error")
	// ErrValidation is used when skill metadata fails validation.
	ErrValidation = errors.New("skillsref: validation error")
)

// SkillError wraps parsing/validation failures so callers can rely on errors.Is.
type SkillError struct {
	Kind    error
	Message string
	Details []string
}

// New creates a SkillError with the provided kind/message/details.
func New(kind error, message string, details ...string) *SkillError {
	return &SkillError{Kind: kind, Message: message, Details: details}
}

// Error implements the error interface.
func (e *SkillError) Error() string {
	if e == nil {
		return ""
	}
	return e.Message
}

// Unwrap allows errors.Is / errors.As to match against sentinel kinds.
func (e *SkillError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Kind
}

// Is ensures errors.Is(e, ErrParse) works by delegating to the wrapped kind.
func (e *SkillError) Is(target error) bool {
	if e == nil {
		return target == nil
	}
	return errors.Is(e.Kind, target)
}
