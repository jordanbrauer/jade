package jade

import (
	"bytes"
	"strings"
	"testing"
)

// TestBindAfterReparse guards the binding pass against a sticky "already
// bound" flag: parsing a second template into the same tree must bind its
// each/range nodes again instead of emitting the unbound fallback.
func TestBindAfterReparse(t *testing.T) {
	tr := newTree("reparse")
	if _, err := tr.Parse([]byte("ul\n  each val in Items\n    li= val")); err != nil {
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

	if _, err := tr.Parse([]byte("ul\n  each item in Items\n    li= item")); err != nil {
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

// TestNodeTypeString guards the generated stringer table in config_string.go:
// every node type must have a name and the last index must equal the name
// string's length, or String() panics for the newest node type.
func TestNodeTypeString(t *testing.T) {
	for nt := nodeText; nt <= nodeFilter; nt++ {
		got := nt.String()
		if strings.HasPrefix(got, "NodeType(") {
			t.Errorf("nodeType(%d).String() = %q, want a name", nt, got)
		}
	}
	if got, want := nodeMixinBlock.String(), "NodeMixinBlock"; got != want {
		t.Errorf("nodeMixinBlock.String() = %q, want %q", got, want)
	}
	if got, want := nodeFilter.String(), "NodeFilter"; got != want {
		t.Errorf("nodeFilter.String() = %q, want %q", got, want)
	}
	if got, want := int(_NodeType_index[len(_NodeType_index)-1]), len(_NodeType_name); got != want {
		t.Errorf("last node-type index = %d, want the name length %d", got, want)
	}
}
