package parser

import (
	"github.com/jordanbrauer/jade/internal/lexer"
	"github.com/jordanbrauer/jade/internal/syntax"
)

// unescapeTextInterpolation turns valid backslash-escaped interpolations in a
// text token into literal interpolation text (`\#{expr}` -> `#{expr}`). An
// unterminated escape is a source-located diagnostic at the backslash, never
// silently dropped text.
func (p *parser) unescapeTextInterpolation(tok syntax.Token) []byte {
	src := tok.Val
	var b []byte
	last := 0
	for i := 0; i < len(src); i++ {
		if src[i] != '\\' || i+2 >= len(src) || (src[i+1] != '#' && src[i+1] != '!') || src[i+2] != '{' {
			continue
		}
		end, ok := lexer.ScanEscapedInterpolation(src, i, len(src))
		if !ok {
			bad := syntax.Token{Typ: tok.Typ, Pos: tok.Pos + syntax.Pos(i), Val: src[i:], Line: tok.Line, Depth: tok.Depth}
			p.errorfAt(bad, "unterminated escaped interpolation (\\%c{...}): expected '}'", rune(src[i+1]))
		}
		if b == nil {
			b = make([]byte, 0, len(src))
		}
		b = append(b, src[last:i]...)
		b = append(b, src[i+1:end]...)
		last = end
		i = end - 1
	}
	if b == nil {
		return []byte(src)
	}
	b = append(b, src[last:]...)
	return b
}

// scanAttrInterpolation scans one raw quoted attribute token for interpolation.
// An unescaped `#{` or `!{` is server-side attribute-value interpolation and is
// reported as found. A backslash-escaped interpolation is literal and validated:
// malformed escapes return malformed=true with the offset of the backslash in
// the raw token. Parsing of the complete value (including unescaped segments)
// happens in the binding pass via parseQuotedAttrInterpolation.
func scanAttrInterpolation(raw string) (sigil byte, found bool, badOffset int, badSigil byte, malformed bool) {
	end := len(raw) - 1 // exclude the closing quote
	for i := 1; i < end; i++ {
		if raw[i] == '\\' && i+2 < end && (raw[i+1] == '#' || raw[i+1] == '!') && raw[i+2] == '{' {
			next, ok := lexer.ScanEscapedInterpolation(raw, i, end)
			if !ok {
				return 0, false, i, raw[i+1], true
			}
			i = next - 1
			continue
		}
		if (raw[i] == '#' || raw[i] == '!') && i+1 < end && raw[i+1] == '{' {
			return raw[i], true, 0, 0, false
		}
	}
	return 0, false, 0, 0, false
}
