package jade

import (
	"fmt"
	"strconv"
	"strings"
)

func lexIndents(l *lexer) stateFn {
	d := l.indents()
	if d == -1 {
		l.depth = 0
		l.emit(itemEmptyLine)
	} else {
		if msg := l.checkIndent(d); msg != "" {
			// Point the diagnostic at the first non-space rune of the line.
			l.start = l.pos
			return l.errorf("%s", msg)
		}
		l.depth = d
		l.emit(itemIdent)
	}
	return lexTags
}

// checkIndent validates one line's indentation against the enclosing lines. A
// deeper line opens a new level; a dedent must return to a level that is
// already open, so a stray half-dedent is reported instead of being silently
// re-parented by the parser. Mixing tabs and spaces on one line is rejected
// too, because TabSize makes the rendered nesting ambiguous.
func (l *lexer) checkIndent(d int) string {
	// lexIndents is entered with start at the beginning of the line, so the
	// pending input is exactly this line's leading whitespace.
	if ws := l.input[l.start:l.pos]; strings.Contains(ws, " ") && strings.Contains(ws, "\t") {
		return "inconsistent indentation: line mixes tabs and spaces"
	}
	stack := l.indentStack
	top := stack[len(stack)-1]
	switch {
	case d > top:
		l.indentStack = append(stack, d)
	case d < top:
		for len(stack) > 1 && stack[len(stack)-1] > d {
			stack = stack[:len(stack)-1]
		}
		l.indentStack = stack
		if top = stack[len(stack)-1]; top != d {
			levels := make([]string, len(stack))
			for i, v := range stack {
				levels[i] = strconv.Itoa(v)
			}
			return fmt.Sprintf("inconsistent indentation: %d space(s) does not continue an enclosing line (open indents: %s space(s))", d, strings.Join(levels, ", "))
		}
	}
	return ""
}
func (l *lexer) indents() (depth int) {
	for {
		switch l.next() {
		case ' ':
			depth += 1
		case '\t':
			depth += TabSize
		case '\r':
			// skip
		case '\n':
			return -1
		default:
			l.backup()
			return
		}
	}
}

func lexEndLine(l *lexer) stateFn {
	switch r := l.next(); {
	case r == '\r':
		if l.next() == '\n' {
			l.emit(itemEndL)
			return lexIndents
		}
		return l.errorf("unexpected carriage return; end the line with \\n or \\r\\n")
	case r == '\n':
		l.emit(itemEndL)
		return lexIndents
	case r == eof:
		l.depth = 0
		l.emit(itemEOF)
		return nil
	default:
		return l.errorf("unexpected character %q at end of line", string(r))
	}
}

