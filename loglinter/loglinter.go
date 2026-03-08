package loglinter

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

var Analyzer = &analysis.Analyzer{
	Name:     "loglinter",
	Doc:      "checks log messages for style and security issues",
	Run:      run,
	Requires: []*analysis.Analyzer{inspect.Analyzer},
}

var (
	flagLowercase      bool
	flagEnglishOnly    bool
	flagNoSpecialChars bool
	flagNoSensitive    bool
)

var flagSensitivePatterns string

func init() {
	Analyzer.Flags.BoolVar(&flagLowercase, "lowercase", true, "check that log messages start with lowercase")
	Analyzer.Flags.BoolVar(&flagEnglishOnly, "english-only", true, "check that log messages are in English")
	Analyzer.Flags.BoolVar(&flagNoSpecialChars, "no-special-chars", true, "check that log messages have no special chars")
	Analyzer.Flags.BoolVar(&flagNoSensitive, "no-sensitive", true, "check that log messages have no sensitive data")
	Analyzer.Flags.StringVar(&flagSensitivePatterns, "sensitive-patterns", "", "comma-separated list of additional sensitive keywords")
}

var logFuncs = map[string]map[string]int{
	"log/slog": {
		"Debug": 0, "Info": 0, "Warn": 0, "Error": 0,
		"DebugContext": 1, "InfoContext": 1, "WarnContext": 1, "ErrorContext": 1,
	},
	"log": {
		"Print": 0, "Printf": 0, "Println": 0,
		"Fatal": 0, "Fatalf": 0, "Fatalln": 0,
		"Panic": 0, "Panicf": 0, "Panicln": 0,
	},
	"go.uber.org/zap": {

		"Debug": 0, "Info": 0, "Warn": 0, "Error": 0,
		"Fatal": 0, "Panic": 0, "DPanic": 0,

		"Debugf": 0, "Infof": 0, "Warnf": 0, "Errorf": 0,
		"Fatalf": 0, "Panicf": 0, "DPanicf": 0,
		"Debugw": 0, "Infow": 0, "Warnw": 0, "Errorw": 0,
		"Fatalw": 0, "Panicw": 0, "DPanicw": 0,
	},
}

func run(pass *analysis.Pass) (interface{}, error) {
	activeRules := make([]rule, 0, 4)
	if flagLowercase {
		activeRules = append(activeRules, &lowercaseRule{})
	}
	if flagEnglishOnly {
		activeRules = append(activeRules, &englishOnlyRule{})
	}
	if flagNoSpecialChars {
		activeRules = append(activeRules, &noSpecialCharsRule{})
	}
	if flagNoSensitive {
		activeRules = append(activeRules, &noSensitiveRule{})
	}
	if flagNoSensitive {
		r := &noSensitiveRule{}
		if flagSensitivePatterns != "" {
			extras := strings.Split(flagSensitivePatterns, ",")
			for i, s := range extras {
				extras[i] = strings.TrimSpace(s)
			}
			r.extraKeywords = extras
		}
		activeRules = append(activeRules, r)
	}

	insp := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)

	insp.Preorder([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node) {
		call := n.(*ast.CallExpr)

		msgArg, pos := extractMsgArg(pass, call)
		if msgArg == nil {
			return
		}

		checkArgWithRules(pass, msgArg, pos, activeRules)
	})

	return nil, nil
}

func extractMsgArg(pass *analysis.Pass, call *ast.CallExpr) (ast.Expr, token.Pos) {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return nil, 0
	}

	pkgPath := resolvePkgPath(pass, sel)
	if pkgPath == "" {
		return nil, 0
	}

	methods, ok := logFuncs[pkgPath]
	if !ok {
		return nil, 0
	}

	msgIdx, ok := methods[sel.Sel.Name]
	if !ok {
		return nil, 0
	}

	if len(call.Args) <= msgIdx {
		return nil, 0
	}

	arg := call.Args[msgIdx]
	return arg, arg.Pos()
}

func resolvePkgPath(pass *analysis.Pass, sel *ast.SelectorExpr) string {
	if ident, ok := sel.X.(*ast.Ident); ok {
		obj := pass.TypesInfo.ObjectOf(ident)
		if pkgName, ok := obj.(*types.PkgName); ok {
			return pkgName.Imported().Path()
		}
	}

	if selection, ok := pass.TypesInfo.Selections[sel]; ok {
		recv := selection.Recv()
		if ptr, ok := recv.(*types.Pointer); ok {
			recv = ptr.Elem()
		}
		if named, ok := recv.(*types.Named); ok && named.Obj().Pkg() != nil {
			return named.Obj().Pkg().Path()
		}
	}

	return ""
}

func checkArgWithRules(pass *analysis.Pass, arg ast.Expr, pos token.Pos, activeRules []rule) {
	switch v := arg.(type) {
	case *ast.BasicLit:
		msg := strings.Trim(v.Value, `"`)
		for _, r := range activeRules {
			if diag, violated := r.check(msg); violated {
				pass.Reportf(pos, "[%s] %s", r.name(), diag)
				return
			}
		}

	case *ast.BinaryExpr:
		expr := exprToString(v)
		for _, r := range activeRules {
			if diag, violated := r.checkExpr(expr); violated {
				pass.Reportf(pos, "[%s] %s", r.name(), diag)
				return
			}
		}
	}
}

func exprToString(e ast.Expr) string {
	switch v := e.(type) {
	case *ast.BasicLit:
		return strings.Trim(v.Value, `"`)
	case *ast.Ident:
		return v.Name
	case *ast.BinaryExpr:
		return exprToString(v.X) + exprToString(v.Y)
	case *ast.SelectorExpr:
		return exprToString(v.X) + "." + v.Sel.Name
	default:
		return ""
	}
}

type rule interface {
	name() string
	check(msg string) (string, bool)
	checkExpr(expr string) (string, bool)
}
