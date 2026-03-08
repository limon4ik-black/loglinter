package loglinter

type englishOnlyRule struct{}

func (r *englishOnlyRule) name() string { return "english-only" }

func (r *englishOnlyRule) check(msg string) (string, bool) {
	for _, ch := range msg {
		if ch > 127 {
			return "log message must be in English (ASCII only)", true
		}
	}

	return "", false
}

func (r *englishOnlyRule) checkExpr(_ string) (string, bool) { return "", false }
