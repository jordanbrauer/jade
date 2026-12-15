package jade_test

import (
	"testing"

	"github.com/jordanbrauer/jade"
)

// TestBindAfterReparse preserves the binder-reuse coverage through the public
// compiler path: compiling two templates with different each bindings on the
// same compiler and via package Parse must bind each loop rather than leaving
// a sticky bound state behind.
func TestBindAfterReparse(t *testing.T) {
	cases := []struct {
		source string
		want   string
	}{
		{
			source: "ul\n  each val in Items\n    li= val",
			want:   `<ul>{{ range $val := .Items }}<li>{{ $val }}</li>{{ end }}</ul>`,
		},
		{
			source: "ul\n  each item in Items\n    li= item",
			want:   `<ul>{{ range $item := .Items }}<li>{{ $item }}</li>{{ end }}</ul>`,
		},
	}
	compiler := jade.New(nil)
	for i, tc := range cases {
		emitted, err := compiler.Compile("reparse.pug", []byte(tc.source))
		if err != nil {
			t.Fatalf("Compile %d: %v", i, err)
		}
		if emitted != tc.want {
			t.Fatalf("Compile %d = %q, want %q", i, emitted, tc.want)
		}
		parsed, err := jade.Parse("reparse.pug", []byte(tc.source))
		if err != nil {
			t.Fatalf("Parse %d: %v", i, err)
		}
		if parsed != tc.want {
			t.Fatalf("Parse %d = %q, want %q", i, parsed, tc.want)
		}
	}
}
