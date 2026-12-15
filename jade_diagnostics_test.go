package jade_test

import (
	"errors"
	"io/fs"
	"strconv"
	"strings"
	"testing"

	"github.com/jordanbrauer/jade"
)

// TestParseDiagnostics pins the source location and message of the diagnostics
// raised for malformed input and unsupported constructs. Every diagnostic is a
// *jade.Error that names the template, the 1-based Pug line and a column, and
// the rendered error text starts with "file:line:column: ".
func TestParseDiagnostics(t *testing.T) {
	cases := []struct {
		name     string
		source   string
		wantLine int
		wantCol  int
		wantMsg  string
	}{
		{
			name:     "unsupported-while",
			source:   "ul\n  while N < 4\n    li x\n",
			wantLine: 2,
			wantCol:  9,
			wantMsg:  "while is not supported; use each ... in ... for iteration",
		},
		{
			// case is supported; the malformed shapes are diagnosed instead.
			// A "when" outside a case block points at the branch value.
			name:     "case-when-outside-case",
			source:   "p x\nwhen 1\n  p a\n",
			wantLine: 2,
			wantCol:  6,
			wantMsg:  `"when" must be a direct child of a case block`,
		},
		{
			name:     "case-default-outside-case",
			source:   "p x\ndefault\n  p a\n",
			wantLine: 2,
			wantCol:  1,
			wantMsg:  `"default" must be a direct child of a case block`,
		},
		{
			name:     "case-without-when",
			source:   "case N\n  default\n    p a\n",
			wantLine: 1,
			wantCol:  6,
			wantMsg:  "case needs at least one when branch",
		},
		{
			name:     "case-body-is-not-a-branch",
			source:   "case N\n  p x\n",
			wantLine: 2,
			wantCol:  3,
			wantMsg:  "case body must be a when or default branch",
		},
		{
			name:     "case-when-without-value",
			source:   "case N\n  when\n    p x\n",
			wantLine: 2,
			wantCol:  7,
			wantMsg:  "when is missing a value",
		},
		{
			name:     "case-when-multiple-values",
			source:   "case N\n  when 1, 2\n    p x\n",
			wantLine: 2,
			wantCol:  8,
			wantMsg:  "multiple when values are not supported",
		},
		{
			name:     "case-when-after-default",
			source:   "case N\n  when 1\n    p a\n  default\n    p b\n  when 2\n    p c\n",
			wantLine: 6,
			wantCol:  8,
			wantMsg:  "when after default is unreachable",
		},
		{
			name:     "case-duplicate-default",
			source:   "case N\n  when 1\n    p a\n  default\n    p b\n  default\n    p c\n",
			wantLine: 6,
			wantCol:  3,
			wantMsg:  "duplicate default branch in case block",
		},
		{
			name:     "case-empty-head",
			source:   "case\n  when 1\n    p x\n",
			wantLine: 1,
			wantCol:  5,
			wantMsg:  "case needs a condition",
		},
		{
			// A lexer error inside a case body is reported as itself instead of
			// being masked by the case-body shape diagnostic.
			name:     "case-body-indentation",
			source:   "case N\n    when 1\n  default\n    p x\n",
			wantLine: 3,
			wantCol:  3,
			wantMsg:  "inconsistent indentation: 2 space(s) does not continue an enclosing line",
		},
		{
			// A lexer error at a branch depth is reported as itself; without the
			// itemError arm it would be mislabelled as a case-body shape error.
			name:     "case-branch-level-lexer-error",
			source:   "case N\n  when 1\n    p a\n  = \n",
			wantLine: 4,
			wantCol:  5,
			wantMsg:  "buffered code is missing an expression",
		},
		{
			name:     "case-comment-between-branches",
			source:   "case N\n  when 1\n    p a\n  // note\n  when 2\n    p b\n",
			wantLine: 4,
			wantCol:  5,
			wantMsg:  "a comment cannot appear directly inside a case block",
		},
		{
			name:     "attr-spread-non-map-literal",
			source:   "a#x(href='/')&attributes('A')\n",
			wantLine: 1,
			wantCol:  14,
			wantMsg:  "&attributes expects a map value, got string literal",
		},
		{
			name:     "attr-spread-empty",
			source:   "a&attributes()\n",
			wantLine: 1,
			wantCol:  2,
			wantMsg:  "&attributes is missing an expression",
		},
		{
			name:     "unsupported-filter",
			source:   ":go:func(a string) x\nh1= T\n",
			wantLine: 1,
			wantCol:  2,
			wantMsg:  ":go filter is not supported",
		},
		{
			name:     "unsupported-unbuffered-code",
			source:   "h1= T\n- $x := 1\n",
			wantLine: 2,
			wantCol:  3,
			wantMsg:  "unbuffered code is not supported",
		},
		{
			name:     "malformed-indentation-dedent",
			source:   "div\n    p a\n  p b\n",
			wantLine: 3,
			wantCol:  3,
			wantMsg:  "inconsistent indentation: 2 space(s) does not continue an enclosing line",
		},
		{
			name:     "malformed-indentation-mixed",
			source:   "div\n \tp x\n",
			wantLine: 2,
			wantCol:  3,
			wantMsg:  "inconsistent indentation: line mixes tabs and spaces",
		},
		{
			name:     "malformed-each",
			source:   "ul\n  each item\n    li= item\n",
			wantLine: 2,
			wantCol:  8,
			wantMsg:  `malformed each: expected "val in expr" or "val, key in expr"`,
		},
		{
			name:     "empty-buffered-code",
			source:   "h1= T\np=\n",
			wantLine: 2,
			wantCol:  3,
			wantMsg:  "buffered code is missing an expression",
		},
		{
			name:     "empty-interpolation",
			source:   "p Total: #{}\n",
			wantLine: 1,
			wantCol:  12,
			wantMsg:  "buffered code is missing an expression",
		},
		{
			// Columns count runes, not bytes: "p ✓ #{}" puts the empty
			// interpolation at the seventh column although the checkmark is
			// three bytes wide.
			name:     "rune-column",
			source:   "p ✓ #{}\n",
			wantLine: 1,
			wantCol:  7,
			wantMsg:  "buffered code is missing an expression",
		},
		{
			name:     "missing-include",
			source:   "p before\ninclude nope\n",
			wantLine: 2,
			wantCol:  9,
			wantMsg:  `include "nope": no views/nope.pug or views/nope.jade file found`,
		},
		{
			name:     "unterminated-escaped-interpolation",
			source:   "p Literal \\#{Markup\n",
			wantLine: 1,
			wantCol:  11,
			wantMsg:  `unterminated escaped interpolation (\#{...}): expected '}'`,
		},
		{
			name:     "unterminated-escaped-interpolation-bang",
			source:   "p Literal \\!{Markup\n",
			wantLine: 1,
			wantCol:  11,
			wantMsg:  `unterminated escaped interpolation (\!{...}): expected '}'`,
		},
		{
			name:     "unterminated-escaped-interpolation-attribute",
			source:   "a(title=\"\\#{Markup\") link\n",
			wantLine: 1,
			wantCol:  10,
			wantMsg:  `unterminated escaped interpolation (\#{...}): expected '}'`,
		},
		{
			name:     "unterminated-escaped-interpolation-bang-attribute",
			source:   "a(title=\"\\!{Markup\") link\n",
			wantLine: 1,
			wantCol:  10,
			wantMsg:  `unterminated escaped interpolation (\!{...}): expected '}'`,
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			emitted, err := jade.Parse("views/page.pug", []byte(tc.source))
			if err == nil {
				t.Fatalf("expected a diagnostic, got none; emitted:\n%s", emitted)
			}
			if emitted != "" {
				t.Fatalf("failed compilation returned emitted source:\n%s", emitted)
			}

			var diag *jade.Error
			if !errors.As(err, &diag) {
				t.Fatalf("error is not a *jade.Error: %T", err)
			}
			if diag.Name != "views/page.pug" {
				t.Errorf("diagnostic Name = %q, want %q", diag.Name, "views/page.pug")
			}
			if diag.Line != tc.wantLine {
				t.Errorf("diagnostic Line = %d, want %d", diag.Line, tc.wantLine)
			}
			if diag.Col != tc.wantCol {
				t.Errorf("diagnostic Col = %d, want %d", diag.Col, tc.wantCol)
			}
			if !strings.Contains(diag.Msg, tc.wantMsg) {
				t.Errorf("diagnostic Msg = %q, want it to contain %q", diag.Msg, tc.wantMsg)
			}

			wantPrefix := "views/page.pug:" + strconv.Itoa(tc.wantLine) + ":" + strconv.Itoa(tc.wantCol) + ": "
			if !strings.HasPrefix(err.Error(), wantPrefix) {
				t.Errorf("Error() = %q, want prefix %q", err.Error(), wantPrefix)
			}
		})
	}
}

