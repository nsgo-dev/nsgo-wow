// Package lower emits target tokens from a deliberately small Go AST subset.
// It accepts only packages/native intrinsics. There is no raw-script escape.
package lower

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

type Inputs struct {
	VM, Program []byte
	Config      map[string]string
	Locales     map[string]map[string]string
	Parent      string
	Deferred    string
}
type writer struct {
	strings.Builder
	fs  *token.FileSet
	err error
	in  Inputs
}

func (w *writer) t(words ...string) {
	for _, s := range words {
		w.WriteString(s)
		w.WriteByte(' ')
	}
}
func (w *writer) fail(n ast.Node, problem string) {
	if w.err == nil {
		w.err = fmt.Errorf("%s: %s (%T)", w.fs.Position(n.Pos()), problem, n)
	}
}

const nativePath = "github.com/nsgo-dev/nsgo-wow/packages/native"

// Check adapters against the same SDK that the Go editor sees. No external
// packages or Go runtime are available to these modules.
type Compiler struct{ sdk *types.Package }

func New(root string) (*Compiler, error) {
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, filepath.Join(root, "packages/native/native.go"), nil, 0)
	if err != nil {
		return nil, err
	}
	var cfg types.Config
	sdk, err := cfg.Check(nativePath, fs, []*ast.File{f}, nil)
	if err != nil {
		return nil, err
	}
	return &Compiler{sdk}, nil
}
func (c *Compiler) Import(path string) (*types.Package, error) {
	if path != nativePath {
		return nil, fmt.Errorf("unsupported adapter import %s", path)
	}
	return c.sdk, nil
}
func (c *Compiler) Compile(dir string, in Inputs) ([]byte, error) {
	files, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	w := &writer{fs: token.NewFileSet(), in: in}
	w.t("local", "v_Name", ",", "v_Private", "=", "...", ";")
	if in.Deferred != "" {
		// The options TOC has a different namespace. Bind the original module's
		// private table so callbacks see the same Name and subscriptions.
		w.t("v_Name", "=", quote(in.Deferred), ";", "v_Private", "=", "_G", "[", quote("NSGoWoW"), "]", "[", quote("registry"), "]", "[", "v_Name", "]", "[", quote("view"), "]", ";")
	}
	if len(in.Locales) > 0 {
		w.localize()
	}
	var syntax []*ast.File
	var decls []ast.Decl
	var funcs []*ast.FuncDecl
	for _, file := range files {
		if !strings.HasSuffix(file.Name(), ".go") || strings.HasSuffix(file.Name(), "_test.go") {
			continue
		}
		f, err := parser.ParseFile(w.fs, filepath.Join(dir, file.Name()), nil, 0)
		if err != nil {
			return nil, err
		}
		syntax = append(syntax, f)
		if f.Name.Name != "main" {
			return nil, fmt.Errorf("%s: expected main package", dir)
		}
		for _, d := range f.Decls {
			switch v := d.(type) {
			case *ast.FuncDecl:
				if v.Recv != nil || v.Body == nil || v.Type.TypeParams != nil {
					w.fail(v, "unsupported function")
				}
				funcs = append(funcs, v)
				w.t("local", id(v.Name.Name), ";")
			case *ast.GenDecl:
				if v.Tok == token.IMPORT {
					for _, sp := range v.Specs {
						imp := sp.(*ast.ImportSpec)
						if imp.Name == nil || imp.Name.Name != "." || imp.Path.Value != strconv.Quote(nativePath) {
							w.fail(imp, "only a dot import of packages/native is allowed")
						}
					}
				} else {
					decls = append(decls, d)
				}
			}
		}
	}
	if w.err != nil {
		return nil, w.err
	}
	if len(syntax) == 0 {
		return nil, fmt.Errorf("%s: no adapter files", dir)
	}
	cfg := types.Config{Importer: c}
	if _, err = cfg.Check("main", w.fs, syntax, nil); err != nil {
		return nil, err
	}
	for _, v := range decls {
		w.decl(v)
	}
	main := false
	for _, f := range funcs {
		if f.Name.Name == "main" {
			main = true
		}
		w.t(id(f.Name.Name), "=")
		w.function(f.Type, f.Body)
		w.t(";", "\n")
	}
	if w.err != nil {
		return nil, w.err
	}
	if !main {
		return nil, fmt.Errorf("%s: missing main", dir)
	}
	w.t(id("main"), "(", ")", "\n")
	return []byte(w.String()), nil
}
func id(s string) string {
	switch s {
	case "true", "false", "nil":
		return s
	}
	return "v_" + s
}
func quote(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c < 32 || c == '"' || c == '\\' || c == 127 {
			fmt.Fprintf(&b, "\\%03d", c)
		} else {
			b.WriteByte(c)
		}
	}
	b.WriteByte('"')
	return b.String()
}
func (w *writer) list(args []ast.Expr) {
	for i, e := range args {
		if i > 0 {
			w.t(",")
		}
		w.expr(e)
	}
}
func (w *writer) function(ft *ast.FuncType, b *ast.BlockStmt) {
	w.t("function", "(")
	sep := false
	for _, p := range ft.Params.List {
		if _, ok := p.Type.(*ast.Ellipsis); ok || len(p.Names) == 0 {
			w.fail(p, "expected named, fixed parameters")
		}
		for _, n := range p.Names {
			if sep {
				w.t(",")
			}
			w.t(id(n.Name))
			sep = true
		}
	}
	w.t(")")
	w.block(b)
	w.t("end")
}
func (w *writer) decl(d ast.Decl) {
	g, ok := d.(*ast.GenDecl)
	if !ok || (g.Tok != token.VAR && g.Tok != token.CONST) {
		w.fail(d, "unsupported declaration")
		return
	}
	for _, sp := range g.Specs {
		v, ok := sp.(*ast.ValueSpec)
		if !ok || len(v.Names) != 1 {
			w.fail(sp, "declare one value at a time")
			continue
		}
		w.t("local", id(v.Names[0].Name), "=")
		if len(v.Values) == 1 {
			w.expr(v.Values[0])
		} else {
			switch fmt.Sprint(v.Type) {
			case "V":
				w.t("nil")
			case "string":
				w.t(quote(""))
			case "int", "float64":
				w.t("0")
			case "bool":
				w.t("false")
			default:
				w.fail(v, "unsupported zero value")
			}
		}
		w.t(";", "\n")
	}
}
func (w *writer) block(b *ast.BlockStmt) {
	for _, stmt := range b.List {
		w.stmt(stmt)
		if _, ok := stmt.(*ast.DeclStmt); ok {
			continue
		}
		w.t(";", "\n")
	}
}
func nativeResults(fn ast.Expr) bool {
	switch f := fn.(type) {
	case *ast.Ident:
		return f.Name == "Call"
	case *ast.SelectorExpr:
		return f.Sel.Name == "Do"
	}
	return false
}
func (w *writer) stmt(stmt ast.Stmt) {
	switch v := stmt.(type) {
	case *ast.ExprStmt:
		if c, ok := v.X.(*ast.CallExpr); ok {
			w.call(c, true)
		} else {
			w.fail(v, "expected call")
		}
	case *ast.DeclStmt:
		w.decl(v.Decl)
	case *ast.AssignStmt:
		if v.Tok == token.DEFINE {
			w.t("local")
		} else if v.Tok != token.ASSIGN {
			w.fail(v, "use plain assignment")
		}
		if len(v.Lhs) > 1 && v.Tok == token.DEFINE && len(v.Rhs) == 1 {
			// Use one native call for a consistent snapshot. Requiring a fresh
			// declaration keeps discarded values local to this block.
			if wrap, ok := v.Rhs[0].(*ast.CallExpr); ok && len(wrap.Args) == 1 {
				if f, ok := wrap.Fun.(*ast.Ident); ok && f.Name == "Results"+strconv.Itoa(len(v.Lhs)) {
					if c, ok := wrap.Args[0].(*ast.CallExpr); ok {
						if nativeResults(c.Fun) {
							w.list(v.Lhs)
							w.t("=")
							w.call(c, true)
							return
						}
					}
				}
			}
		}
		if len(v.Lhs) != 1 || len(v.Rhs) != 1 {
			w.fail(v, "assign one value at a time")
			return
		}
		w.list(v.Lhs)
		w.t("=")
		w.list(v.Rhs)
	case *ast.IncDecStmt:
		w.expr(v.X)
		w.t("=")
		w.expr(v.X)
		if v.Tok == token.INC {
			w.t("+")
		} else {
			w.t("-")
		}
		w.t("1")
	case *ast.IfStmt:
		if v.Init != nil {
			w.fail(v, "unsupported if initializer")
		}
		w.t("if")
		w.expr(v.Cond)
		w.t("then")
		w.block(v.Body)
		if v.Else != nil {
			w.t("else")
			w.stmt(v.Else)
		}
		w.t("end")
	case *ast.BlockStmt:
		w.block(v)
	case *ast.ForStmt:
		if v.Init != nil || v.Post != nil || v.Cond == nil {
			w.fail(v, "use a condition-only loop")
			return
		}
		w.t("while")
		w.expr(v.Cond)
		w.t("do")
		w.block(v.Body)
		w.t("end")
	case *ast.ReturnStmt:
		w.t("return")
		w.list(v.Results)
	case *ast.BranchStmt:
		if v.Tok != token.BREAK || v.Label != nil {
			w.fail(v, "unsupported branch")
		} else {
			w.t("break")
		}
	default:
		w.fail(v, "unsupported statement")
	}
}

