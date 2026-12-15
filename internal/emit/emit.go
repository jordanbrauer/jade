package emit

import (
	"bytes"
	"fmt"
	"html"
	"strconv"
	"strings"

	"github.com/jordanbrauer/jade/internal/ast"
	"github.com/jordanbrauer/jade/internal/runtime"
	"github.com/jordanbrauer/jade/internal/syntax"
)

// Error reports an emission invariant failure at a source position. Lowering
// and binding catch user-facing diagnostics before emission; the root package
// maps this back to its public error type using Source and Pos.
type Error struct {
	Source *ast.Source
	Pos    syntax.Pos
	Msg    string
}

func (e *Error) Error() string { return e.Msg }

// Emit renders root to html/template source using the explicit config.
func Emit(root ast.Node, cfg Config) (string, error) {
	e := &emitter{cfg: cfg}
	if err := e.node(root); err != nil {
		return "", err
	}
	return e.buf.String(), nil
}

type emitter struct {
	cfg Config
	buf bytes.Buffer
}

func nodeError(n ast.Node, format string, args ...any) error {
	return &Error{Source: n.Origin(), Pos: n.Offset(), Msg: fmt.Sprintf(format, args...)}
}

func (e *emitter) nodes(ns []ast.Node) error {
	for _, n := range ns {
		if err := e.node(n); err != nil {
			return err
		}
	}
	return nil
}

func (e *emitter) node(n ast.Node) error {
	switch v := n.(type) {
	case *ast.List:
		return e.nodes(v.Nodes)
	case *ast.Mixin:
		return e.mixin(v)
	case *ast.MixinBlock:
		if !v.Resolved {
			return nodeError(v, "mixin block placeholder was not resolved")
		}
		return e.nodes(v.Nodes)
	case *ast.Tag:
		return e.tag(v)
	case *ast.Cond:
		return e.cond(v)
	case *ast.Case:
		return e.caseNode(v)
	case *ast.Code:
		return e.code(v)
	case *ast.Text:
		e.text(v)
		return nil
	case *ast.Doctype:
		e.doctype(v)
		return nil
	case *ast.Filter:
		fmt.Fprintf(&e.buf, e.cfg.Format.CodeUnescaped, strconv.Quote(v.HTML))
		return nil
	case *ast.Block:
		if !v.Resolved {
			return nodeError(v, "block %q was not resolved", v.Name)
		}
		return e.nodes(v.Nodes)
	default:
		return nodeError(n, "unsupported node %T", n)
	}
}

func (e *emitter) mixin(l *ast.Mixin) error {
	var attr = new(bytes.Buffer)
	if len(l.AttrName) > 0 {
		fmt.Fprint(attr, e.cfg.Format.MixinVarBgn)
		for k, name := range l.AttrName {
			if k >= len(l.AttrCode) {
				break
			}
			fmt.Fprintf(attr, e.cfg.Format.MixinVar, name, l.AttrCode[k])
		}
		fmt.Fprint(attr, e.cfg.Format.MixinVarEnd)
	}
	fmt.Fprintf(&e.buf, e.cfg.Format.MixinBgn, attr)
	if err := e.nodes(l.Nodes); err != nil {
		return err
	}
	fmt.Fprint(&e.buf, e.cfg.Format.MixinEnd)
	return nil
}

func (e *emitter) cond(l *ast.Cond) error {
	switch l.CondType {
	case syntax.TokenIf:
		fmt.Fprintf(&e.buf, e.cfg.Format.CondIf, l.Cond)
	case syntax.TokenUnless:
		fmt.Fprintf(&e.buf, e.cfg.Format.CondUnless, l.Cond)
	case syntax.TokenWhile:
		fmt.Fprintf(&e.buf, e.cfg.Format.CondWhile, l.Cond)
	case syntax.TokenFor, syntax.TokenEach, syntax.TokenForIfNotContain:
		switch {
		case l.ForVal == "":
			return nodeError(l, "malformed each: %q", l.Cond)
		case l.ForKey == "":
			fmt.Fprintf(&e.buf, e.cfg.Format.CondFor, l.ForVal, l.ForExpr)
		default:
			fmt.Fprintf(&e.buf, e.cfg.Format.CondForKV, l.ForKey, l.ForVal, l.ForExpr)
		}
	default:
		return nodeError(l, "unsupported conditional node %s", l.CondType)
	}
	if err := e.nodes(l.Nodes); err != nil {
		return err
	}
	fmt.Fprint(&e.buf, e.cfg.Format.CondEnd)
	return nil
}

