package syntax

import (
	"strings"
	"testing"
)

func TestTokenTypeString(t *testing.T) {
	for tt := TokenError; tt <= TokenAttrSpread; tt++ {
		if got := tt.String(); strings.HasPrefix(got, "TokenType(") {
			t.Errorf("TokenType(%d).String() = %q, want a name", tt, got)
		}
	}
	if got, want := TokenAttrSpread.String(), "AttrSpread"; got != want {
		t.Errorf("TokenAttrSpread.String() = %q, want %q", got, want)
	}
	if got, want := int(_TokenType_index[len(_TokenType_index)-1]), len(_TokenType_name); got != want {
		t.Errorf("last token-type index = %d, want the name length %d", got, want)
	}
}
