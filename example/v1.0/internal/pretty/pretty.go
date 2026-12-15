// Package pretty formats compiled template source for the example/v1.0
// programs.
//
// The formatter is adapted from github.com/Joker/hpp v1.0.0 (print.go),
// Copyright (c) 2018, under the BSD 3-Clause License reproduced in the LICENSE
// file next to this source file. Only the PrPrint behavior the examples use is
// kept locally.
package pretty

import (
	"bytes"
	"io"
	"log"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"golang.org/x/net/html"
)

var (
	tabStr = []byte("    ")
	newStr = []byte("\n")

	leadingSpace  = regexp.MustCompile(`^\s+\S`)
	trailingSpace = regexp.MustCompile(`\S\s+$`)
)

func isInline(tag []byte) bool {
	switch string(tag) {
	case "a_", "b", "i", "em", "strong", "code", "span", "ins",
		"big", "small", "tt", "abbr", "acronym", "cite", "dfn",
		"kbd", "samp", "var", "bdo", "map", "q", "sub", "sup":
		return true
	default:
		return false
	}
}

func isVoid(tag []byte) bool {
	switch string(tag) {
	case "input", "link", "meta", "hr", "img", "br", "area", "base", "col",
		"param", "command", "embed", "keygen", "source", "track", "wbr":
		return true
	default:
		return false
	}
}

// PrPrint pretty-prints HTML template source.
func PrPrint(in string) string {
	var b bytes.Buffer
	format(strings.NewReader(in), &b)
	return strings.TrimLeft(b.String(), "\n\r\t ")
}

func format(r io.Reader, w io.Writer) {
	var (
		tokenize = html.NewTokenizer(r)
		depth    = 0
		longText = false
		prevType html.TokenType
		tagName  []byte
		prvName  []byte
	)
Loop:
	for {
		nowType := tokenize.Next()

		if nowType != html.TextToken {
			prvName = tagName
			tagName, _ = tokenize.TagName()
		}

		switch nowType {
		case html.StartTagToken:
			if !(isInline(tagName) && prevType == html.TextToken) {
				w.Write(newStr)
				w.Write(bytes.Repeat(tabStr, depth))
			}
			w.Write(tokenize.Raw())
			if !isVoid(tagName) {
				depth++
			}

		case html.SelfClosingTagToken, html.CommentToken, html.DoctypeToken:
			w.Write(newStr)
			w.Write(bytes.Repeat(tabStr, depth))
			w.Write(tokenize.Raw())

		case html.EndTagToken:
			depth--
			switch {
			case !bytes.Equal(prvName, tagName),
				prevType == html.SelfClosingTagToken,
				prevType == html.CommentToken,
				prevType == html.DoctypeToken,
				prevType == html.EndTagToken,
				prevType == html.TextToken && longText:

				w.Write(newStr)
				w.Write(bytes.Repeat(tabStr, depth))
			}
			w.Write(tokenize.Raw())

		case html.TextToken:
			t := bytes.Replace(tokenize.Raw(), []byte{'\t'}, tabStr, -1)
			text := bytes.Trim(t, "\n\r ")
			if trailingSpace.Match(t) {
				text = append(text, ' ')
			}
			longText = false
			if len(text) > 0 {
				if bytes.Contains(text, []byte{'\n'}) {
					if !(prevType == html.EndTagToken && isInline(tagName)) {
						w.Write(newStr)
						w.Write(bytes.Repeat(tabStr, depth))
					} else if leadingSpace.Match(t) {
						text = append([]byte{' '}, text...)
					}
					w.Write(txtFmt(text, depth))
					longText = true
				} else {
					switch {
					case utf8.RuneCount(text) > 80, prevType != html.StartTagToken:
						if !(prevType == html.EndTagToken && isInline(tagName)) {
							w.Write(newStr)
							w.Write(bytes.Repeat(tabStr, depth))
							longText = true
						} else if leadingSpace.Match(t) {
							text = append([]byte{' '}, text...)
						}
					}
					w.Write(text)
				}
			}

		case html.ErrorToken:
			err := tokenize.Err()
			if err.Error() == "EOF" {
				break Loop
			}
			log.Panicln(err)
		}
		prevType = nowType
	}
	w.Write(newStr)
}

func txtFmt(txt []byte, depth int) []byte {
	var (
		min = 1000
		ln  = 0
		f   = func(c rune) bool { return '\n' != c && ' ' != c }
	)
	for _, v := range bytes.FieldsFunc(txt, f) {
		ln = len(bytes.TrimLeft(v, " "))
		if ln > 0 && ln < min {
			min = ln
		}
	}
	re := regexp.MustCompile(`\n\s{` + strconv.Itoa(min-1) + `}`)
	return re.ReplaceAllLiteral(txt, append([]byte{'\n'}, bytes.Repeat(tabStr, depth)...))
}