// lexTags scans tags.
func lexTags(l *lexer) stateFn {
	switch r := l.next(); {

	case isEndOfLine(r), r == eof:
		l.backup()
		return lexEndLine
	case r == ' ' || r == '\t':
		l.backup()
		return lexIndents
	//
	//
	case r == '.':
		n := l.skipSpaces()
		if n == 0 {
			l.emit(itemDiv)
			return lexClass
		}
		if n == -1 {
			l.ignore()
			return lexLongText
		}
		return l.errorf("class name cannot start with a space")
	case r == '#':
		l.emit(itemDiv)
		return lexID
	case r == ':':
		l.ignore()
		if l.emitWordByType(itemFilter) {
			r = l.next()
			if r == ':' {
				l.ignore()
				l.emitWordByType(itemFilterSubf)
				r = l.next()
			}
			if r == '(' {
				l.ignore()
				l.toStopRune(')', true)
				l.emit(itemFilterArgs)
				l.next()
				l.ignore()
			} else {
				l.backup()
			}
			return lexFilter
		}
		return l.errorf("expected a filter name after ':'")
	case r == '|':
		r = l.next()
		if r != ' ' {
			l.backup()
		}
		l.ignore()
		return lexText
	case r == '<':
		l.emitLineByType(itemHTMLTag)
		return lexEndLine
	case r == '+':
		l.skipSpaces()
		l.ignore()
		if l.emitWordByType(itemMixinCall) {
			return lexAfterTag
		}
		return l.errorf("expected a mixin name after '+'")
	case r == '/':
		return lexComment
	case r == '-':
		l.ignore()
		return lexCode
	case r == '=':
		l.skipSpaces()
		l.ignore()
		if !l.emitLineByType(itemCodeBuffered) {
			return l.errorf("buffered code is missing an expression")
		}
		return lexEndLine
	case r == '!':
		np := l.next()
		if np == '=' {
			l.skipSpaces()
			l.ignore()
			if !l.emitLineByType(itemCodeUnescaped) {
				return l.errorf("buffered code is missing an expression")
			}
			return lexEndLine
		}
		if np == '!' && l.next() == '!' && l.depth == 0 {
			l.ignore()
			if l.skipSpaces() != -1 {
				l.emitLineByType(itemDoctype)
			} else {
				l.emit(itemDoctype)
			}
			return lexEndLine
		}
		return l.errorf("expected '=' after '!'")
	case isAlphaNumeric(r):
		l.backup()
		return lexTagName
	default:
		return l.errorf("unexpected character %q", string(r))
	}
}

//
//

func lexID(l *lexer) stateFn {
	if l.emitWordByType(itemID) {
		return lexAfterTag
	}
	return l.errorf("expected an id name after '#'")
}
func lexClass(l *lexer) stateFn {
	if l.emitWordByType(itemClass) {
		return lexAfterTag
	}
	return l.errorf("expected a class name after '.'")
}

func lexFilter(l *lexer) stateFn {
	l.multiline()
	l.emit(itemFilterText)
	return lexIndents
}

func lexCode(l *lexer) stateFn {
	if l.skipSpaces() == -1 {
		l.multiline()
		l.emit(itemCode)
		return lexIndents
	} else {
		l.ignore()
		l.emitLineByType(itemCode)
		return lexEndLine
	}
}
func lexComment(l *lexer) stateFn {
	sp := l.next()
	tp := l.peek()
	if sp == '/' {
		if tp == '-' {
			l.multiline()
			l.ignore()
			return lexIndents
		} else {
			l.ignore()
			l.multiline()
			l.emit(itemComment)
			return lexIndents
		}
	}
	return l.errorf("expected '//' to open a comment")
}

//
//

func lexText(l *lexer) stateFn {
	if l.skipSpaces() == -1 {
		l.ignore()
		return lexEndLine
	}
	return text(l)
}
func lexLongText(l *lexer) stateFn {
	l.longtext = true
	return text(l)
}
func text(l *lexer) stateFn {
	for {
		switch r := l.next(); {
		case r == '\\':
			if sp := l.peek(); sp == '#' || sp == '!' {
				l.next() // consume the escaped interpolation sigil
				if l.peek() == '{' {
					l.skipEscapedInterpolation()
					continue
				}
				l.backup()
			}
			l.next()
			continue
		case r == '#':
			sp := l.peek()
			if sp == '[' {
				l.backup()
				if l.pos > l.start {
					l.emit(itemText)
				}
				l.next()
				l.next()
				l.skipSpaces()
				l.interpolation += 1
				l.depth += 1
				// l.emit(itemInterpolation)
				l.ignore()
				return lexTags
			}
			if sp == '{' {
				l.interpol(itemCodeBuffered)
			}
		// case r == '$':
		// 	sp := l.peek()
		// 	if sp == '{' {
		// 		l.interpol(itemCodeBuffered)
		// 	}
		case r == '!':
			sp := l.peek()
			if sp == '{' {
				l.interpol(itemCodeUnescaped)
			}
		case r == ']':
			if l.interpolation > 0 {
				l.backup()
				if l.pos > l.start {
					l.emit(itemText)
				}
				l.next()
				// l.emit(itemInterpolationEnd)
				l.ignore()
				l.interpolation -= 1
				l.depth -= 1
			}
		case r == eof:
			l.backup()
			l.emit(itemText)
			return lexEndLine
		case r == '\n':
			if l.longtext {
				var (
					indent int
					pos    pos
				)
				l.backup()
				pos = l.pos
				l.next()
				indent = l.indents()
				if indent != -1 {
					if indent < l.depth {
						l.pos = pos
						if l.pos > l.start {
							l.emit(itemText)
						}
						l.longtext = false
						return lexIndents
					}
				} else {
					l.backup()
				}
			} else {
				l.backup()
				if l.pos > l.start {
					l.emit(itemText)
				}
				return lexIndents
			}
		}
	}
}

