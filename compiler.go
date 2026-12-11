package jade

import (
	"io/fs"
	"net/http"
	"path"
	"strings"
)

// Compiler compiles Pug templates to html/template source, resolving include
// and extends through a caller-supplied filesystem.
//
// The caller owns the filesystem and any theme overlay: the compiler reads only
// through the fs.FS it was given, so two compilers over different overlays
// cannot see each other's files. Include and extends paths resolve relative to
// the template that contains them.
//
// A Compiler holds no per-compile state, so one value is safe for concurrent
// use.
type Compiler struct {
	fsys    fs.FS
	dir     string
	dialect Dialect
}

// Option configures a Compiler.
type Option func(*Compiler)

// WithDir scopes the compiler to dir inside its filesystem. Template names
// passed to Compile or Preprocess resolve relative to dir, and includes and
// extends resolve relative to the containing template. The default is the
// filesystem root, ".".
//
// Given WithDir("views"), Compile("pages/home.pug", src) resolves includes
// against views/pages/ and a diagnostic names the resolved path
// (views/pages/home.pug).
func WithDir(dir string) Option {
	return func(c *Compiler) {
		c.dir = cleanDir(dir)
	}
}

// WithDialect selects the expression dialect for templates compiled by this
// compiler. The default is DialectA; DialectB is never inferred. Dialect B
// requires merging RuntimeFuncMap into the html/template FuncMap before
// parsing the emitted source.
func WithDialect(d Dialect) Option {
	return func(c *Compiler) {
		c.dialect = d
	}
}

// httpFileSystem adapts the legacy http.FileSystem API to io/fs so the
// package-level ParseWithFileSystem entry points share the compiler's include
// resolution. name is normalised the same way as any other template path.
type httpFileSystem struct{ hfs http.FileSystem }

func (h httpFileSystem) Open(name string) (fs.File, error) {
	return h.hfs.Open(fsPath(name))
}

// New builds an FS-aware compiler. Templates are named relative to the
// filesystem root (or to WithDir) and includes resolve over fsys, so an
// embed.FS, os.DirFS or merged theme overlay all work without touching the OS
// filesystem. A nil filesystem falls back to the OS filesystem, matching the
// package-level Parse API.
func New(fsys fs.FS, opts ...Option) *Compiler {
	c := &Compiler{fsys: fsys, dir: "."}
	for _, opt := range opts {
		if opt != nil {
			opt(c)
		}
	}
	return c
}

// Compile compiles one template, resolving includes and extends through the
// compiler's filesystem. It returns valid html/template source or a
// *jade.Error; a failed compile returns no source.
func (c *Compiler) Compile(name string, source []byte) (string, error) {
	if !c.dialect.valid() {
		return "", &Error{Name: name, Msg: "unknown expression dialect: " + c.dialect.String()}
	}
	t := newTree(c.path(name))
	t.fsys = c.fsys
	t.dialect = c.dialect
	return compileTree(t, source)
}

// Preprocess is the hex/view.Preprocessor-compatible method: it has the
// Preprocessor(name string, source []byte) (string, error) shape, so a compiler
// can be bound directly with view.WithPreprocessor(".pug", compiler.Preprocess).
func (c *Compiler) Preprocess(name string, source []byte) (string, error) {
	return c.Compile(name, source)
}

// path resolves a caller template name against the compiler root.
func (c *Compiler) path(name string) string {
	if c.dir == "." {
		return pathKey(name)
	}
	return pathKey(path.Join(c.dir, name))
}

// cleanDir normalises a compiler root into a slash-separated path inside the
// filesystem. An empty or root directory becomes ".".
func cleanDir(dir string) string {
	p := strings.TrimPrefix(pathKey(dir), "/")
	if p == "" || p == "." {
		return "."
	}
	return p
}
