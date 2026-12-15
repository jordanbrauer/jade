// Package loader owns template path resolution and filesystem access for the
// compiler. It resolves includes and extends over an fs.FS (or the OS fallback),
// applies the .pug/.jade and raw include extension policy, detects include and
// extends cycles, and composes included and extended files through the parser's
// narrow resolver boundary.
package loader

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/jordanbrauer/jade/internal/ast"
	"github.com/jordanbrauer/jade/internal/parser"
	"github.com/jordanbrauer/jade/internal/syntax"
)

// Config configures a Loader.
type Config struct {
	// FS is the filesystem includes and extends resolve through. A nil FS
	// falls back to ReadFile (or os.ReadFile when ReadFile is nil), matching
	// the package-level compiler API.
	FS fs.FS

	// TabSize is the indentation width in spaces of one tab character.
	TabSize int

	// XML selects XML output-mode parse diagnostics.
	XML bool

	// Filters resolves compile-time server-side filters by name.
	Filters parser.FilterLookup

	// ReadFile reads from the OS filesystem when FS is nil.
	ReadFile func(name string) ([]byte, error)
}

// Loader resolves and parses templates and their include/extends graph. A
// Loader holds only configuration; each Load call uses its own path stack and
// shared parse tables, so one Loader is safe for concurrent use.
type Loader struct {
	fsys       fs.FS
	tabSize    int
	xml        bool
	filters    parser.FilterLookup
	readFileFn func(name string) ([]byte, error)
}

// New builds a Loader from cfg.
func New(cfg Config) *Loader {
	read := cfg.ReadFile
	if read == nil {
		read = os.ReadFile
	}
	return &Loader{
		fsys:       cfg.FS,
		tabSize:    cfg.TabSize,
		xml:        cfg.XML,
		filters:    cfg.Filters,
		readFileFn: read,
	}
}

// Result is the loaded template graph: the composed root AST, the root source
// and the shared block/mixin tables assembled across includes and extends.
type Result struct {
	Root       *ast.List
	Source     *ast.Source
	Blocks     map[string]*ast.List
	BlockOrder *[]*ast.List
	Mixins     map[string]*ast.Mixin
}

// Load parses name/source and resolves its include/extends graph. A failed load
// returns a *parser.Error diagnostic with source location and cause preserved.
func (l *Loader) Load(name string, source []byte) (res *Result, err error) {
	defer l.recover(&err, name)
	rootPath := PathKey(name)
	s := &session{
		loader: l,
		shared: parser.NewShared(),
		stack:  []string{rootPath},
	}
	r, err := s.parse(name, rootPath, source, 0)
	if err != nil {
		return nil, err
	}
	return &Result{
		Root:       r.Root,
		Source:     r.Source,
		Blocks:     s.shared.Blocks,
		BlockOrder: s.shared.BlockOrder,
		Mixins:     s.shared.Mixins,
	}, nil
}

// ReadFile reads one template file through the loader's filesystem (or OS
// fallback when FS is nil). name is normalized the same way as a template path.
func (l *Loader) ReadFile(name string) ([]byte, error) {
	return l.readFile(PathKey(name))
}

// recover converts any unexpected panic from filesystem or parser internals
// into a diagnostic, matching the compiler's never-panic contract.
func (l *Loader) recover(errp *error, name string) {
	e := recover()
	if e == nil {
		return
	}
	switch v := e.(type) {
	case *parser.Error:
		*errp = v
	case error:
		*errp = &parser.Error{Name: name, Msg: "internal compiler error: " + v.Error(), Err: v}
	default:
		*errp = &parser.Error{Name: name, Msg: fmt.Sprintf("internal compiler error: %v", v)}
	}
}

type session struct {
	loader *Loader
	shared *parser.Shared
	stack  []string // resolved template paths, root first
}

// parse parses one template file, delegating include/extends to this session.
func (s *session) parse(name, resolvedPath string, source []byte, mixinDepth int) (*parser.Result, error) {
	return parser.Parse(source, parser.Options{
		Name:       name,
		Path:       resolvedPath,
		TabSize:    s.loader.tabSize,
		XML:        s.loader.xml,
		Filters:    s.loader.filters,
		Resolver:   s,
		MixinDepth: mixinDepth,
	}, s.shared)
}

