package ast

import (
	"strings"
	"testing"
)

// TestNodeTypeString guards the generated stringer table: every node type must
// have a name and the last index must equal the name string's length, or
// String() panics for the newest node type.
func TestNodeTypeString(t *testing.T) {
	for nt := NodeText; nt <= NodeMixinCall; nt++ {
		got := nt.String()
		if strings.HasPrefix(got, "NodeType(") {
			t.Errorf("NodeType(%d).String() = %q, want a name", nt, got)
		}
	}
	if got, want := NodeMixinBlock.String(), "NodeMixinBlock"; got != want {
		t.Errorf("NodeMixinBlock.String() = %q, want %q", got, want)
	}
	if got, want := NodeFilter.String(), "NodeFilter"; got != want {
		t.Errorf("NodeFilter.String() = %q, want %q", got, want)
	}
	if got, want := NodeMixinCall.String(), "NodeMixinCall"; got != want {
		t.Errorf("NodeMixinCall.String() = %q, want %q", got, want)
	}
	if got, want := int(_NodeType_index[len(_NodeType_index)-1]), len(_NodeType_name); got != want {
		t.Errorf("last node-type index = %d, want the name length %d", got, want)
	}
}
