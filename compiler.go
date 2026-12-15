package jade

import (
	"io/fs"

	"github.com/jordanbrauer/jade/internal/compile"
)

// defaultTabSize is the indentation width in spaces of one tab character for
// every compile that does not supply an explicit width.
const defaultTabSize = 4

// OutputMode selects how the compiler emits values and doctypes. It is
// orthogonal to the single Go expression language: parsing, scope binding and
// expression translation are identical in both modes.
type OutputMode int

const (
	// OutputHTML is the default html/template escaping mode.
	OutputHTML OutputMode = iota
	// OutputXML emits XML-escaped text and attributes for XML documents. The
	// emitted source is still html/template, with XML values marked trusted so
	// html/template's HTML contextual escaper does not re-escape or HTML-filter
	// them.
	OutputXML
)

// compileConfig builds the explicit, immutable per-compile configuration for
// the facade: the output filesystem, the default tab width, and the default
// format tokens with the requested HTML/XML output mode.
func compileConfig(fsys fs.FS, mode OutputMode) compile.Config {
	return compile.DefaultConfig(fsys, defaultTabSize, mode == OutputXML)
}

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
	filters map[string]compile.Filter
	mode    OutputMode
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
		if dir == "" {
			dir = "."
		}
		c.dir = dir
	}
}

// WithOutputMode configures the compiler output mode. OutputHTML is the
// default. OutputXML makes `doctype xml` emit the XML declaration and escapes
// text and attribute values with XML rules (see docs/compiler-api.md). The
// expression language does not change.
func WithOutputMode(mode OutputMode) Option {
	return func(c *Compiler) {
		c.mode = mode
	}
}

// New builds an FS-aware compiler. Templates are named relative to the
// filesystem root (or to WithDir) and includes resolve over fsys, so an
// embed.FS, os.DirFS or merged theme overlay all work without touching the OS
// filesystem. A nil filesystem falls back to the OS filesystem, matching the
// package-level Parse API.
func New(fsys fs.FS, opts ...Option) *Compiler {
	c := &Compiler{fsys: fsys, dir: ".", filters: compile.DefaultFilters()}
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
	cfg := compileConfig(c.fsys, c.mode)
	cfg.Dir = c.dir
	cfg.Filters = c.filters
	return compileWith(cfg, name, source)
}

// Preprocess is a Preprocessor-compatible method: it has the
// Preprocessor(name string, source []byte) (string, error) shape, so a compiler
// can be bound directly to a view engine's preprocessor hook.
func (c *Compiler) Preprocess(name string, source []byte) (string, error) {
	return c.Compile(name, source)
}