// skipEscapedInterpolation consumes the body of a backslash-escaped
// interpolation after its sigil has been read, up to and including its closing
// '}'. If the escape is unterminated, the scan stops before the line break or
// EOF so the raw text still reaches the parser, which reports the malformed
// escape at the backslash. The backslash stays in the text token; the parser
// removes it and keeps the interpolation literal.
func (l *lexer) skipEscapedInterpolation() {
	l.next() // consume '{'
	var quote rune
	for {
		r := l.next()
		switch {
		case r == eof:
			l.backup()
			return
		case r == '\n' || r == '\r':
			l.backup()
			return
		case quote != 0:
			if r == '\\' && quote != '`' {
				if e := l.next(); e == eof || e == '\n' || e == '\r' {
					l.backup()
					return
				}
			} else if r == quote {
				quote = 0
			}
		case r == '`' || r == '"' || r == '\'':
			quote = r
		case r == '}':
			return
		}
	}
}

func (l *lexer) interpol(item itemType) {
	l.backup()
	if l.pos > l.start {
		l.emit(itemText)
	}
	l.next()
	l.next()
	l.skipSpaces()
	l.ignore()
Loop:
	for {
		switch r := l.next(); {
		case r == '`':
			l.toStopRune('`', false)
		case r == '"':
			l.toStopRune('"', false)
		case r == '\'':
			l.toStopRune('\'', false)
		case r == '\n', r == eof:
			l.backup()
			l.errorf("unterminated interpolation: expected '}'")
			return
		case r == '}':
			break Loop
		}
	}
	l.backup()
	l.emit(item)
	l.next()
	l.ignore()
}

// headRequirement returns the missing part of a block keyword whose line head
// is empty, so `if` with no condition is a diagnostic instead of a silently
// dropped keyword.
func headRequirement(w itemType) string {
	switch w {
	case itemIf, itemUnless, itemCase, itemWhile:
		return "needs a condition"
	case itemEach, itemFor:
		return `needs a loop expression, e.g. "each val in Items"`
	case itemInclude:
		return "needs a file path"
	case itemBlockAppend, itemBlockPrepend:
		return "needs a block name"
	}
	return "needs a value"
}