// Resolve implements parser.Resolver. It owns extension policy, raw includes,
// template loading, cycle detection and shared block/mixin composition.
func (s *session) Resolve(req parser.Request) (*ast.List, error) {
	if req.Verb == parser.ExtendsVerb {
		return s.parseSubFile(req)
	}
	switch ext := path.Ext(PathKey(req.Target)); ext {
	case ".jade", ".pug", "":
		return s.parseSubFile(req)
	case ".js", ".css", ".tpl", ".md":
		// Raw includes are inlined verbatim; they are never compiled as Pug.
		_, bb, err := s.resolveInclude(req.Path, req.Target)
		if err != nil {
			return nil, s.diagCause(req, err, "%s %q: %v", req.Verb, req.Target, err)
		}
		ln := ast.NewList(req.Source, req.Pos)
		// Raw includes are verbatim content, not escaped Pug text. Mark them
		// like raw markup lines so XML output mode emits them as trusted raw
		// XML while HTML output mode keeps the same passthrough emission.
		ln.Append(ast.NewText(req.Source, req.Pos, bb, syntax.TokenHTMLTag))
		return ln, nil
	default:
		return nil, s.diag(req, "include %q: file extension %q is not supported", req.Target, ext)
	}
}

// parseSubFile loads an included or extended Pug template, rejects cycles, and
// parses it into this session's shared tables.
func (s *session) parseSubFile(req parser.Request) (*ast.List, error) {
	resolved, bb, err := s.resolveInclude(req.Path, req.Target)
	if err != nil {
		return nil, s.diagCause(req, err, "%s %q: %v", req.Verb, req.Target, err)
	}
	for _, seen := range s.stack {
		if seen == resolved {
			chain := append(append([]string(nil), s.stack...), resolved)
			return nil, s.diag(req, "%s cycle: %s", req.Verb, strings.Join(chain, " -> "))
		}
	}
	s.stack = append(s.stack, resolved)
	defer func() { s.stack = s.stack[:len(s.stack)-1] }()
	res, err := s.parse(resolved, resolved, bb, req.MixinDepth)
	if err != nil {
		return nil, err
	}
	return res.Root, nil
}

// resolveInclude resolves path relative to the including template's directory,
// preferring the canonical .pug extension over the .jade alias when the path
// has no extension. It returns the resolved path and the file's bytes.
func (s *session) resolveInclude(from, target string) (string, []byte, error) {
	base := from
	if base == "" {
		base = "."
	}
	joined := PathKey(path.Join(path.Dir(base), target))
	if path.Ext(joined) != "" {
		bb, err := s.readFile(joined)
		return joined, bb, err
	}
	var missing error
	for _, ext := range []string{".pug", ".jade"} {
		bb, err := s.readFile(joined + ext)
		if err == nil {
			return joined + ext, bb, nil
		}
		if !errors.Is(err, fs.ErrNotExist) {
			return joined, nil, err
		}
		missing = err
	}
	return joined, nil, fmt.Errorf("no %s.pug or %s.jade file found (%w)", joined, joined, missing)
}

// readFile reads a template or raw include through the configured filesystem.
// A nil filesystem means the OS, which is what the package-level Parse API has
// always used.
func (s *session) readFile(fname string) ([]byte, error) {
	return s.loader.readFile(fname)
}

func (l *Loader) readFile(fname string) ([]byte, error) {
	if l.fsys == nil {
		return l.readFileFn(fname)
	}
	return fs.ReadFile(l.fsys, FSPath(fname))
}

// diag builds a loader diagnostic at the include/extends token's source
// position in the including template.
func (s *session) diag(req parser.Request, format string, args ...interface{}) *parser.Error {
	name := ""
	line, col := 0, 0
	if req.Source != nil {
		name = req.Source.Name
		line, col = req.Source.LineCol(req.Pos)
	}
	return &parser.Error{Name: name, Line: line, Col: col, Msg: fmt.Sprintf(format, args...)}
}

// diagCause is diag with an underlying cause attached for errors.Is.
func (s *session) diagCause(req parser.Request, cause error, format string, args ...interface{}) *parser.Error {
	diag := s.diag(req, format, args...)
	diag.Err = cause
	return diag
}

// PathKey normalises a template path so include-cycle detection compares
// resolved paths rather than their spelling.
func PathKey(p string) string {
	return path.Clean(filepath.ToSlash(p))
}

// FSPath turns a resolved template path into an fs.FS path: slash-separated,
// relative to the filesystem root and clean. It never escapes upwards because
// include paths are joined relative to the including template.
func FSPath(name string) string {
	p := PathKey(name)
	p = strings.TrimPrefix(p, "/")
	if p == "" || p == "." {
		return "."
	}
	return p
}
