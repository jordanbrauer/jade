package jade_test

import (
	"html/template"
	"strings"
	"testing"

	"github.com/jordanbrauer/jade"
)

// TestLoweringPreservesDuplicateBooleanAttributes guards the post-bind timing
// of boolean attribute normalization: duplicate attributes are merged by the
// binder first, so literal true/false fragments become merged expressions
// rather than being normalized individually.
func TestLoweringPreservesDuplicateBooleanAttributes(t *testing.T) {
	emitted, err := jade.Parse("dup-bool.pug", []byte("div(a=true, a=false)\n"))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	const want = `<div a="{{ print (print true " " false) }}"></div>`
	if emitted != want {
		t.Fatalf("emitted = %q, want %q", emitted, want)
	}
	if _, err := template.New("dup-bool.pug").Funcs(jade.RuntimeFuncMap()).Parse(emitted); err != nil {
		t.Fatalf("emitted source does not parse: %v\n%s", err, emitted)
	}

	_, err = jade.Parse("dup-bool-tail.pug", []byte("div(foo=Nope+, foo=false)\n"))
	if err == nil || !strings.Contains(err.Error(), `unsupported expression "Nope+"`) {
		t.Fatalf("merged attribute expression diagnostic = %v, want unsupported expression Nope+", err)
	}
}

// TestLoweringValidatesOverwrittenMixinDefinitions guards source-ordered
// mixin-definition validation: an invalid definition must still be diagnosed
// after a later valid definition of the same name overwrites it in the table.
func TestLoweringValidatesOverwrittenMixinDefinitions(t *testing.T) {
	src := "mixin foo(...)\n  p x\nmixin foo(a)\n  p= a\n+foo(\"x\")\n"
	_, err := jade.Parse("dup-mixin.pug", []byte(src))
	if err == nil {
		t.Fatal("Parse succeeded, want duplicate-definition rest parameter diagnostic")
	}
	if !strings.Contains(err.Error(), "dup-mixin.pug:1:7: rest mixin parameter needs a name after '...'") {
		t.Fatalf("Parse error = %v, want source-located rest parameter diagnostic", err)
	}
}

// TestXMLValidationRunsAfterBinding guards diagnostic precedence in XML mode:
// an unsupported expression in a valid attribute is reported before a later
// XML attribute-name validation, matching the pre-split compiler order.
func TestXMLValidationRunsAfterBinding(t *testing.T) {
	src := []byte("div(@bad=\"x\", ok=Nope+)\n")
	_, err := jade.New(nil, jade.WithOutputMode(jade.OutputXML)).Compile("xml-precedence.pug", src)
	if err == nil {
		t.Fatal("Compile succeeded, want unsupported expression diagnostic")
	}
	want := `xml-precedence.pug:1:18: unsupported expression "Nope+"`
	if !strings.Contains(err.Error(), want) {
		t.Fatalf("Compile error = %v, want %q", err, want)
	}
}

// TestLoweringPreservesSourceDiagnosticOrder guards parse-time validation and
// parse-ordered block lowering: mixin/block errors must be reported in source
// order and earlier syntax errors must not preempt earlier mixin diagnostics.
func TestLoweringPreservesSourceDiagnosticOrder(t *testing.T) {
	cases := []struct {
		name string
		src  string
		want string
	}{
		{
			name: "root-before-block",
			src:  "mixin pair(a, b)\n  p= a\n+pair(1)\nblock z\n  +pair(1, 2, 3)\n",
			want: `root-before-block.pug:3:2: mixin "pair" needs at least 2 argument(s), got 1`,
		},
		{
			name: "blocks-parse-order",
			src:  "mixin pair(a, b)\n  p= a\nblock z\n  +pair(1)\nblock a\n  +pair(1)\n",
			want: `blocks-parse-order.pug:4:4: mixin "pair" needs at least 2 argument(s), got 1`,
		},
		{
			name: "mixin-before-later-parse",
			src:  "mixin foo(...)\n  p x\n- code\n",
			want: "mixin-before-later-parse.pug:1:7: rest mixin parameter needs a name after '...'",
		},
		{
			name: "call-before-later-parse",
			src:  "mixin pair(a, b)\n  p= a\n+pair(1)\ninclude nope\n",
			want: `call-before-later-parse.pug:3:2: mixin "pair" needs at least 2 argument(s), got 1`,
		},
		{
			name: "else-if-block-before-parse",
			src:  "mixin card\n  if block\n    p yes\n  else if block\n    p no\n- code\n",
			want: "else-if-block-before-parse.pug:4:11: `else if block` is not supported; write a separate `if block` or a plain `else`",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := jade.Parse(tc.name+".pug", []byte(tc.src))
			if err == nil {
				t.Fatalf("Parse succeeded, want %q", tc.want)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("Parse error = %v, want it to contain %q", err, tc.want)
			}
		})
	}
}

// TestXMLSkipsUnexpandedMixinCallerBlocks guards XML validation of the emitted
// tree only: caller content passed to a mixin without a `block` placeholder is
// never emitted and must not be rejected by XML-mode validation.
func TestXMLSkipsUnexpandedMixinCallerBlocks(t *testing.T) {
	for _, src := range []string{
		"mixin box\n  .box\n+box\n  _bad\n",
		"mixin box\n  .box\n+box\n  // bad -- comment\n",
	} {
		emitted, err := jade.New(nil, jade.WithOutputMode(jade.OutputXML)).Compile("xml-unused-block.pug", []byte(src))
		if err != nil {
			t.Fatalf("Compile(%q): %v", src, err)
		}
		if emitted != "\n<div class=\"box\"></div>" {
			t.Fatalf("emitted = %q, want empty box div", emitted)
		}
	}
}
