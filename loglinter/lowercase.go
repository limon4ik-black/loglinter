package loglinter

import "unicode"

type lowercaseRule struct{}

func (r *lowercaseRule) name() string { return "lowercase" }

func (r *lowercaseRule) check(msg string) (string, bool) {
	if msg == "" {
		return "", false
	}

	first := []rune(msg)[0]
	if unicode.IsUpper(first) {
		return "log message must start with a lowercase letter", true
	}

	return "", false
}

func (r *lowercaseRule) checkExpr(_ string) (string, bool) { return "", false }
