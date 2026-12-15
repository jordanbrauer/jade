package jade

import (
	"bytes"
	"testing"
)

// TestBindAfterReparse guards the binding pass against a sticky "already
// bound" flag: parsing a second template into the same tree must bind its
// each/range nodes again instead of emitting the unbound fallback.
func TestBindAfterReparse(t *testing.T) {
	tr := newTree("reparse")
	l := newLoader(nil, OutputHTML, nil)
	if err := tr.load(l, []byte("ul\n  each val in Items\n    li= val")); err != nil {
		t.Fatalf("first parse: %v", err)
	}
	var first bytes.Buffer
	if err := tr.emit(&first); err != nil {
		t.Fatalf("first emit: %v", err)
	}
	const wantFirst = "<ul>{{ range $val := .Items }}<li>{{ $val }}</li>{{ end }}</ul>"
	if got := first.String(); got != wantFirst {
		t.Fatalf("first emit = %q, want %q", got, wantFirst)
	}

	if err := tr.load(l, []byte("ul\n  each item in Items\n    li= item")); err != nil {
		t.Fatalf("second parse: %v", err)
	}
	var second bytes.Buffer
	if err := tr.emit(&second); err != nil {
		t.Fatalf("second emit: %v", err)
	}
	const wantSecond = "<ul>{{ range $item := .Items }}<li>{{ $item }}</li>{{ end }}</ul>"
	if got := second.String(); got != wantSecond {
		t.Fatalf("second emit = %q, want %q", got, wantSecond)
	}
}