func (e *emitter) caseNode(l *ast.Case) error {
	if len(l.Branches) == 0 {
		return nodeError(l, "case has no when branch")
	}
	if l.VarName == "" {
		return nodeError(l, "case node %q was not bound", l.Cond)
	}
	fmt.Fprintf(&e.buf, e.cfg.Format.CondCase, l.VarName, l.Cond, l.VarName, l.Branches[0].Cond)
	if err := e.nodes(l.Branches[0].Nodes); err != nil {
		return err
	}
	for _, br := range l.Branches[1:] {
		fmt.Fprintf(&e.buf, e.cfg.Format.CodeCaseWhen, l.VarName, br.Cond)
		if err := e.nodes(br.Nodes); err != nil {
			return err
		}
	}
	if l.HasDefault {
		fmt.Fprint(&e.buf, e.cfg.Format.CodeCaseDef)
		if err := e.nodes(l.Default); err != nil {
			return err
		}
	}
	fmt.Fprint(&e.buf, e.cfg.Format.CondEnd)
	return nil
}

func (e *emitter) code(n *ast.Code) error {
	switch n.CodeType {
	case syntax.TokenCodeBuffered:
		if e.cfg.OutputMode == OutputXML {
			fmt.Fprintf(&e.buf, e.cfg.Format.CodeXMLBuffered, string(n.Code))
		} else {
			fmt.Fprintf(&e.buf, e.cfg.Format.CodeBuffered, string(n.Code))
		}
	case syntax.TokenCodeUnescaped:
		fmt.Fprintf(&e.buf, e.cfg.Format.CodeUnescaped, string(n.Code))
	case syntax.TokenCode:
		fmt.Fprintf(&e.buf, e.cfg.Format.CodeLongcode, string(n.Code))
	case syntax.TokenElse:
		fmt.Fprint(&e.buf, e.cfg.Format.CodeElse)
	case syntax.TokenElseIf:
		fmt.Fprintf(&e.buf, e.cfg.Format.CodeElseIf, string(n.Code))
	case syntax.TokenForElse:
		fmt.Fprint(&e.buf, e.cfg.Format.CodeForElse)
	default:
		return nodeError(n, "unsupported code node %s", n.CodeType)
	}
	return nil
}

func (e *emitter) text(n *ast.Text) {
	if e.cfg.OutputMode == OutputXML {
		switch n.TextType {
		case syntax.TokenHTMLTag:
			fmt.Fprintf(&e.buf, e.cfg.Format.CodeUnescaped, strconv.Quote(string(n.Text)))
			return
		case syntax.TokenComment:
			fmt.Fprintf(&e.buf, e.cfg.Format.CodeUnescaped, strconv.Quote("<!--"+string(n.Text)+"-->"))
			return
		default:
			fmt.Fprint(&e.buf, runtime.EscapeXMLString(string(n.Text)))
			return
		}
	}
	switch n.TextType {
	case syntax.TokenComment:
		fmt.Fprintf(&e.buf, e.cfg.Format.TextComment, n.Text)
	default:
		if !e.cfg.GolangMode {
			fmt.Fprintf(&e.buf, e.cfg.Format.TextStr, n.Text)
		} else {
			fmt.Fprintf(&e.buf, e.cfg.Format.TextStr, bytes.Replace(n.Text, []byte("`"), []byte("`+\"`\"+`"), -1))
		}
	}
}

func (e *emitter) doctype(d *ast.Doctype) {
	doc, xmlDecl := doctypeFor(d.Text, e.cfg.OutputMode)
	if xmlDecl {
		fmt.Fprintf(&e.buf, e.cfg.Format.CodeUnescaped, strconv.Quote(doc))
		return
	}
	fmt.Fprintf(&e.buf, e.cfg.Format.TextStr, doc)
}