// TestMissingIncludeCause proves a missing-include diagnostic carries an
// inspectable cause: an adapter can tell a missing file from a parse error
// with errors.Is instead of matching message text. Both include and extends,
// with and without an explicit extension, must wrap fs.ErrNotExist.
func TestMissingIncludeCause(t *testing.T) {
	cases := []struct {
		name   string
		source string
	}{
		{name: "include-extensionless", source: "p before\ninclude nope\n"},
		{name: "include-explicit", source: "p before\ninclude nope.pug\n"},
		{name: "extends-extensionless", source: "extends nolayout\n"},
		{name: "extends-explicit", source: "extends nolayout.pug\n"},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			_, err := jade.Parse("views/page.pug", []byte(tc.source))
			if err == nil {
				t.Fatal("expected a diagnostic")
			}
			if !errors.Is(err, fs.ErrNotExist) {
				t.Fatalf("errors.Is(err, fs.ErrNotExist) = false for %v", err)
			}
			var diag *jade.Error
			if !errors.As(err, &diag) {
				t.Fatalf("error is not a *jade.Error: %T", err)
			}
			if diag.Err == nil {
				t.Fatal("diagnostic does not expose the underlying cause")
			}
		})
	}
}

// TestDiagnosticErrorFormat pins the rendered "file:line:column: message" form
// so the public error string stays greppable by editors and CI logs.
func TestDiagnosticErrorFormat(t *testing.T) {
	_, err := jade.Parse("pages/home.pug", []byte("ul\n  while N < 4\n"))
	if err == nil {
		t.Fatal("expected a diagnostic")
	}
	const want = "pages/home.pug:2:9: while is not supported; use each ... in ... for iteration"
	if got := err.Error(); got != want {
		t.Fatalf("Error() = %q, want %q", got, want)
	}
}

// TestDiagnosticWithoutLocation covers a diagnostic that cannot point at a
// token: the error still names the template and does not invent a line.
func TestDiagnosticWithoutLocation(t *testing.T) {
	diag := &jade.Error{Name: "views/page.pug", Msg: "unmapped failure"}
	if got, want := diag.Error(), "views/page.pug: unmapped failure"; got != want {
		t.Fatalf("Error() = %q, want %q", got, want)
	}
}

// TestMalformedEachEmitsNoErrorText guards the regression this ticket fixes:
// a malformed each used to compile into `{{ Error malformed each: ... }}` in
// the emitted template instead of failing.
func TestMalformedEachEmitsNoErrorText(t *testing.T) {
	emitted, err := jade.Parse("page.pug", []byte("ul\n  each item in\n    li= item\n"))
	if err == nil {
		t.Fatalf("expected a diagnostic, got emitted:\n%s", emitted)
	}
	if emitted != "" {
		t.Fatalf("failed compilation returned emitted source:\n%s", emitted)
	}
	if strings.Contains(err.Error(), "{{") {
		t.Fatalf("diagnostic quotes emitted template text: %v", err)
	}
}
