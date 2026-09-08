package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Consumer is an SQS consumer call site discovered in Go source via go/ast.
type Consumer struct {
	// FuncName is the enclosing function's name, for reporting.
	FuncName string
	// QueueRef is the best-effort literal queue name/URL string associated
	// with this ReceiveMessage call (e.g. a string literal passed via
	// QueueUrl, or held in a variable assigned immediately before the call).
	// Empty if no literal could be resolved.
	QueueRef string
	// HasVisibilityOverride is true if the ReceiveMessageInput struct
	// literal set an explicit VisibilityTimeout field.
	HasVisibilityOverride bool
	// VisibilityOverrideSeconds is the literal integer value of that field,
	// when it is a plain literal, else 0 (see HasVisibilityOverride).
	VisibilityOverrideSeconds int
	// HasContextTimeout is true if a context.WithTimeout call in the same
	// function produced a context used again afterward (a soft signal of a
	// processing-time budget).
	HasContextTimeout bool
	// ContextTimeoutSeconds is the duration in seconds, when the
	// context.WithTimeout call used a literal time.Duration expression
	// (e.g. `5 * time.Second`, `30 * time.Second`), else 0.
	ContextTimeoutSeconds int
	// Source is the file this consumer was found in, for reporting.
	Source string
	// Position is the source line, for reporting.
	Position int
}

// ParseGoConsumersPath parses a single .go file or every .go file under a
// directory and returns discovered SQS consumer call sites.
func ParseGoConsumersPath(path string) ([]Consumer, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}

	var files []string
	if info.IsDir() {
		err = filepath.Walk(path, func(p string, fi os.FileInfo, err error) error {
			if err != nil {
				return err
			}
			if fi.IsDir() {
				return nil
			}
			if strings.HasSuffix(p, ".go") && !strings.HasSuffix(p, "_test.go") {
				files = append(files, p)
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	} else {
		files = append(files, path)
	}

	var all []Consumer
	for _, f := range files {
		cs, err := parseGoConsumersFile(f)
		if err != nil {
			return nil, err
		}
		all = append(all, cs...)
	}
	return all, nil
}

func parseGoConsumersFile(path string) ([]Consumer, error) {
	fset := token.NewFileSet()
	fileNode, err := parser.ParseFile(fset, path, nil, parser.ParseComments)
	if err != nil {
		return nil, err
	}

	var consumers []Consumer

	for _, decl := range fileNode.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Body == nil {
			continue
		}
		consumers = append(consumers, analyzeFunc(fn, fset, path)...)
	}

	return consumers, nil
}

// ctxInfo carries the literal duration (in seconds) resolved from a
// context.WithTimeout call, when resolvable.
type ctxInfo struct {
	seconds int
	hasLit  bool
}

// analyzeFunc walks a single function body looking for ReceiveMessage /
// ReceiveMessageWithContext call sites and context.WithTimeout calls, and
// combines them into Consumer records. Both signals are scoped to a single
// function body, matching the spec's "within the same function" rule for
// context.WithTimeout, and giving ReceiveMessage lookups a natural scope for
// "a preceding variable holding a queue name/URL string".
func analyzeFunc(fn *ast.FuncDecl, fset *token.FileSet, path string) []Consumer {
	var consumers []Consumer

	// Track simple string variable assignments seen so far in the function,
	// so a ReceiveMessage call using a variable for QueueUrl can still be
	// resolved to a literal (best effort; see DETAILS.md limits).
	stringVars := map[string]string{}
	// Track context variables produced by context.WithTimeout, along with
	// the literal duration in seconds if resolvable.
	timeoutCtxVars := map[string]ctxInfo{}
	usedTimeoutCtxVars := map[string]bool{}

	ast.Inspect(fn.Body, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.AssignStmt:
			handleAssign(node, stringVars, timeoutCtxVars)
		case *ast.CallExpr:
			if isReceiveMessageCall(node) {
				c := buildConsumer(node, fn, fset, path, stringVars)
				consumers = append(consumers, c)
			} else {
				// Any other call using a context variable counts as "used
				// again afterward" for that context.
				for _, arg := range node.Args {
					if ident, ok := arg.(*ast.Ident); ok {
						if _, tracked := timeoutCtxVars[ident.Name]; tracked {
							usedTimeoutCtxVars[ident.Name] = true
						}
					}
				}
			}
		}
		return true
	})

	// Attach context-timeout signal to consumers that don't already have an
	// explicit VisibilityTimeout override, preferring a context variable
	// that was actually used again after being created.
	if len(consumers) > 0 {
		for name, used := range usedTimeoutCtxVars {
			if !used {
				continue
			}
			info := timeoutCtxVars[name]
			for i := range consumers {
				if consumers[i].HasVisibilityOverride {
					continue
				}
				consumers[i].HasContextTimeout = true
				if info.hasLit {
					consumers[i].ContextTimeoutSeconds = info.seconds
				}
			}
		}
	}

	return consumers
}

