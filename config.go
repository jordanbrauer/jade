package jade

import (
	"io/ioutil"

	"github.com/jordanbrauer/jade/internal/emit"
)

var TabSize = 4
var ReadFunc = ioutil.ReadFile

var (
	golangMode = false
	format     = emit.DefaultFormat()
)

type ReplaseTokens struct {
	GolangMode bool
	TagBgn     string
	TagEnd     string
	TagVoid    string
	TagArgEsc  string
	TagArgUne  string
	TagArgStr  string
	TagArgAdd  string
	TagArgBgn  string
	TagArgEnd  string

	CondIf     string
	CondUnless string
	CondCase   string
	CondWhile  string
	CondFor    string
	CondForKV  string
	CondEnd    string

	CodeForElse   string
	CodeLongcode  string
	CodeBuffered  string
	CodeUnescaped string
	CodeElse      string
	CodeElseIf    string
	CodeCaseWhen  string
	CodeCaseDef   string
	CodeMixBlock  string

	TextStr     string
	TextComment string

	MixinBgn         string
	MixinEnd         string
	MixinVarBgn      string
	MixinVar         string
	MixinVarRest     string
	MixinVarEnd      string
	MixinVarBlockBgn string
	MixinVarBlock    string
	MixinVarBlockEnd string
}

func Config(c ReplaseTokens) {
	golangMode = c.GolangMode
	if c.TagBgn != "" {
		format.TagBgn = c.TagBgn
	}
	if c.TagEnd != "" {
		format.TagEnd = c.TagEnd
	}
	if c.TagVoid != "" {
		format.TagVoid = c.TagVoid
	}
	if c.TagArgEsc != "" {
		format.TagArgEsc = c.TagArgEsc
	}
	if c.TagArgUne != "" {
		format.TagArgUne = c.TagArgUne
	}
	if c.TagArgStr != "" {
		format.TagArgStr = c.TagArgStr
	}
	if c.TagArgAdd != "" {
		format.TagArgAdd = c.TagArgAdd
	}
	if c.TagArgBgn != "" {
		format.TagArgBgn = c.TagArgBgn
	}
	if c.TagArgEnd != "" {
		format.TagArgEnd = c.TagArgEnd
	}
	if c.CondIf != "" {
		format.CondIf = c.CondIf
	}
	if c.CondUnless != "" {
		format.CondUnless = c.CondUnless
	}
	if c.CondCase != "" {
		format.CondCase = c.CondCase
	}
	if c.CondWhile != "" {
		format.CondWhile = c.CondWhile
	}
	if c.CondFor != "" {
		format.CondFor = c.CondFor
	}
	if c.CondForKV != "" {
		format.CondForKV = c.CondForKV
	}
	if c.CondEnd != "" {
		format.CondEnd = c.CondEnd
	}
	if c.CodeForElse != "" {
		format.CodeForElse = c.CodeForElse
	}
	if c.CodeLongcode != "" {
		format.CodeLongcode = c.CodeLongcode
	}
	if c.CodeBuffered != "" {
		format.CodeBuffered = c.CodeBuffered
	}
	if c.CodeUnescaped != "" {
		format.CodeUnescaped = c.CodeUnescaped
	}
	if c.CodeElse != "" {
		format.CodeElse = c.CodeElse
	}
	if c.CodeElseIf != "" {
		format.CodeElseIf = c.CodeElseIf
	}
	if c.CodeCaseWhen != "" {
		format.CodeCaseWhen = c.CodeCaseWhen
	}
	if c.CodeCaseDef != "" {
		format.CodeCaseDef = c.CodeCaseDef
	}
	if c.CodeMixBlock != "" {
		format.CodeMixBlock = c.CodeMixBlock
	}
	if c.TextStr != "" {
		format.TextStr = c.TextStr
	}
	if c.TextComment != "" {
		format.TextComment = c.TextComment
	}
	if c.MixinBgn != "" {
		format.MixinBgn = c.MixinBgn
	}
	if c.MixinEnd != "" {
		format.MixinEnd = c.MixinEnd
	}
	if c.MixinVarBgn != "" {
		format.MixinVarBgn = c.MixinVarBgn
	}
	if c.MixinVar != "" {
		format.MixinVar = c.MixinVar
	}
	if c.MixinVarRest != "" {
		format.MixinVarRest = c.MixinVarRest
	}
	if c.MixinVarEnd != "" {
		format.MixinVarEnd = c.MixinVarEnd
	}
	if c.MixinVarBlockBgn != "" {
		format.MixinVarBlockBgn = c.MixinVarBlockBgn
	}
	if c.MixinVarBlock != "" {
		format.MixinVarBlock = c.MixinVarBlock
	}
	if c.MixinVarBlockEnd != "" {
		format.MixinVarBlockEnd = c.MixinVarBlockEnd
	}
}

// emitConfig captures the current legacy configuration as an explicit
// immutable emit configuration for one compilation.
func emitConfig(mode OutputMode) emit.Config {
	om := emit.OutputHTML
	if mode == OutputXML {
		om = emit.OutputXML
	}
	return emit.Config{Format: format, OutputMode: om, GolangMode: golangMode}
}

type goFilter struct {
	Name, Args, Import string
}

var goFlt goFilter

// global variable access (goFlt)
func UseGoFilter() *goFilter { return &goFlt }
