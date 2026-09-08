package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"strings"
)

// consumerParamNames are parameter names whose presence, on a function with
// no other recognized handler shape, is a weak (warning-only) signal that
// the function is a message/event consumer callback.
var consumerParamNames = map[string]bool{
	"msg": true, "message": true, "event": true,
}

// CheckGoFile scans one Go source file for entrypoint functions with no
// visible OpenTelemetry span creation in their body.
func CheckGoFile(path string, ignores IgnoreSet) ([]Finding, error) {
	src, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", path, err)
	}
	lines := strings.Split(string(src), "\n")

	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, path, src, 0)
	if err != nil {
		// A file that doesn't parse as Go is skipped rather than failing the
		// whole run — best-effort static scanning, not a Go compiler.
		return nil, nil
	}

	var findings []Finding

	visit := func(fd *ast.FuncDecl) {
		if fd.Body == nil {
			return
		}
		line := fset.Position(fd.Pos()).Line
		lineText := ""
		if line-1 < len(lines) {
			lineText = lines[line-1]
		}
		if HasInlineIgnore(lineText) || ignores.Ignored(path, line) {
			return
		}

		bodyText := string(src[fd.Body.Pos()-1 : fd.Body.End()-1])
		hasSpan := strings.Contains(bodyText, "tracer.Start(")

		shape, isHandler := goHandlerShape(fd.Type)
		if isHandler {
			if !hasSpan {
				findings = append(findings, Finding{
					Code:     "OS001",
					Severity: Blocker,
					File:     path,
					Line:     line,
					Object:   fmt.Sprintf("func %s", fd.Name.Name),
					Message: fmt.Sprintf(
						"%s %q looks like an HTTP handler (%s) but has no tracer.Start(...) call anywhere in its body",
						"function", fd.Name.Name, shape,
					),
				})
			}
			return
		}

		if !hasSpan && goConsumerShape(fd.Type) {
			findings = append(findings, Finding{
				Code:     "OS002",
				Severity: Warning,
				File:     path,
				Line:     line,
				Object:   fmt.Sprintf("func %s", fd.Name.Name),
				Message: fmt.Sprintf(
					"function %q has a parameter named like a message/event payload but no tracer.Start(...) call anywhere in its body — verify this isn't an uninstrumented consumer callback",
					fd.Name.Name,
				),
			})
		}
	}

	for _, decl := range f.Decls {
		if fd, ok := decl.(*ast.FuncDecl); ok {
			visit(fd)
		}
	}

	sortFindings(findings)
	return findings, nil
}

// goHandlerShape reports whether a function signature matches a recognized
// HTTP handler shape, and a short description of which one.
func goHandlerShape(ft *ast.FuncType) (string, bool) {
	params := ft.Params.List
	var flat []ast.Expr
	for _, p := range params {
		n := len(p.Names)
		if n == 0 {
			n = 1
		}
		for i := 0; i < n; i++ {
			flat = append(flat, p.Type)
		}
	}

	switch len(flat) {
	case 2:
		// net/http, chi, gorilla/mux: func(w http.ResponseWriter, r *http.Request)
		if typeIs(flat[0], "http", "ResponseWriter") && ptrTypeIs(flat[1], "http", "Request") {
			return "net/http-style handler(w http.ResponseWriter, r *http.Request)", true
		}
	case 1:
		// gin: func(c *gin.Context)
		if ptrTypeIs(flat[0], "gin", "Context") {
			return "gin handler(c *gin.Context)", true
		}
		// echo: func(c echo.Context) error
		if typeIs(flat[0], "echo", "Context") {
			return "echo handler(c echo.Context)", true
		}
	}
	return "", false
}

// goConsumerShape reports whether a function has at least one parameter
// whose name suggests a message/event-consumer callback.
func goConsumerShape(ft *ast.FuncType) bool {
	for _, p := range ft.Params.List {
		for _, n := range p.Names {
			if consumerParamNames[strings.ToLower(n.Name)] {
				return true
			}
		}
	}
	return false
}

// typeIs reports whether e is the selector expression pkg.Name.
func typeIs(e ast.Expr, pkg, name string) bool {
	sel, ok := e.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	id, ok := sel.X.(*ast.Ident)
	return ok && id.Name == pkg && sel.Sel.Name == name
}

// ptrTypeIs reports whether e is *pkg.Name.
func ptrTypeIs(e ast.Expr, pkg, name string) bool {
	star, ok := e.(*ast.StarExpr)
	if !ok {
		return false
	}
	return typeIs(star.X, pkg, name)
}
