package expr_test

import (
	"strings"
	"testing"

	"github.com/jordanbrauer/jade/internal/expr"
)

type mapScope map[string]string

func (s mapScope) Resolve(name string) (string, bool) {
	v, ok := s[name]
	return v, ok
}

// TestTranslateSuccess covers the documented expression subset: operators,
// selectors, calls, bracket index/slice, ternaries, quote normalization and
// scope lookup through the narrow Scope contract.
func TestTranslateSuccess(t *testing.T) {
	scope := mapScope{"item": "$item", "key": "$key"}
	cases := []struct {
		name string
		src  string
		want string
	}{
		{name: "bare identifier", src: "Title", want: ".Title"},
		{name: "selector", src: "User.Name", want: ".User.Name"},
		{name: "scoped identifier", src: "item", want: "$item"},
		{name: "explicit variable", src: "$item", want: "$item"},
		{name: "root variable", src: "$", want: "$"},
		{name: "scoped and unbound", src: "item + Title", want: "(add $item .Title)"},
		{name: "add", src: "Count + 1", want: "(add .Count 1)"},
		{name: "sub", src: "Count - 1", want: "(sub .Count 1)"},
		{name: "mul", src: "Count * 2", want: "(mul .Count 2)"},
		{name: "div", src: "Count / 2", want: "(div .Count 2)"},
		{name: "mod", src: "Count % 2", want: "(mod .Count 2)"},
		{name: "neg", src: "-Count", want: "(neg .Count)"},
		{name: "pos", src: "+Count", want: "(pos .Count)"},
		{name: "not", src: "!Hidden", want: "(not .Hidden)"},
		{name: "eq", src: "Count == 2", want: "(eq .Count 2)"},
		{name: "ne", src: "Count != 2", want: "(ne .Count 2)"},
		{name: "lt", src: "Count < 2", want: "(lt .Count 2)"},
		{name: "le", src: "Count <= 2", want: "(le .Count 2)"},
		{name: "gt", src: "Count > 2", want: "(gt .Count 2)"},
		{name: "ge", src: "Count >= 2", want: "(ge .Count 2)"},
		{name: "and", src: "Enabled && !Hidden", want: "(and .Enabled (not .Hidden))"},
		{name: "or", src: "Hidden || Enabled", want: "(or .Hidden .Enabled)"},
		{name: "parentheses", src: "(2 + 3) * 4", want: "(mul ((add 2 3)) 4)"},
		{name: "ternary", src: `Count > 2 ? "many" : "few"`, want: `(ternary (gt .Count 2) "many" "few")`},
		{name: "parenthesized ternary", src: `(Count > 2 ? 'many' : 'few')`, want: `((ternary (gt .Count 2) "many" "few"))`},
		{name: "nested ternary", src: `A ? B ? 'c' : 'd' : 'e'`, want: `(ternary .A (ternary .B "c" "d") "e")`},
		{name: "index", src: "Items[0]", want: "(index .Items 0)"},
		{name: "index string key", src: `Settings["Theme"]`, want: `(index .Settings "Theme")`},
		{name: "index scoped", src: "item[0]", want: "(index $item 0)"},
		{name: "selector after index", src: "Users[0].Name", want: "(index .Users 0).Name"},
		{name: "slice both", src: "Items[1:3]", want: "(slice .Items 1 3)"},
		{name: "slice low only", src: "Items[1:]", want: "(slice .Items 1)"},
		{name: "slice high only", src: "Items[:2]", want: "(slice .Items 0 2)"},
		{name: "slice all", src: "Items[:]", want: "(slice .Items)"},
		{name: "function call", src: "Upper(User.Name)", want: "(Upper .User.Name)"},
		{name: "builtin call", src: "len(Items)", want: "(len .Items)"},
		{name: "method call", src: `User.Greeting("Hello")`, want: `(.User.Greeting "Hello")`},
		{name: "nested call", src: "Upper(item)", want: "(Upper $item)"},
		{name: "single quote normalization", src: `Name == 'Ada'`, want: `(eq .Name "Ada")`},
		{name: "single quote escaped delimiter", src: `Name == 'a\'b'`, want: `(eq .Name "a'b")`},
		{name: "double quote preserved", src: `Name == "x"`, want: `(eq .Name "x")`},
		{name: "raw quote preserved", src: "Name == `raw`", want: "(eq .Name `raw`)"},
		{name: "predeclared identifiers", src: "X == nil && Enabled == true && Hidden == false", want: "(and (and (eq .X nil) (eq .Enabled true)) (eq .Hidden false))"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := expr.Translate(tc.src, scope)
			if err != nil {
				t.Fatalf("Translate(%q) error: %v", tc.src, err)
			}
			if got != tc.want {
				t.Fatalf("Translate(%q) = %q, want %q", tc.src, got, tc.want)
			}
		})
	}
}

