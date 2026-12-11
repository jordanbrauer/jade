package jade_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/jordanbrauer/jade"
)

// compilerErrorMarkers are the placeholder strings upstream emitted into the
// template when it could not compile a construct. None of them may ever appear
// in emitted source again.
var compilerErrorMarkers = []string{
	"{{ Error malformed each:",
	"{{ Error Cond",
	"{{ Error Code",
}

// FuzzParse asserts the compiler's crash and error-reporting contract on
// arbitrary input:
//
//   - Parse never panics; a panic that is not converted into a diagnostic
//     would fail the run instead of returning;
//   - a failed compile returns no template source, so a caller cannot render a
//     half-built template;
//   - a diagnostic is a source-located *jade.Error, not an internal failure;
//   - successful output never contains the retired compiler error placeholders.
//
// Run it for a while with:
//
//	go test -run FuzzParse -fuzz FuzzParse -fuzztime 60s .
func FuzzParse(f *testing.F) {
	seeds := []string{
		"",
		"\n\n",
		"p hi\n",
		"div\n  p one\n  p two\n",
		"div\n    p a\n  p b\n",
		"div\n \tp mixed\n",
		"doctype 5\nhtml: body: p hi\n",
		"ul\n  each val in .Items\n    li= val\n",
		"ul\n  each val, key in .Items\n    li= key\n",
		"ul\n  each item\n    li= item\n",
		"a(href='/') link\n",
		"a(id='x' class=.Class)&attributes(.A)\n",
		"a(href=`/docs/${.Slug}`) Docs\n",
		"p #{.Name} and !{.HTML}\n",
		"p Total: #{}\n",
		"while .N < 4\n  li x\n",
		"mixin card(title)\n  .card= title\n+card('x')\n",
		"//- comment\n// visible\np x\n",
		"script.\n  var x = `a${b}`;\n",
		"div\n\tp tabbed\n",
		"p=\n",
		"include missing-target\n",
		"p \\#{not-supported}\n",
	}
	for _, seed := range seeds {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, source string) {
		emitted, err := jade.Parse("fuzz/input.pug", []byte(source))
		if err != nil {
			if emitted != "" {
				t.Fatalf("failed compile returned emitted source:\n%s", emitted)
			}
			var diag *jade.Error
			if !errors.As(err, &diag) {
				t.Fatalf("error is not a *jade.Error: %T %v", err, err)
			}
			if strings.Contains(diag.Msg, "internal compiler error") {
				t.Fatalf("input reached a panic path: %v", err)
			}
			// Every diagnostic Parse returns is source-located.
			if diag.Name == "" {
				t.Fatalf("diagnostic does not name a template: %v", err)
			}
			if diag.Line < 1 {
				t.Fatalf("diagnostic is not source-located: %v", err)
			}
			return
		}
		for _, marker := range compilerErrorMarkers {
			if strings.Contains(emitted, marker) {
				t.Fatalf("emitted source contains compiler error text %q:\n%s", marker, emitted)
			}
		}
	})
}