func doctypeFor(text string, mode OutputMode) (doc string, xmlDecl bool) {
	txt := strings.Trim(text, " ")
	if len(txt) == 0 {
		return `<!DOCTYPE html>`, false
	}
	sls := strings.SplitN(txt, " ", 2)
	switch sls[0] {
	case "5", "html":
		doc = `<!DOCTYPE html%s>`
	case "xml":
		if mode == OutputXML && len(sls) == 1 {
			return `<?xml version="1.0" encoding="utf-8"?>`, true
		}
		doc = `<?xml version="1.0" encoding="utf-8"%s?>`
	case "1.1", "xhtml":
		doc = `<!DOCTYPE html PUBLIC "-//W3C//DTD XHTML 1.1//EN" "http://www.w3.org/TR/xhtml11/DTD/xhtml11.dtd"%s>`
	case "basic":
		doc = `<!DOCTYPE html PUBLIC "-//W3C//DTD XHTML Basic 1.1//EN" "http://www.w3.org/TR/xhtml-basic/xhtml-basic11.dtd"%s>`
	case "strict":
		doc = `<!DOCTYPE html PUBLIC "-//W3C//DTD XHTML 1.0 Strict//EN" "http://www.w3.org/TR/xhtml1/DTD/xhtml1-strict.dtd"%s>`
	case "frameset":
		doc = `<!DOCTYPE html PUBLIC "-//W3C//DTD XHTML 1.0 Frameset//EN" "http://www.w3.org/TR/xhtml1/DTD/xhtml1-frameset.dtd"%s>`
	case "transitional":
		doc = `<!DOCTYPE html PUBLIC "-//W3C//DTD XHTML 1.0 Transitional//EN" "http://www.w3.org/TR/xhtml1/DTD/xhtml1-transitional.dtd"%s>`
	case "mobile":
		doc = `<!DOCTYPE html PUBLIC "-//WAPFORUM//DTD XHTML Mobile 1.2//EN" "http://www.openmobilealliance.org/tech/DTD/xhtml-mobile12.dtd"%s>`
	case "4", "4strict":
		doc = `<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd"%s>`
	case "4frameset":
		doc = `<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01 Frameset//EN" "http://www.w3.org/TR/html4/frameset.dtd"%s>`
	case "4transitional":
		doc = `<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01 Transitional//EN" "http://www.w3.org/TR/html4/loose.dtd"%s>`
	}
	if doc == "" {
		return fmt.Sprintf("<!DOCTYPE %s>", txt), false
	}
	if len(sls) == 2 {
		return fmt.Sprintf(doc, " "+sls[1]), false
	}
	return fmt.Sprintf(doc, ""), false
}

