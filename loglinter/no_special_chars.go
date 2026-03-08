package loglinter

import "strings"

type noSpecialCharsRule struct{}

func (r *noSpecialCharsRule) name() string { return "no-special-chars" }

func (r *noSpecialCharsRule) check(msg string) (string, bool) {
	for _, ch := range msg {
		if isEmoji(ch) {
			return "log message must not contain emoji", true
		}

		switch ch {
		case '!', '?', ':', ';':
			return "log message must not contain special characters (! ? : ;)", true
		}
	}

	if strings.Contains(msg, "..") || strings.Contains(msg, "!!") || strings.Contains(msg, "??") {
		return "log message must not contain repeated punctuation", true
	}

	return "", false
}

func isEmoji(ch rune) bool {
	return ch > 127 && ((ch >= 0x1F000 && ch <= 0x1FFFF) ||
		(ch >= 0x2600 && ch <= 0x27BF))
}

func (r *noSpecialCharsRule) checkExpr(_ string) (string, bool) { return "", false }
