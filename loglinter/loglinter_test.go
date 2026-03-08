package loglinter_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"loglinter/loglinter"
)

func TestLowercase(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), loglinter.Analyzer, "lowercase")
}

func TestEnglishOnly(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), loglinter.Analyzer, "english")
}

func TestNoSpecialChars(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), loglinter.Analyzer, "nochars")
}

func TestNoSensitive(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), loglinter.Analyzer, "nosensitive")
}
