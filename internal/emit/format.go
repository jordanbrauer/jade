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

// Format holds the template-source format tokens used by the emitter. Each
// compile supplies an explicit Format value; the emitter never reads package
// globals or mutable format state.
type Format struct {
	TagBgn    string
	TagEnd    string
	TagVoid   string
	TagArgEsc string
	TagArgUne string
	TagArgStr string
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

	TextStr     string
	TextComment string

	MixinBgn    string
	MixinEnd    string
	MixinVarBgn string
	MixinVar    string
	MixinVarEnd string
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
		MixinVarEnd: "\n",
	}
}

// Config is the explicit, immutable format-token and output-mode configuration
// for one emit.
type Config struct {
	Format     Format
	OutputMode OutputMode
}
