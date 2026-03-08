package main

import (
	"golang.org/x/tools/go/analysis/singlechecker"

	"loglinter/loglinter"
)

func main() {
	singlechecker.Main(loglinter.Analyzer)
}