var ops = map[token.Token]string{token.EQL: "==", token.NEQ: "~=", token.LSS: "<", token.LEQ: "<=", token.GTR: ">", token.GEQ: ">=", token.LAND: "and", token.LOR: "or", token.ADD: "+", token.SUB: "-", token.MUL: "*", token.QUO: "/", token.REM: "%"}

func (w *writer) expr(e ast.Expr) {
	switch v := e.(type) {
	case *ast.BasicLit:
		switch v.Kind {
		case token.STRING:
			s, _ := strconv.Unquote(v.Value)
			w.t(quote(s))
		case token.INT, token.FLOAT:
			w.t(strings.ReplaceAll(v.Value, "_", ""))
		default:
			w.fail(v, "unsupported literal")
		}
	case *ast.Ident:
		if v.Name == "World" {
			w.t("_G")
		} else {
			w.t(id(v.Name))
		}
	case *ast.ParenExpr:
		w.t("(")
		w.expr(v.X)
		w.t(")")
	case *ast.FuncLit:
		w.function(v.Type, v.Body)
	case *ast.UnaryExpr:
		w.t("(")
		if v.Op == token.NOT {
			w.t("not")
		} else if v.Op == token.SUB {
			w.t("-")
		} else {
			w.fail(v, "unsupported unary operator")
		}
		w.expr(v.X)
		w.t(")")
	case *ast.BinaryExpr:
		if ops[v.Op] == "" {
			w.fail(v, "unsupported binary operator")
			return
		}
		w.t("(")
		w.expr(v.X)
		w.t(ops[v.Op])
		w.expr(v.Y)
		w.t(")")
	case *ast.CallExpr:
		w.call(v, false)
	default:
		w.fail(v, "unsupported expression")
	}
}

