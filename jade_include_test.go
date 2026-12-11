package jade_test

import (
	"bytes"
	"html/template"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/jordanbrauer/jade"
)

// TestIncludeExtensionPrecedence pins decision-12's resolution order for an
// extensionless include: the canonical .pug file wins over the .jade alias,
// and .jade is still found when it is the only candidate on disk.
func TestIncludeExtensionPrecedence(t *testing.T) {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot locate the test source file")
	}
	entry := filepath.Join(filepath.Dir(file), "testdata", "includes", "page.pug")

	emitted, err := jade.ParseFile(entry)
	if err != nil {
		t.Fatalf("jade.ParseFile(%s): %v", entry, err)
	}
	tpl, err := template.New("page").Funcs(jade.RuntimeFuncMap()).Parse(emitted)
	if err != nil {
		t.Fatalf("emitted source is not valid html/template: %v\n%s", err, emitted)
	}
	var out bytes.Buffer
	if err := tpl.Execute(&out, nil); err != nil {
		t.Fatalf("execute emitted template: %v\n%s", err, emitted)
	}

	// widget.pug must win over widget.jade; only-jade.jade is the fallback.
	const want = "<div><p>pug widget</p><p>jade only</p></div>"
	if got := out.String(); got != want {
		t.Fatalf("rendered HTML = %q, want %q\n%s", got, want, emitted)
	}
}