func lexTagName(l *lexer) stateFn {
	for {
		switch r := l.next(); {
		case isAlphaNumeric(r):
			// absorb.
		default:
			l.backup()
			word := l.input[l.start:l.pos]
			if w, ok := key[word]; ok {
				switch w {
				case itemElse:
					l.emit(w)
					l.skipSpaces()
					l.ignore()
					return lexTags
				case itemDoctype, itemExtends:
					if l.depth == 0 {
						ss := l.skipSpaces()
						l.ignore()
						if ss != -1 {
							l.emitLineByType(w)
						} else if w == itemDoctype {
							l.emit(w)
						} else {
							return l.errorf("extends needs a template path")
						}
						return lexEndLine
					} else {
						l.emit(itemTag)
					}
				case itemBlock:
					sp := l.skipSpaces()
					l.ignore()
					if sp == -1 {
						l.emit(itemMixinBlock)
					} else if strings.HasPrefix(l.input[l.pos:], "prepend ") {
						l.toStopRune(' ', true)
						l.skipSpaces()
						l.ignore()
						if !l.emitLineByType(itemBlockPrepend) {
							return l.errorf("%s", headRequirement(itemBlockPrepend))
						}
					} else if strings.HasPrefix(l.input[l.pos:], "append ") {
						l.toStopRune(' ', true)
						l.skipSpaces()
						l.ignore()
						if !l.emitLineByType(itemBlockAppend) {
							return l.errorf("%s", headRequirement(itemBlockAppend))
						}
					} else {
						if !l.emitLineByType(itemBlock) {
							return l.errorf("block needs a name")
						}
					}
					return lexEndLine
				case itemBlockAppend, itemBlockPrepend,
					itemIf, itemUnless, itemCase,
					itemEach, itemWhile, itemFor,
					itemInclude:

					l.skipSpaces()
					l.ignore()
					if !l.emitLineByType(w) {
						return l.errorf("%s %s", strings.ToLower(w.String()), headRequirement(w))
					}
					return lexEndLine
				case itemMixin:
					l.skipSpaces()
					l.ignore()
					if !l.emitWordByType(w) {
						return l.errorf("mixin needs a name")
					}
					return lexAfterTag
				case itemCaseWhen:
					l.skipSpaces()
					l.ignore()
					l.toStopColon()
					l.emit(w)
					return lexAfterTag
				default:
					l.emit(w)
				}
			} else {
				l.emit(itemTag)
			}
			return lexAfterTag
		}
	}
}

func lexAfterTag(l *lexer) stateFn {
	switch r := l.next(); {
	case r == '(':
		l.emit(itemAttrStart)
		return lexAttr
	case r == '/':
		l.emit(itemTagEnd)
		return lexAfterTag
	case r == ':':
		l.skipSpaces()
		l.ignore()
		l.depth += 1
		return lexTags
	case r == ' ' || r == '\t':
		l.ignore()
		l.depth += 1
		return lexText
	case r == ']':
		if l.interpolation > 0 {
			l.ignore()
			if l.pos > l.start {
				l.emit(itemText)
			}
			l.interpolation -= 1
			l.depth -= 1
			if l.longtext {
				return lexLongText
			} else {
				return lexText
			}
		}
		return l.errorf("unexpected character %q after a tag", string(r))
	case r == '=':
		l.skipSpaces()
		l.ignore()
		l.depth += 1
		if !l.emitLineByType(itemCodeBuffered) {
			return l.errorf("buffered code is missing an expression")
		}
		return lexEndLine
	case r == '!':
		if l.next() == '=' {
			l.skipSpaces()
			l.ignore()
			l.depth += 1
			if !l.emitLineByType(itemCodeUnescaped) {
				return l.errorf("buffered code is missing an expression")
			}
			return lexEndLine
		}
		return l.errorf("expected '=' after '!'")
	case r == '#':
		l.ignore()
		return lexID
	case r == '&':
		return lexAttrSpread(l)
	case r == '.':
		switch l.skipSpaces() {
		case 0:
			l.ignore()
			return lexClass
		case -1:
			if sp := l.next(); sp != eof {
				l.ignore()
				l.depth += 1
				return lexLongText
			}
			return lexEndLine
		default:
			l.ignore()
			l.depth += 1
			return lexText
		}
	case isEndOfLine(r), r == eof:
		l.backup()
		return lexEndLine
	default:
		return l.errorf("unexpected character %q after a tag", string(r))
	}
}

//
//