var symbol = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_]*$`)

func (w *writer) name(v ast.Expr, dotted bool) string {
	if l, ok := v.(*ast.BasicLit); ok && l.Kind == token.STRING {
		s, _ := strconv.Unquote(l.Value)
		for _, p := range strings.Split(s, ".") {
			if !symbol.MatchString(p) {
				w.fail(l, "invalid API name")
			}
		}
		if !dotted && strings.Contains(s, ".") {
			w.fail(v, "invalid method")
		}
		return s
	}
	w.fail(v, "expected a literal API name")
	return ""
}
func (w *writer) call(v *ast.CallExpr, multi bool) {
	a := v.Args
	if v.Ellipsis.IsValid() {
		w.fail(v, "unsupported spread")
		return
	}
	switch f := v.Fun.(type) {
	case *ast.Ident:
		switch f.Name {
		case "VM", "Program":
			chunk := w.in.Program
			if f.Name == "VM" {
				chunk = w.in.VM
			}
			if len(chunk) == 0 {
				w.fail(v, "missing compiler input")
				return
			}
			w.t("(", "function", "(", ")", "\n")
			w.Write(chunk)
			w.t("\n", "end", ")", "(", ")")
			return
		case "L":
			key := w.name(a[0], false)
			if _, ok := w.in.Locales["enUS"][key]; !ok {
				w.fail(v, "missing English message "+key)
				return
			}
			w.t("v_Private", "[", quote("messages"), "]", "[", quote(key), "]")
			return
		case "Config":
			w.config()
			return
		case "Wrap":
			w.expr(a[0])
			return
		case "Table":
			w.t("{", "}")
			return
		case "Cat":
			if len(a) == 0 {
				w.fail(v, "Cat requires arguments")
				return
			}
			w.t("(")
			for i, x := range a {
				if i > 0 {
					w.t("..")
				}
				w.expr(x)
			}
			w.t(")")
			return
		case "Results2", "Results3", "Results4", "Results8", "Results9", "Results12":
			w.fail(v, "use ResultsN with Call or Do in a short declaration")
			return
		case "Nth":
			c, ok := a[1].(*ast.CallExpr)
			if !ok {
				w.fail(v, "Nth expects a call")
				return
			}
			w.t("(", "select", "(")
			w.expr(a[0])
			w.t(",")
			w.call(c, true)
			w.t(")", ")")
			return
		case "Text":
			w.t("tostring")
		case "Number":
			w.t("tonumber")
		case "Format":
			w.t("string", ".", "format")
		case "Call":
			if len(a) == 0 {
				w.fail(v, "Call requires a function")
				return
			}
			if !multi {
				w.t("(")
			}
			w.t(w.name(a[0], true), "(")
			w.list(a[1:])
			w.t(")")
			if !multi {
				w.t(")")
			}
			return
		default:
			w.t(id(f.Name))
		}
	case *ast.SelectorExpr:
		if f.Sel.Name == "Has" {
			w.t("(", "not", "not")
			w.expr(f.X)
			w.t(")")
			return
		}
		w.expr(f.X)
		switch f.Sel.Name {
		case "Get", "Set":
			w.t("[")
			w.expr(a[0])
			w.t("]")
			if f.Sel.Name == "Set" {
				w.t("=")
				w.expr(a[1])
			}
			return
		case "Do":
			w.t(":", w.name(a[0], false))
			a = a[1:]
		case "Invoke":
		default:
			w.fail(f, "unsupported method")
		}
	default:
		w.fail(v, "unsupported callee")
	}
	w.t("(")
	w.list(a)
	w.t(")")
}
func (w *writer) config() { w.dictionary(w.in.Config) }
func (w *writer) dictionary(values map[string]string) {
	w.t("{")
	for _, k := range slices.Sorted(maps.Keys(values)) {
		w.t("[", quote(k), "]", "=", quote(values[k]), ",")
	}
	w.t("}")
}

// The options module reuses its parent's dictionary. Locale selection occurs
// before initializers so labels cached by the roster use the correct language.
func (w *writer) localize() {
	suite := []string{"_G", "[", quote("NSGoWoW"), "]"}
	target := []string{"v_Private", "[", quote("messages"), "]", "="}
	if w.in.Parent != "" {
		w.t(target...)
		w.t(suite...)
		w.t("[", quote("registry"), "]", "[", quote(w.in.Parent), "]", "[", quote("messages"), "]", ";")
		return
	}
	w.t("local", "addonLocale", "=")
	w.t(suite...)
	w.t("[", quote("locale"), "]", "(", ")", ";")
	for _, code := range slices.Sorted(maps.Keys(w.in.Locales)) {
		if code == "enUS" {
			continue
		}
		w.t("if", "addonLocale", "==", quote(code), "then")
		w.t(target...)
		w.dictionary(w.in.Locales[code])
		w.t("else")
	}
	w.t(target...)
	w.dictionary(w.in.Locales["enUS"])
	for i := 1; i < len(w.in.Locales); i++ {
		w.t("end")
	}
	w.t(";")
}
