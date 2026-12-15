package jade

import (
	"fmt"
	"strings"

	"github.com/jordanbrauer/jade/internal/syntax"
)

// scanEscapedInterpolation reports the index just past the closing '}' of a
// backslash-escaped interpolation starting at s[i] (`\#{...}` or `\!{...}`),
// searching only up to end. It returns ok=false when the escape is missing its
// closing '}', spans a line break, or is otherwise malformed.
func scanEscapedInterpolation(s string, i, end int) (int, bool) {
	if i+2 >= end || s[i] != '\\' || (s[i+1] != '#' && s[i+1] != '!') || s[i+2] != '{' {
		return 0, false
	}
	var quote byte
	for j := i + 3; j < end; j++ {
		c := s[j]
		if c == '\n' || c == '\r' {
			return 0, false
		}
		if quote != 0 {
			if c == '\\' && quote != '`' {
				j++
				if j >= end || s[j] == '\n' || s[j] == '\r' {
					return 0, false
				}
				continue
			}
			if c == quote {
				quote = 0
			}
			continue
		}
		switch c {
		case '"', '\'', '`':
			quote = c
		case '\\':
			// A backslash before a quote in literal interpolation text (for
			// example an attribute delimiter escape) is an escaped quote, not
			// an opening quote.
			if j+1 < end && (s[j+1] == '"' || s[j+1] == '\'' || s[j+1] == '`') {
				j++
			}
		case '}':
			return j + 1, true
		}
	}
	return 0, false
}