// lexAttrSpread scans a Pug `&attributes(expr)` suffix on a tag. The opening
// '&' has already been consumed; the token value is the raw Go-expression
// source inside the balanced parentheses and its position is the '&' so
// diagnostics point at the construct. Parentheses, brackets, braces and
// quoted strings inside the expression are skipped so a `)` inside a string
// does not end the spread group.
func lexAttrSpread(l *lexer) stateFn {
	const keyword = "attributes"
	tokenPos := l.start
	if !strings.HasPrefix(l.input[l.pos:], keyword) {
		return l.errorf("expected 'attributes(' after '&'")
	}
	l.pos += pos(len(keyword))
	for l.peek() == ' ' || l.peek() == '\t' {
		l.next()
	}
	if l.next() != '(' {
		return l.errorf("&attributes expects '(' followed by a map expression")
	}
	exprStart := l.pos
	var paren, bracket, brace int
	for {
		r := l.next()
		switch {
		case r == eof || r == '\n' || r == '\r':
			return l.errorf("unterminated &attributes expression: expected ')'")
		case r == '"' || r == '\'':
			if !l.skipSpreadQuote(r) {
				return l.errorf("unterminated string in &attributes expression")
			}
		case r == '`':
			if !l.skipSpreadBacktick() {
				return l.errorf("unterminated backtick string in &attributes expression")
			}
		case r == '(':
			paren++
		case r == ')':
			if paren == 0 && bracket == 0 && brace == 0 {
				exprEnd := l.pos - pos(l.width)
				expr := strings.TrimSpace(l.input[exprStart:exprEnd])
				l.items <- item{itemAttrSpread, tokenPos, expr, l.line, l.depth}
				l.start = l.pos
				return lexAfterTag
			}
			if paren == 0 {
				return l.errorf("mismatched ')' in &attributes expression")
			}
			paren--
		case r == '[':
			bracket++
		case r == ']':
			if bracket > 0 {
				bracket--
			}
		case r == '{':
			brace++
		case r == '}':
			if brace > 0 {
				brace--
			}
		}
	}
}

// skipSpreadQuote consumes the rest of a single- or double-quoted string
// inside a &attributes expression, including escaped runes.
func (l *lexer) skipSpreadQuote(q rune) bool {
	for {
		r := l.next()
		switch r {
		case eof, '\n', '\r':
			return false
		case '\\':
			if e := l.next(); e == eof || e == '\n' || e == '\r' {
				return false
			}
		case q:
			return true
		}
	}
}

// skipSpreadBacktick consumes a Go raw string inside a &attributes expression.
func (l *lexer) skipSpreadBacktick() bool {
	for {
		r := l.next()
		if r == eof {
			return false
		}
		if r == '`' {
			return true
		}
		if r == '\n' || r == '\r' {
			return false
		}
	}
}

//
//

func lexAttr(l *lexer) stateFn {
	b1, b2, b3 := 0, 0, 0
	for {
		switch r := l.next(); {
		case r == '"' || r == '\'':
			l.toClosingQuote(r)
		case r == '`':
			// A JS-style template literal may span lines, so only the closing
			// backtick or EOF terminates it. EOF is an error: without it the
			// scanner would spin forever on an unterminated value.
			for {
				r = l.next()
				if r == '`' || r == eof {
					break
				}
			}
			if r == eof {
				return l.errorf("unterminated backtick attribute value")
			}
		case r == '(':
			// b1 += 1
			l.toStopRune(')', false)
		case r == ')':
			// b1 -= 1
			// if b1 == -1 {
			if b2 != 0 || b3 != 0 {
				return l.errorf("mismatched bracket: ')' closes an '[' or '{' group")
			}
			l.backup()
			if l.pos > l.start {
				l.emit(itemAttr)
			}
			l.next()
			l.emit(itemAttrEnd)
			return lexAfterTag
			// }
		case r == '[':
			b2 += 1
		case r == ']':
			b2 -= 1
			if b2 == -1 {
				return l.errorf("mismatched bracket '['")
			}
		case r == '{':
			b3 += 1
		case r == '}':
			b3 -= 1
			if b3 == -1 {
				return l.errorf("mismatched bracket '{'")
			}
		case r == ' ' || r == '\t':
			l.backup()
			if l.pos > l.start {
				l.emit(itemAttr)
			}
			l.skipSpaces()
			l.emit(itemAttrSpace)
		case r == '=':
			if l.peek() == '=' {
				l.toStopRune(' ', true)
				l.emit(itemAttr)
				continue
			}
			l.backup()
			l.emit(itemAttr)
			l.next()
			l.emit(itemAttrEqual)
		case r == '!':
			if l.peek() == '=' {
				l.backup()
				l.emit(itemAttr)
				l.next()
				l.next()
				l.emit(itemAttrEqualUn)
			}
		case r == ',' || r == '\n':
			if b1 == 0 && b2 == 0 && b3 == 0 {
				l.backup()
				if l.pos > l.start {
					l.emit(itemAttr)
				}
				l.next()
				l.emit(itemAttrComma)
			}
		case r == eof:
			return l.errorf("unterminated attribute list: expected ')'")
		}
	}
}

