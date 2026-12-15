// Package emit renders the pure syntax tree to html/template source. It takes
// explicit format-token and output-mode configuration and never reads package
// globals or rewrites syntax.
package emit

// OutputMode selects HTML or XML emission conventions.
type OutputMode int

const (
	// OutputHTML is the default html/template escaping mode.
	OutputHTML OutputMode = iota
	// OutputXML emits XML-escaped text and attributes for XML documents.
	OutputXML
)

// Format holds the template-source format tokens used by the emitter. The
// legacy ReplaseTokens public configuration is mapped onto this struct by the
// root package; the emitter itself only consumes the explicit Format value.
type Format struct {
	TagBgn    string
	TagEnd    string
	TagVoid   string
	TagArgEsc string
	TagArgUne string
	TagArgStr string
	TagArgAdd string
	TagArgBgn string
	TagArgEnd string

	CondIf     string
	CondUnless string
	CondCase   string
	CondWhile  string
	CondFor    string
	CondForKV  string
	CondEnd    string

	CodeForElse     string
	CodeLongcode    string
	CodeBuffered    string
	CodeXMLBuffered string
	CodeUnescaped   string
	CodeElse        string
	CodeElseIf      string
	CodeCaseWhen    string
	CodeCaseDef     string
	CodeMixBlock    string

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

// DefaultFormat returns the standard html/template emission format tokens.
func DefaultFormat() Format {
	return Format{
		TagBgn:    "<%s%s>",
		TagEnd:    "</%s>",
		TagVoid:   "<%s%s/>",
		TagArgEsc: ` %s="{{ print %s }}"`,
		TagArgUne: ` %s="{{ safeHTML (%s) }}"`,
		TagArgStr: ` %s="%s"`,
		TagArgAdd: `%s " " %s`,
		TagArgBgn: "",
		TagArgEnd: "",

		CondIf:     "{{ if %s }}",
		CondUnless: "{{ if not %s }}",
		CondWhile:  "{{ range %s }}",
		CondFor:    "{{ range %s := %s }}",
		CondForKV:  "{{ range %s, %s := %s }}",
		CondEnd:    "{{ end }}",

		CodeForElse:     "{{ else }}",
		CodeLongcode:    "{{/* %s */}}",
		CodeBuffered:    "{{ %s }}",
		CodeXMLBuffered: "{{ xmlText (%s) }}",
		CodeUnescaped:   "{{ safeHTML (%s) }}",
		CodeElse:        "{{ else }}",
		CodeElseIf:      "{{ else if %s }}",
		// CodeMixBlock is retained for Config compatibility; mixin blocks are
		// lowered into real nodes before emission.
		CodeMixBlock: "{{/* block */}}",

		// A Pug case block compiles to an equality chain over one captured
		// value. CondCase takes the variable name, the case expression, the same
		// variable name and the first when value; CodeCaseWhen takes the
		// variable name and one when value.
		CondCase:     "{{ $%s := %s }}{{ if eq $%s (%s) }}",
		CodeCaseWhen: "{{ else if eq $%s (%s) }}",
		CodeCaseDef:  "{{ else }}",

		TextStr:     "%s",
		TextComment: "<!--%s -->",

		MixinBgn:    "\n%s",
		MixinEnd:    "",
		MixinVarBgn: "",
		MixinVar:    "{{ $%s := %s }}",
		// MixinVarRest is retained for Config compatibility; rest parameters
		// bind through a `list` helper call via MixinVar.
		MixinVarRest: "{{ $%s := %#v }}",
		MixinVarEnd:  "\n",
		// Mixin block slots are retained for Config compatibility; mixin
		// blocks are lowered before emission.
		MixinVarBlockBgn: "",
		MixinVarBlock:    "",
		MixinVarBlockEnd: "",
	}
}

// Config is the explicit format and output-mode configuration for one emit.
type Config struct {
	Format     Format
	OutputMode OutputMode
	GolangMode bool
}
