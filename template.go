// Jade.go - template engine. Package implements Jade-lang templates for generating Go html/template output.
package jade

import (
	"bytes"
	"io"
	"net/http"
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
		jadeTpl, _ := jade.Parse("jade", []byte("doctype 5\n html: body: p Hello #{.Word}!"))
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
	return compileTree(newTree(fname), text)
}

// ParseDialect compiles source with an explicitly selected expression dialect.
// Parse is equivalent to ParseDialect with DialectA, which is the default; B
// is never inferred from the source. Dialect B requires merging
// RuntimeFuncMap into the html/template FuncMap before parsing the emitted
// source.
func ParseDialect(fname string, text []byte, dialect Dialect) (string, error) {
	if !dialect.valid() {
		return "", &Error{Name: fname, Msg: "unknown expression dialect: " + dialect.String()}
	}
	t := newTree(fname)
	t.dialect = dialect
	return compileTree(t, text)
}

// compileTree parses source into t, runs the binding pass and returns the
// emitted html/template source. A failure returns no source at all.
func compileTree(t *tree, text []byte) (string, error) {
	if _, err := t.Parse(text); err != nil {
		return "", err
	}
	bb := new(bytes.Buffer)
	if err := t.emit(bb); err != nil {
		return "", err
	}
	return bb.String(), nil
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
func ParseWithFileSystem(fname string, text []byte, fs http.FileSystem) (str string, err error) {
	outTpl := newTree(fname)
	if fs != nil {
		outTpl.fsys = httpFileSystem{fs}
	}
	return compileTree(outTpl, text)
}

// ParseFileFromFileSystem parse template file in context of a http.FileSystem (supports embedded files)
func ParseFileFromFileSystem(fname string, fs http.FileSystem) (str string, err error) {
	if fs == nil {
		return ParseFile(fname)
	}
	text, err := readFile(fname, httpFileSystem{fs})
	if err != nil {
		return "", err
	}
	return ParseWithFileSystem(fname, text, fs)
}

// emit runs the binding pass and writes the tree's html/template source.
// Failures are source-located diagnostics: emission never panics out of the
// package and never writes compiler error text into the template.
func (t *tree) emit(b io.Writer) (err error) {
	defer t.recover(&err)
	t.bind()
	t.Root.WriteIn(b)
	return nil
}
