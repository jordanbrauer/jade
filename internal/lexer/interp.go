package lexer

// ScanEscapedInterpolation reports the index just past the closing '}' of a
// backslash-escaped interpolation starting at s[i] (`\#{...}` or `\!{...}`),
// searching only up to end. It returns ok=false when the escape is missing its
// closing '}', spans a line break, or is otherwise malformed.
func ScanEscapedInterpolation(s string, i, end int) (int, bool) {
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
