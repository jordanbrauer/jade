// Package compile orchestrates the compiler pipeline: load/parse through
// internal/loader and internal/parser, run compile-time filters, apply lowering
// and lexical binding, finalize and emit html/template source through
// internal/emit. It has no dependency on the public jade package; the facade
// adapts public filters and converts diagnostics at the boundary.
package compile

import (
	"bytes"
	"io/fs"
	"net/http"
	"path"
	"strings"

	"github.com/jordanbrauer/jade/internal/emit"
	"github.com/jordanbrauer/jade/internal/loader"
)

// Config is the explicit, immutable configuration for one compilation or
// compiler instance. The public facade maps its options onto this struct.
type Config struct {
	// FS is the filesystem includes and extends resolve through. A nil FS
	// falls back to OS reads through the loader's OS filesystem path.
	FS fs.FS

	// Dir scopes template names and include resolution to a subtree of FS.
	// An empty Dir leaves the supplied template name unchanged, matching the
	// package-level Parse entry points; the public Compiler defaults to ".".
	Dir string

	// Filters is the per-compiler server-side filter registry. A nil map uses
	// DefaultFilters.
	Filters map[string]Filter

	// TabSize is the indentation width in spaces of one tab character.
	TabSize int

	// Emit carries the explicit format tokens and HTML/XML output mode for
	// this compile.
	Emit emit.Config
}

// DefaultConfig builds the explicit, immutable configuration for one compile:
// the supplied filesystem, tab size, default emitter format tokens and the
// requested HTML/XML output mode.
func DefaultConfig(fsys fs.FS, tabSize int, xml bool) Config {
	mode := emit.OutputHTML
	if xml {
		mode = emit.OutputXML
	}
	return Config{
		FS:      fsys,
		TabSize: tabSize,
		Emit: emit.Config{
			Format:     emit.DefaultFormat(),
			OutputMode: mode,
		},
	}
}

// normalized fills defaults for an internal compile request.
func (c Config) normalized() Config {
	if c.Filters == nil {
		c.Filters = DefaultFilters()
	}
	return c
}

// Compile runs the full compile pipeline for one template source.
func Compile(cfg Config, name string, source []byte) (string, error) {
	cfg = cfg.normalized()
	t := newTree(resolvePath(cfg.Dir, name), cfg.Emit)
	return compileTree(t, newLoader(cfg), source)
}

// CompileFile reads a template file through cfg's filesystem and runs the full
// compile pipeline. The template keeps the supplied name, matching
// ParseFileFromFileSystem.
func CompileFile(cfg Config, name string) (string, error) {
	cfg = cfg.normalized()
	l := newLoader(cfg)
	text, err := l.ReadFile(name)
	if err != nil {
		return "", err
	}
	t := newTree(name, cfg.Emit)
	return compileTree(t, l, text)
}

// newLoader builds the internal loader for one compile configuration.
func newLoader(cfg Config) *loader.Loader {
	return loader.New(loader.Config{
		FS:      cfg.FS,
		TabSize: cfg.TabSize,
		XML:     cfg.Emit.OutputMode == emit.OutputXML,
		Filters: filterLookup(cfg.Filters),
	})
}

// compileTree loads source into t through the internal parser/loader, runs the
// lowering and binding passes, and returns the emitted html/template source. A
// failure returns no source at all.
func compileTree(t *tree, l *loader.Loader, text []byte) (string, error) {
	if err := t.load(l, text); err != nil {
		return "", err
	}
	var out bytes.Buffer
	if err := t.emit(&out); err != nil {
		return "", err
	}
	return out.String(), nil
}

// resolvePath resolves a caller template name against the compiler root. An
// empty dir preserves the name as supplied.
func resolvePath(dir, name string) string {
	if dir == "" {
		return name
	}
	if cleanDir(dir) == "." {
		return loader.PathKey(name)
	}
	return loader.PathKey(path.Join(cleanDir(dir), name))
}

// cleanDir normalises a compiler root into a slash-separated path inside the
// filesystem. An empty or root directory becomes ".".
func cleanDir(dir string) string {
	p := strings.TrimPrefix(loader.PathKey(dir), "/")
	if p == "" || p == "." {
		return "."
	}
	return p
}

// httpFileSystem adapts the http.FileSystem API to io/fs so the package-level
// ParseWithFileSystem entry points share the compiler's include resolution.
type httpFileSystem struct{ hfs http.FileSystem }

func (h httpFileSystem) Open(name string) (fs.File, error) {
	return h.hfs.Open(loader.FSPath(name))
}

// HTTPFileSystem adapts an http.FileSystem to an io/fs.FS for the
// package-level filesystem entry points.
func HTTPFileSystem(hfs http.FileSystem) fs.FS {
	return httpFileSystem{hfs}
}