// unescapeTextInterpolation turns valid backslash-escaped interpolations in a
// text token into literal interpolation text (`\#{expr}` -> `#{expr}`). An
// unterminated escape is a source-located diagnostic at the backslash, never
// silently dropped text.
func (t *tree) unescapeTextInterpolation(tok syntax.Token) []byte {
	src := tok.Val
	var b []byte
	last := 0
	for i := 0; i < len(src); i++ {
		if src[i] != '\\' || i+2 >= len(src) || (src[i+1] != '#' && src[i+1] != '!') || src[i+2] != '{' {
			continue
		}
		end, ok := scanEscapedInterpolation(src, i, len(src))
		if !ok {
			bad := syntax.Token{Typ: tok.Typ, Pos: tok.Pos + syntax.Pos(i), Val: src[i:], Line: tok.Line, Depth: tok.Depth}
			t.errorfAt(bad, "unterminated escaped interpolation (\\%c{...}): expected '}'", rune(src[i+1]))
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
			next, ok := scanEscapedInterpolation(raw, i, end)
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

// rawAttrPart is one piece of a quoted attribute value containing
// interpolation, before the expression is translated. A literal part has
// dynamic=false and lit set; an interpolation part has dynamic=true, the raw
// expression source (attribute-delimiter escapes decoded), the sigil's
// trusted flag, and the sigil's byte offset from the start of the attribute
// token.
type rawAttrPart struct {
	lit     string
	expr    string
	dynamic bool
	trusted bool
	offset  int
}

// attrInterpError is a malformed-interpolation diagnostic offset from the start
// of a quoted attribute token.
type attrInterpError struct {
	offset int
	msg    string
}

// parseQuotedAttrInterpolation scans one complete quoted attribute value
// token for server-side interpolation. Unescaped #{...} produces an escaped
// segment and !{...} a trusted segment; backslash-escaped \#{...}/\!{...}
// remains literal (matching TASK-18), with only the escape backslash dropped.
// Literal segments decode the attribute delimiter escapes, as attrLiteral does.
//
// It returns hasInterp=false when the value contains no unescaped
// interpolation, so ordinary client-side quoted values stay opaque and keep
// the existing literal emission path.
func parseQuotedAttrInterpolation(raw string) (parts []rawAttrPart, hasInterp bool, ierr *attrInterpError) {
	if len(raw) < 2 {
		return nil, false, nil
	}
	q := raw[0]
	if (q != '"' && q != '\'') || raw[len(raw)-1] != q {
		return nil, false, nil
	}
	end := len(raw) - 1
	var lit strings.Builder
	flush := func() {
		if lit.Len() > 0 {
			parts = append(parts, rawAttrPart{lit: lit.String()})
			lit.Reset()
		}
	}

	for i := 1; i < end; {
		c := raw[i]
		if c == '\\' && i+1 < end {
			next := raw[i+1]
			if next == q {
				lit.WriteByte(q)
				i += 2
				continue
			}
			if (next == '#' || next == '!') && i+2 < end && raw[i+2] == '{' {
				stop, ok := scanEscapedInterpolation(raw, i, end)
				if !ok {
					return nil, false, &attrInterpError{
						offset: i,
						msg:    fmt.Sprintf("unterminated escaped interpolation (\\%c{...}): expected '}'", rune(next)),
					}
				}
				writeAttrLiteralText(&lit, raw[i+1:stop], q)
				i = stop
				continue
			}
			// Any other backslash is preserved byte for byte so client-side
			// regexps, Windows paths and escapes survive decision-15 opacity.
			lit.WriteByte(c)
			i++
			continue
		}
		if (c == '#' || c == '!') && i+1 < end && raw[i+1] == '{' {
			close, ok := scanAttrInterpolationExpr(raw, i+2, end, q)
			if !ok {
				return nil, false, &attrInterpError{
					offset: i,
					msg:    fmt.Sprintf("unterminated attribute-value interpolation (%c{...}): expected '}'", rune(c)),
				}
			}
			expr := unescapeAttrDelimiter(raw[i+2:close], q)
			if strings.TrimSpace(expr) == "" {
				return nil, false, &attrInterpError{
					offset: i,
					msg:    fmt.Sprintf("attribute-value interpolation (%c{...}) is missing an expression", rune(c)),
				}
			}
			flush()
			parts = append(parts, rawAttrPart{
				expr:    expr,
				dynamic: true,
				trusted: c == '!',
				offset:  i,
			})
			hasInterp = true
			i = close + 1
			continue
		}
		lit.WriteByte(c)
		i++
	}
	flush()
	return parts, hasInterp, nil
}

// scanAttrInterpolationExpr finds the closing '}' of an attribute
// interpolation expression starting at start, before end. Attribute-delimiter
// escapes are decoded while scanning (so an escaped quote in a double-quoted
// attribute can open or close a Go string literal in the expression), string
// and raw-string literals are skipped so a '}' inside a Go string does not end
// the interpolation, and nested braces are counted.
func scanAttrInterpolationExpr(raw string, start, end int, delimiter byte) (int, bool) {
	logicalAt := func(j int) (byte, int) {
		c := raw[j]
		if c == '\\' && j+1 < end && raw[j+1] == delimiter {
			return delimiter, j + 2
		}
		return c, j + 1
	}
	var quote byte
	depth := 0
	for j := start; j < end; {
		c, next := logicalAt(j)
		if quote != 0 {
			if quote != '`' && c == '\\' {
				// Go escape inside a string literal: consume the escaped
				// logical character and keep the string open.
				j = next
				if j >= end {
					return 0, false
				}
				_, next = logicalAt(j)
				j = next
				continue
			}
			if c == quote {
				quote = 0
			}
			j = next
			continue
		}
		switch c {
		case '"', '\'', '`':
			quote = c
		case '{':
			depth++
		case '}':
			if depth == 0 {
				return j, true
			}
			depth--
		}
		j = next
	}
	return 0, false
}

// unescapeAttrDelimiter decodes only the Pug attribute delimiter escapes in an
// expression segment (`\"` inside a double-quoted attribute), leaving Go
// string escapes and client-side syntax otherwise intact.
func unescapeAttrDelimiter(s string, delimiter byte) string {
	if delimiter == 0 || !strings.ContainsRune(s, rune(delimiter)) {
		return s
	}
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+1 < len(s) && s[i+1] == delimiter {
			b.WriteByte(delimiter)
			i++
			continue
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

// writeAttrLiteralText appends literal attribute text, decoding delimiter
// escapes and backslash-escaped interpolation sigils the same way attrLiteral
// does.
func writeAttrLiteralText(b *strings.Builder, s string, delimiter byte) {
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c == '\\' && i+1 < len(s) {
			next := s[i+1]
			if next == delimiter {
				b.WriteByte(delimiter)
				i++
				continue
			}
			if (next == '#' || next == '!') && i+2 < len(s) && s[i+2] == '{' {
				b.WriteByte(next)
				i++
				continue
			}
		}
		b.WriteByte(c)
	}
}