func handleAssign(node *ast.AssignStmt, stringVars map[string]string, timeoutCtxVars map[string]ctxInfo) {
	if len(node.Lhs) == 0 || len(node.Rhs) == 0 {
		return
	}
	// String literal variable: `queueURL := "https://..."` or `var x = "..."`.
	if len(node.Lhs) == 1 && len(node.Rhs) == 1 {
		if ident, ok := node.Lhs[0].(*ast.Ident); ok {
			if lit, ok := node.Rhs[0].(*ast.BasicLit); ok && lit.Kind == token.STRING {
				if s, err := strconv.Unquote(lit.Value); err == nil {
					stringVars[ident.Name] = s
				}
			}
		}
	}

	// context.WithTimeout(ctx, dur) returns (context.Context, CancelFunc).
	if len(node.Lhs) == 2 {
		call, ok := node.Rhs[0].(*ast.CallExpr)
		if !ok {
			return
		}
		if !isContextWithTimeoutCall(call) {
			return
		}
		ctxIdent, ok := node.Lhs[0].(*ast.Ident)
		if !ok || ctxIdent.Name == "_" {
			return
		}
		seconds, hasLit := 0, false
		if len(call.Args) >= 2 {
			seconds, hasLit = literalDurationSeconds(call.Args[1])
		}
		timeoutCtxVars[ctxIdent.Name] = ctxInfo{seconds: seconds, hasLit: hasLit}
	}
}

// isReceiveMessageCall matches `<x>.ReceiveMessage(...)` or
// `<x>.ReceiveMessageWithContext(...)` selector calls, which covers both
// AWS SDK v1 (`sqs.Client.ReceiveMessage`/`ReceiveMessageWithContext`) and
// SDK v2 (`sqs.Client.ReceiveMessage`) call shapes without importing either
// SDK — this is pure syntax matching on the method name.
func isReceiveMessageCall(call *ast.CallExpr) bool {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	return sel.Sel.Name == "ReceiveMessage" || sel.Sel.Name == "ReceiveMessageWithContext"
}

// isContextWithTimeoutCall matches `context.WithTimeout(...)`.
func isContextWithTimeoutCall(call *ast.CallExpr) bool {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	pkgIdent, ok := sel.X.(*ast.Ident)
	if !ok {
		return false
	}
	return pkgIdent.Name == "context" && sel.Sel.Name == "WithTimeout"
}

// literalDurationSeconds resolves a `time.Duration` expression of the
// literal form `<N> * time.Second` (in either operand order) or
// `<N> * time.Millisecond`/`time.Minute`/`time.Hour` to a whole number of
// seconds. Any other expression shape (a variable, a function call, a bare
// `time.Second`) is not resolved and returns (0, false).
func literalDurationSeconds(expr ast.Expr) (int, bool) {
	bin, ok := expr.(*ast.BinaryExpr)
	if !ok || bin.Op != token.MUL {
		return 0, false
	}
	num, unit := bin.X, bin.Y
	n, isNum := intLiteral(num)
	if !isNum {
		n, isNum = intLiteral(unit)
		unit = num
	}
	if !isNum {
		return 0, false
	}
	sel, ok := unit.(*ast.SelectorExpr)
	if !ok {
		return 0, false
	}
	pkgIdent, ok := sel.X.(*ast.Ident)
	if !ok || pkgIdent.Name != "time" {
		return 0, false
	}
	switch sel.Sel.Name {
	case "Second":
		return n, true
	case "Millisecond":
		return n / 1000, true
	case "Minute":
		return n * 60, true
	case "Hour":
		return n * 3600, true
	default:
		return 0, false
	}
}

