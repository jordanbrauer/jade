// Package syntax defines the lexical token kinds and source positions shared
// by the lexer, parser, and syntax tree.
package syntax

import "fmt"

//go:generate stringer -type=TokenType -trimprefix=Token -output=token_string.go

// Pos represents a byte position in the original input text from which a
// template was parsed.
type Pos int

// TokenType identifies the kind of a lexical token.
type TokenType int8

const (
	TokenError TokenType = iota // error occurred; value is text of error
	TokenEOF

	TokenEndL
	TokenIdent
	TokenEmptyLine // empty line

	TokenText // plain text

	TokenComment // html comment
	TokenHTMLTag // html <tag>
	TokenDoctype // Doctype tag

	TokenDiv           // html div for . or #
	TokenTag           // html tag
	TokenTagInline     // inline tags
	TokenTagEnd        // for <tag />
	TokenTagVoid       // self-closing tags
	TokenTagVoidInline // inline + self-closing tags

	TokenID    // id    attribute
	TokenClass // class attribute

	TokenAttrStart
	TokenAttrEnd
	TokenAttr
	TokenAttrSpace
	TokenAttrComma
	TokenAttrEqual
	TokenAttrEqualUn

	TokenFilter
	TokenFilterSubf
	TokenFilterArgs
	TokenFilterText

	TokenInclude
	TokenExtends
	TokenBlock
	TokenBlockAppend
	TokenBlockPrepend
	TokenMixin
	TokenMixinCall
	TokenMixinBlock

	TokenCode
	TokenCodeBuffered
	TokenCodeUnescaped

	TokenIf
	TokenElse
	TokenElseIf
	TokenUnless

	TokenEach
	TokenWhile
	TokenFor
	TokenForIfNotContain
	TokenForElse

	TokenCase
	TokenCaseWhen
	TokenCaseDefault

	TokenAttrSpread
)

// Token represents a token or text string returned from the scanner.
type Token struct {
	Typ   TokenType // The type of this token.
	Pos   Pos       // The starting position, in bytes, of this token in the input string.
	Val   string    // The value of this token.
	Line  int       // The line number at the start of this token.
	Depth int
}

func (i Token) String() string {
	switch {
	case i.Typ == TokenEOF:
		return "EOF"
	case i.Typ == TokenError:
		return i.Val
	case len(i.Val) > 10:
		return fmt.Sprintf("%.10q...", i.Val)
	}
	return fmt.Sprintf("%q", i.Val)
}