func (e *emitter) tag(l *ast.Tag) error {
	var attr = new(bytes.Buffer)
	hasSpread := len(l.Spreads) > 0
	if hasSpread {
		// With a spread, every attribute is handed to the helper in source
		// order so Pug merge rules can resolve collisions at execution time.
		fmt.Fprint(attr, e.cfg.Format.TagArgBgn)
		var baseArgs []string
		for k, name := range l.AttrName {
			code := l.AttrCode[k]
			expr := ""
			mode := "dynamic"
			if bound := l.AttrBoundAt(k); bound != nil {
				if l.AttrUesc[k] {
					expr = printExpr(bound)
					mode = "unesc"
				} else {
					expr = segmentsExpr(bound)
					mode = "interp"
				}
			} else if ast.IsQuoteQuoted(code) {
				if val, ok := ast.AttrLiteral(code); ok {
					expr = strconv.Quote(val)
					if l.AttrUesc[k] {
						mode = "raw"
					} else {
						mode = "lit"
					}
				}
			}
			if expr == "" {
				if l.AttrUesc[k] {
					mode = "unesc"
				}
				if name == "class" || name == "id" {
					expr = strings.TrimSpace(code)
				} else {
					expr = "(print " + strings.TrimSpace(code) + ")"
				}
			}
			baseArgs = append(baseArgs, strconv.Quote(name), expr, strconv.Quote(mode))
		}
		baseList := "(list"
		if len(baseArgs) > 0 {
			baseList += " " + strings.Join(baseArgs, " ")
		}
		baseList += ")"
		args := []string{baseList}
		for _, spread := range l.Spreads {
			args = append(args, spread.Expr)
		}
		fmt.Fprintf(attr, "{{ spreadAttrs %s }}", strings.Join(args, " "))
		fmt.Fprint(attr, e.cfg.Format.TagArgEnd)
	} else if len(l.AttrName) > 0 {
		fmt.Fprint(attr, e.cfg.Format.TagArgBgn)
		for k, name := range l.AttrName {
			if bound := l.AttrBoundAt(k); bound != nil {
				if e.cfg.OutputMode == OutputXML {
					expr := combinedExpr(bound)
					fmt.Fprintf(attr, "{{ xmlAttr %s (%s) }}", strconv.Quote(name), expr)
					continue
				}
				if l.AttrUesc[k] {
					fmt.Fprintf(attr, e.cfg.Format.TagArgUne, name, printExpr(bound))
					continue
				}
				fmt.Fprintf(attr, ` %s="`, name)
				for _, seg := range bound.Parts {
					if !seg.Dynamic {
						fmt.Fprint(attr, html.EscapeString(seg.Lit))
						continue
					}
					if seg.Trusted {
						fmt.Fprintf(attr, e.cfg.Format.CodeUnescaped, seg.Expr)
					} else {
						fmt.Fprintf(attr, e.cfg.Format.CodeBuffered, seg.Expr)
					}
				}
				fmt.Fprint(attr, `"`)
				continue
			}
			if ast.IsQuoteQuoted(l.AttrCode[k]) {
				if arg, ok := ast.AttrLiteral(l.AttrCode[k]); ok {
					if e.cfg.OutputMode == OutputXML {
						if !l.AttrUesc[k] {
							arg = runtime.EscapeXMLString(arg)
						}
					} else if !l.AttrUesc[k] {
						arg = html.EscapeString(arg)
					}
					fmt.Fprintf(attr, e.cfg.Format.TagArgStr, name, arg)
					continue
				}
			}
			if e.cfg.OutputMode == OutputXML {
				expr := strings.TrimSpace(l.AttrCode[k])
				fmt.Fprintf(attr, "{{ xmlAttr %s (%s) }}", strconv.Quote(name), expr)
				continue
			}
			attrStr := l.AttrCode[k]
			if l.AttrUesc[k] {
				fmt.Fprintf(attr, e.cfg.Format.TagArgUne, name, attrStr)
			} else {
				fmt.Fprintf(attr, e.cfg.Format.TagArgEsc, name, attrStr)
			}
		}
		fmt.Fprint(attr, e.cfg.Format.TagArgEnd)
	}
	switch l.TagType {
	case syntax.TokenTagVoid:
		fmt.Fprintf(&e.buf, e.cfg.Format.TagVoid, l.TagName, attr)
	case syntax.TokenTagVoidInline:
		fmt.Fprintf(&e.buf, e.cfg.Format.TagVoid, l.TagName, attr)
	default:
		fmt.Fprintf(&e.buf, e.cfg.Format.TagBgn, l.TagName, attr)
		if err := e.nodes(l.Nodes); err != nil {
			return err
		}
		fmt.Fprintf(&e.buf, e.cfg.Format.TagEnd, l.TagName)
	}
	return nil
}

// printExpr renders the segments as one html/template concatenation
// expression. printf with %v per segment avoids fmt.Sprint inserting spaces
// between adjacent non-string operands.
func printExpr(v *ast.AttrValue) string {
	format := make([]byte, 0, len(v.Parts)*2)
	args := make([]string, 0, len(v.Parts))
	for _, p := range v.Parts {
		if p.Dynamic {
			format = append(format, "%v"...)
			args = append(args, p.Expr)
			continue
		}
		if p.Lit != "" {
			format = append(format, "%v"...)
			args = append(args, strconv.Quote(p.Lit))
		}
	}
	if len(args) == 0 {
		return `""`
	}
	parts := make([]string, 0, len(args)+2)
	parts = append(parts, "printf", strconv.Quote(string(format)))
	parts = append(parts, args...)
	return "(" + strings.Join(parts, " ") + ")"
}

// segmentsExpr renders the segments as nested template-data lists for
// spreadAttrs mode "interp".
func segmentsExpr(v *ast.AttrValue) string {
	parts := make([]string, 0, len(v.Parts)+1)
	parts = append(parts, "list")
	for _, p := range v.Parts {
		switch {
		case !p.Dynamic:
			parts = append(parts, `(list "lit" `+strconv.Quote(p.Lit)+`)`)
		case p.Trusted:
			parts = append(parts, `(list "trust" `+p.Expr+`)`)
		default:
			parts = append(parts, `(list "esc" `+p.Expr+`)`)
		}
	}
	return "(" + strings.Join(parts, " ") + ")"
}

// combinedExpr keeps a single dynamic segment as a direct expression and
// concatenates anything else with print.
func combinedExpr(v *ast.AttrValue) string {
	if len(v.Parts) == 1 && v.Parts[0].Dynamic {
		return v.Parts[0].Expr
	}
	return printExpr(v)
}
