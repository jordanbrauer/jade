package jade_test

import (
	"testing"

	"github.com/jordanbrauer/jade"
)

func TestDefaultTabSizeIsFour(t *testing.T) {
	source := []byte("div\n\tp a\n    span b\n")
	emitted, err := jade.Parse("tabs.pug", source)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if got := executeTemplate(t, "tabs.pug", emitted, nil); got != "<div><p>a</p><span>b</span></div>" {
		t.Fatalf("rendered = %q, want tab indent width 4", got)
	}
}
