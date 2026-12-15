// Package jade compiles Pug-shaped templates to Go html/template source.
package jade

import (
	"io/fs"
	"net/http"
	"os"

	"github.com/jordanbrauer/jade/internal/compile"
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
	return compileWith(packageConfig(), fname, text)
}

// packageConfig builds the explicit per-compile configuration for the
// package-level entry points: HTML output mode, the default tab width, and the
// OS filesystem when includes need resolving.
func packageConfig() compile.Config {
	return compileConfig(nil, OutputHTML)
}

// compileWith delegates one compile to internal/compile and converts its
// diagnostic to the public *Error contract.
func compileWith(cfg compile.Config, name string, source []byte) (string, error) {
	out, err := compile.Compile(cfg, name, source)
	if err != nil {
		return "", convertError(err)
	}
	return out, nil
}

// Preprocess compiles Pug source without a caller-supplied filesystem, which is
// the shape a view engine's Preprocessor hook expects. It is equivalent to
// Parse: includes and extends resolve against the OS filesystem. Callers that
// load templates from an embed.FS or an overlay should build a Compiler with
// New and bind its Preprocess method instead.
func Preprocess(name string, source []byte) (string, error) {
	return Parse(name, source)
}

// ParseFile parses the jade template file in the given filename.
func ParseFile(fname string) (string, error) {
	text, err := os.ReadFile(fname)
	if err != nil {
		return "", err
	}
	return Parse(fname, text)
}

// ParseWithFileSystem parse in context of a http.FileSystem (supports embedded files)
func ParseWithFileSystem(fname string, text []byte, hfs http.FileSystem) (str string, err error) {
	var fsys fs.FS
	if hfs != nil {
		fsys = compile.HTTPFileSystem(hfs)
	}
	cfg := packageConfig()
	cfg.FS = fsys
	return compileWith(cfg, fname, text)
}

// ParseFileFromFileSystem parse template file in context of a http.FileSystem (supports embedded files)
func ParseFileFromFileSystem(fname string, hfs http.FileSystem) (str string, err error) {
	if hfs == nil {
		return ParseFile(fname)
	}
	cfg := packageConfig()
	cfg.FS = compile.HTTPFileSystem(hfs)
	out, err := compile.CompileFile(cfg, fname)
	if err != nil {
		return "", convertError(err)
	}
	return out, nil
}
