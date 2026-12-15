// Jade.go - template engine. Package implements Jade-lang templates for generating Go html/template output.
package jade

import (
	"bytes"
	"io"
	"io/fs"
	"net/http"

	"github.com/jordanbrauer/jade/internal/emit"
	"github.com/jordanbrauer/jade/internal/loader"
)

/*
Parse parses the template definition string to construct a representation of the template for execution.

Trivial usage:

	package main

	import (
		"fmt"
		"html/template"
		"net/http"

		"github.com/jordanbrauer/jade"
	)

	func handler(w http.ResponseWriter, r *http.Request) {
		jadeTpl, _ := jade.Parse("jade", []byte("doctype 5\n html: body: p Hello #{Word}!"))
		goTpl, _ := template.New("html").Parse(jadeTpl)

		goTpl.Execute(w, struct{ Word string }{"jade"})
	}

	func main() {
		http.HandleFunc("/", handler)
		http.ListenAndServe(":8080", nil)
	}

Output:

	<!DOCTYPE html><html><body><p>Hello jade!</p></body></html>
*/
func Parse(fname string, text []byte) (string, error) {
	return compileTree(newTree(fname), newLoader(nil, OutputHTML, nil), text)
}

// newLoader builds the internal loader for one compile configuration.
func newLoader(fsys fs.FS, mode OutputMode, filters map[string]Filter) *loader.Loader {
	return loader.New(loader.Config{
		FS:       fsys,
		TabSize:  TabSize,
		XML:      mode == OutputXML,
		Filters:  filterLookup(filters),
		ReadFile: ReadFunc,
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

// Preprocess compiles Pug source without a caller-supplied filesystem, which is
// the shape a view engine's Preprocessor hook expects. It is equivalent to
// Parse: includes and extends that are not absolute resolve against the OS
// filesystem via ReadFunc. Callers that load templates from an embed.FS or an
// overlay
// should build a Compiler with New and bind its Preprocess method instead.
func Preprocess(name string, source []byte) (string, error) {
	return Parse(name, source)
}

// ParseFile parse the jade template file in given filename
func ParseFile(fname string) (string, error) {
	text, err := ReadFunc(fname)
	if err != nil {
		return "", err
	}
	return Parse(fname, text)
}

// ParseWithFileSystem parse in context of a http.FileSystem (supports embedded files)
func ParseWithFileSystem(fname string, text []byte, hfs http.FileSystem) (str string, err error) {
	var fsys fs.FS
	if hfs != nil {
		fsys = httpFileSystem{hfs}
	}
	return compileTree(newTree(fname), newLoader(fsys, OutputHTML, nil), text)
}

// ParseFileFromFileSystem parse template file in context of a http.FileSystem (supports embedded files)
func ParseFileFromFileSystem(fname string, hfs http.FileSystem) (str string, err error) {
	if hfs == nil {
		return ParseFile(fname)
	}
	l := newLoader(httpFileSystem{hfs}, OutputHTML, nil)
	text, err := l.ReadFile(fname)
	if err != nil {
		return "", err
	}
	return compileTree(newTree(fname), l, text)
}

// emit runs lowering, binding and post-bind finalization, then writes the tree's
// html/template source through internal/emit with explicit configuration.
// Failures are source-located diagnostics: emission never panics out of the
// package and never writes compiler error text into the template.
func (t *tree) emit(b io.Writer) (err error) {
	defer t.recover(&err)
	t.lower()
	if err := t.bind(); err != nil {
		return err
	}
	t.finalize()
	out, err := emit.Emit(t.Root, emitConfig(t.mode))
	if err != nil {
		if ee, ok := err.(*emit.Error); ok {
			return t.diagnosticAt(ee.Source, ee.Pos, "%s", ee.Msg)
		}
		return t.diagnostic(0, "%v", err)
	}
	_, err = io.WriteString(b, out)
	return err
}
