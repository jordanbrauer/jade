// Jade.go - template engine. Package implements Jade-lang templates for generating Go html/template output.
package jade

import (
	"io/fs"
	"net/http"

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

// packageConfig captures the legacy package-level globals for one compile.
func packageConfig() compile.Config {
	return compile.Config{
		TabSize:  TabSize,
		ReadFile: ReadFunc,
		Emit:     emitConfig(OutputHTML),
	}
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