// TestTranslateNilScope proves the lookup boundary is optional for standalone
// expression tests: without a scope every bare identifier maps to the data root.
func TestTranslateNilScope(t *testing.T) {
	got, err := expr.Translate("Count + 1", nil)
	if err != nil {
		t.Fatalf("Translate: %v", err)
	}
	if want := "(add .Count 1)"; got != want {
		t.Fatalf("Translate = %q, want %q", got, want)
	}
}

// recordingScope observes which identifiers reach the narrow lookup contract.
type recordingScope struct {
	bound map[string]string
	names []string
}

func (s *recordingScope) Resolve(name string) (string, bool) {
	s.names = append(s.names, name)
	v, ok := s.bound[name]
	return v, ok
}

// TestScopeLookupCoversOnlyBareIdentifiers proves selectors, $variables and
// function names do not go through scope lookup, so the contract stays narrow.
func TestScopeLookupCoversOnlyBareIdentifiers(t *testing.T) {
	scope := &recordingScope{bound: map[string]string{"item": "$item"}}
	if _, err := expr.Translate(`item + Item + $manual + User.Name + Upper(item)`, scope); err != nil {
		t.Fatalf("Translate: %v", err)
	}
	want := []string{"item", "Item", "User", "item"}
	if len(scope.names) != len(want) {
		t.Fatalf("Resolve calls = %v, want %v", scope.names, want)
	}
	for i := range want {
		if scope.names[i] != want[i] {
			t.Fatalf("Resolve calls = %v, want %v", scope.names, want)
		}
	}
}

// TestTranslateUnsupported preserves the documented diagnostics for
// expressions outside the Go subset, including JavaScript syntax.
func TestTranslateUnsupported(t *testing.T) {
	cases := []struct {
		name string
		src  string
		want string
	}{
		{name: "empty", src: "   ", want: "empty expression"},
		{name: "closure", src: "func() {}", want: "closures (function literals) are not supported"},
		{name: "closure call", src: "func() {}()", want: "closures (function literals) are not supported"},
		{name: "composite literal", src: "[]int{1, 2}", want: "composite literals are not supported"},
		{name: "map literal", src: `map[string]int{"a": 1}`, want: "composite literals are not supported"},
		{name: "array literal", src: "[1, 2]", want: "not a supported Go expression"},
		{name: "object literal", src: "{a: 1}", want: "not a supported Go expression"},
		{name: "statement", src: "value := 1", want: "not a supported Go expression"},
		{name: "type assertion", src: "x.(string)", want: "type assertions are not supported"},
		{name: "selector on string", src: `"abc".Len`, want: "selector on a literal or predeclared value is not supported"},
		{name: "selector on bool", src: "true.Name", want: "selector on a literal or predeclared value is not supported"},
		{name: "variadic spread", src: "f(xs...)", want: "variadic call spreads (...) are not supported"},
		{name: "three index slice", src: "a[1:2:3]", want: "three-index slicing is not supported"},
		{name: "imaginary literal", src: "1i", want: "imaginary literals are not supported"},
		{name: "unsupported binary operator", src: "1 & 2", want: "operator & is not supported"},
		{name: "unsupported unary operator", src: "^1", want: "unary operator ^ is not supported"},
		{name: "nested ternary operator", src: "1 + (a ? b : c)", want: "not a supported Go expression"},
		{name: "javascript strict equality", src: "a === b", want: "not a supported Go expression"},
		{name: "unterminated single quote", src: "'abc", want: "unterminated single-quoted string literal"},
		{name: "unterminated raw quote", src: "`abc", want: "unterminated raw string literal"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := expr.Translate(tc.src, nil)
			if err == nil {
				t.Fatalf("Translate(%q) = %q, want error containing %q", tc.src, got, tc.want)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("Translate(%q) error = %q, want it to contain %q", tc.src, err, tc.want)
			}
		})
	}
}

// TestStaticSpreadNonMapKind preserves the compile-time diagnostic classifier
// for &attributes(...) literals and scalar-result expressions.
func TestStaticSpreadNonMapKind(t *testing.T) {
	cases := []struct {
		src  string
		want string
	}{
		{src: `"hello"`, want: "string literal"},
		{src: `'hello'`, want: "string literal"},
		{src: "42", want: "number literal"},
		{src: "1.5", want: "number literal"},
		{src: "-2", want: "number literal"},
		{src: "+2", want: "number literal"},
		{src: "true", want: "bool literal"},
		{src: "false", want: "bool literal"},
		{src: "nil", want: "nil"},
		{src: "(true)", want: "bool literal"},
		{src: "!Enabled", want: "bool expression"},
		{src: "Items[0]", want: ""},
		{src: "Count + 1", want: "number or string expression"},
		{src: "(Count + 1)", want: "number or string expression"},
		{src: "Count == 1", want: "bool expression"},
		{src: "Count > 2 ? 'many' : 'few'", want: ""},
		{src: "func() {}", want: ""},
		{src: "1 +", want: ""},
	}

	for _, tc := range cases {
		if got := expr.StaticSpreadNonMapKind(tc.src); got != tc.want {
			t.Errorf("StaticSpreadNonMapKind(%q) = %q, want %q", tc.src, got, tc.want)
		}
	}
}