func intLiteral(expr ast.Expr) (int, bool) {
	lit, ok := expr.(*ast.BasicLit)
	if !ok || lit.Kind != token.INT {
		return 0, false
	}
	n, err := strconv.Atoi(lit.Value)
	if err != nil {
		return 0, false
	}
	return n, true
}

// buildConsumer inspects the arguments of a ReceiveMessage(WithContext) call
// for a struct literal input (directly, or via a preceding variable holding
// one) to extract QueueUrl and an explicit VisibilityTimeout override.
func buildConsumer(call *ast.CallExpr, fn *ast.FuncDecl, fset *token.FileSet, path string, stringVars map[string]string) Consumer {
	pos := fset.Position(call.Pos())
	c := Consumer{
		FuncName: fn.Name.Name,
		Source:   path,
		Position: pos.Line,
	}

	for _, arg := range call.Args {
		lit := resolveCompositeLit(arg)
		if lit == nil {
			continue
		}
		for _, elt := range lit.Elts {
			kv, ok := elt.(*ast.KeyValueExpr)
			if !ok {
				continue
			}
			key, ok := kv.Key.(*ast.Ident)
			if !ok {
				continue
			}
			switch key.Name {
			case "QueueUrl", "QueueURL", "QueueName":
				if s, ok := stringValue(kv.Value, stringVars); ok {
					c.QueueRef = s
				}
			case "VisibilityTimeout":
				if n, ok := intValue(kv.Value); ok {
					c.HasVisibilityOverride = true
					c.VisibilityOverrideSeconds = n
				}
			}
		}
	}

	return c
}

// resolveCompositeLit returns the composite literal an argument expression
// refers to, either directly (`&sqs.ReceiveMessageInput{...}`) or is not
// handled if the argument is a plain identifier — v0.1 requires the input
// struct literal to appear inline at the call site (documented limit).
func resolveCompositeLit(expr ast.Expr) *ast.CompositeLit {
	switch e := expr.(type) {
	case *ast.CompositeLit:
		return e
	case *ast.UnaryExpr:
		if e.Op == token.AND {
			return resolveCompositeLit(e.X)
		}
	}
	return nil
}

// stringValue resolves the QueueUrl/QueueName field value to a literal
// string in three shapes: a direct string literal, a preceding variable
// holding a string literal, or a single-argument pointer-helper call
// wrapping either of those (e.g. `aws.String("...")` from AWS SDK v1, or a
// local helper like `strPtr("...")`, since SDK v2 typically takes string
// values directly and doesn't need one). Any other shape (string
// concatenation, a function call resolving at runtime, an env var lookup)
// is not resolved — see DETAILS.md for this documented limit.
func stringValue(expr ast.Expr, stringVars map[string]string) (string, bool) {
	if lit, ok := expr.(*ast.BasicLit); ok && lit.Kind == token.STRING {
		if s, err := strconv.Unquote(lit.Value); err == nil {
			return s, true
		}
	}
	if ident, ok := expr.(*ast.Ident); ok {
		if s, found := stringVars[ident.Name]; found {
			return s, true
		}
	}
	if call, ok := expr.(*ast.CallExpr); ok && len(call.Args) == 1 {
		return stringValue(call.Args[0], stringVars)
	}
	if unary, ok := expr.(*ast.UnaryExpr); ok && unary.Op == token.AND {
		return stringValue(unary.X, stringVars)
	}
	return "", false
}

func intValue(expr ast.Expr) (int, bool) {
	// Direct literal: VisibilityTimeout: 30
	if n, ok := intLiteral(expr); ok {
		return n, true
	}
	// AWS SDK v1 style pointer helper: aws.Int64(30) / aws.Int32(30)
	if call, ok := expr.(*ast.CallExpr); ok {
		if sel, ok := call.Fun.(*ast.SelectorExpr); ok {
			if pkgIdent, ok := sel.X.(*ast.Ident); ok && pkgIdent.Name == "aws" {
				if strings.HasPrefix(sel.Sel.Name, "Int") && len(call.Args) == 1 {
					return intLiteral(call.Args[0])
				}
			}
		}
	}
	return 0, false
}
