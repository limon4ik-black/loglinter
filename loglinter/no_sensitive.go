package loglinter

import "strings"

var sensitiveKeywords = []string{
	"password", "passwd",
	"secret",
	"token",
	"api_key", "apikey",
	"authorization",
	"authentication",
	"private_key",
	"access_key",
	"bearer",
	"jwt",
	"credential",
}

type noSensitiveRule struct {
	extraKeywords []string
}

func (r *noSensitiveRule) name() string { return "no-sensitive" }

func (r *noSensitiveRule) check(msg string) (string, bool) {
	return r.checkSensitive(msg)
}

func (r *noSensitiveRule) checkExpr(expr string) (string, bool) {
	return r.checkSensitive(expr)
}

func (r *noSensitiveRule) checkSensitive(s string) (string, bool) {
	lower := strings.ToLower(s)

	for _, kw := range sensitiveKeywords {
		if strings.Contains(lower, kw) {
			return "log message may expose sensitive data (keyword: " + kw + ")", true
		}
	}

	for _, kw := range r.extraKeywords {
		if kw == "" {
			continue
		}
		if strings.Contains(lower, strings.ToLower(kw)) {
			return "log message may expose sensitive data (keyword: " + kw + ")", true
		}
	}

	return "", false
}
