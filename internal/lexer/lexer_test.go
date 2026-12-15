package lexer

import (
	"reflect"
	"testing"

	"github.com/jordanbrauer/jade/internal/syntax"
)

func TestNewUsesExplicitTabSize(t *testing.T) {
	source := []byte("div\n\tp a\n    span b\n")
	cases := []struct {
		name     string
		tabSize  int
		wantDeps []int
	}{
		{name: "tab-is-four", tabSize: 4, wantDeps: []int{0, 4, 4}},
		{name: "tab-is-two", tabSize: 2, wantDeps: []int{0, 2, 4}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			l := New("tabs.pug", source, tc.tabSize)
			var depths []int
			for {
				tok := l.NextItem()
				if tok.Typ == syntax.TokenIdent {
					depths = append(depths, tok.Depth)
				}
				if tok.Typ == syntax.TokenEOF || tok.Typ == syntax.TokenError {
					break
				}
			}
			l.Drain()
			if !reflect.DeepEqual(depths, tc.wantDeps) {
				t.Fatalf("indent depths = %v, want %v", depths, tc.wantDeps)
			}
		})
	}
}