//
//
//
//
//
//
//
//
//
//

func (l *lexer) emitWordByType(item itemType) bool {
	for {
		if !isAlphaNumeric(l.next()) {
			l.backup()
			break
		}
	}
	if l.pos > l.start {
		l.emit(item)
		return true
	}
	return false
}

func (l *lexer) emitLineByType(item itemType) bool {
	var r rune
	for {
		r = l.next()
		if r == '\n' || r == '\r' || r == eof {
			l.backup()
			if l.pos > l.start {
				l.emit(item)
				return true
			}
			return false
		}
	}
}

//

func (l *lexer) skipSpaces() (out int) {
	for {
		switch l.next() {
		case ' ', '\t':
			out += 1
		case '\n', eof:
			l.backup()
			return -1
		default:
			l.backup()
			return
		}
	}
}

// toClosingQuote consumes a quoted attribute value up to and including its
// closing quote. A backslash escapes the next rune, so a client-side value may
// contain its own delimiter (`@click="alert(\"hi\")"`) without ending the
// token. The escape stays in the token; the emitter decodes it again so the
// browser sees the string the template author wrote.
func (l *lexer) toClosingQuote(q rune) {
	for {
		switch r := l.next(); {
		case r == '\\':
			switch l.next() {
			case eof, '\r', '\n':
				// A trailing escape does not continue a quoted value onto the
				// next line; the caller reports the unterminated attribute list.
				l.backup()
				return
			}
		case r == q:
			return
		case r == eof || r == '\r' || r == '\n':
			l.backup()
			return
		}
	}
}

// toStopColon consumes a `when` head up to the colon that may open an inline
// branch body, the end of the line, or EOF. A colon inside a quoted string or a
// bracket group is part of the when value (`when '10:30'`), not the body
// separator.
func (l *lexer) toStopColon() {
	var (
		quote rune
		depth int
	)
	for {
		r := l.next()
		switch {
		case r == eof || r == '\r' || r == '\n':
			l.backup()
			return
		case quote != 0:
			switch {
			case r == '\\' && quote != '`':
				l.next()
			case r == quote:
				quote = 0
			}
		case r == '"' || r == '\'' || r == '`':
			quote = r
		case r == '(' || r == '[' || r == '{':
			depth++
		case r == ')' || r == ']' || r == '}':
			if depth > 0 {
				depth--
			}
		case r == ':' && depth == 0:
			l.backup()
			return
		}
	}
}

func (l *lexer) toStopRune(stopRune rune, backup bool) {
	for {
		switch r := l.next(); {
		case r == stopRune:
			if backup {
				l.backup()
			}
			return
		case r == eof || r == '\r' || r == '\n':
			l.backup()
			return
		}
	}
}

func (l *lexer) multiline() {
	var (
		indent int
		pos    pos
	)
	for {
		switch r := l.next(); {
		case r == '\n':
			l.backup()
			pos = l.pos
			l.next()
			indent = l.indents()
			if indent != -1 {
				if indent <= l.depth {
					l.pos = pos
					return
				}
			} else {
				l.backup()
			}
		case r == eof:
			l.backup()
			return
		}
	}
}
