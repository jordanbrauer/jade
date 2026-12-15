package jade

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
func (t *tree) unescapeTextInterpolation(tok item) []byte {
	src := tok.val
	var b []byte
	last := 0
	for i := 0; i < len(src); i++ {
		if src[i] != '\\' || i+2 >= len(src) || (src[i+1] != '#' && src[i+1] != '!') || src[i+2] != '{' {
			continue
		}
		end, ok := scanEscapedInterpolation(src, i, len(src))
		if !ok {
			bad := item{typ: tok.typ, pos: tok.pos + pos(i), val: src[i:], line: tok.line, depth: tok.depth}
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
// An unescaped `#{` or `!{` is attribute-value interpolation (deferred to
// TASK-19) and is reported as found. A backslash-escaped interpolation is
// literal and validated: malformed escapes return malformed=true with the
// offset of the backslash in the raw token.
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
