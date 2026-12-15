// Package runtime implements the template helpers emitted Pug source relies on.
// It depends only on the standard library so runtime behavior can be tested
// independently of the compiler, parser, AST and filesystem packages.
package runtime

import (
	"encoding/json"
	"fmt"
	"html"
	"html/template"
	"reflect"
	"sort"
	"strings"
)

// SafeHTML marks v as trusted HTML for Pug's explicit unescaped-output forms:
// unescaped interpolation (!{expr}) and unescaped buffered code (!= expr).
// Any source that uses either form calls this helper, so merging
// RuntimeFuncMap is required for those templates.
//
// The marker is deliberately blunt: it converts whatever v is — a plain
// string, a template.HTML, or any value fmt.Sprint can format — into
// template.HTML, so the rendered value bypasses html/template's HTML text
// escaping. That is the documented escape hatch (decision-14), not a default:
// #{} and = keep html/template's contextual escaping.
//
// html/template still owns contextual escaping outside HTML text. In a
// script/style context it JS/CSS-escapes the value, and in an attribute value
// it applies its attribute-context escaper, so an unescaped marker cannot
// inject live markup there. For trusted JSON in a <script> block, keep the
// value's Go type (template.JS) and use #{} instead: html/template honours
// template.JS in a JS context, while this helper intentionally collapses the
// type to template.HTML.
func SafeHTML(v any) template.HTML {
	if h, ok := v.(template.HTML); ok {
		return h
	}
	if v == nil {
		return ""
	}
	return template.HTML(fmt.Sprint(v))
}

// FuncMap returns the compiler helpers emitted source relies on:
//
//	safeHTML                 trusted output for !{} and != (decision-14)
//	add, sub, mul, div, mod  arithmetic with Go semantics
//	neg, pos                 unary minus and unary plus
//	ternary                  cond ? yes : no
//	list                     template-data slice for rest mixin parameters
//	spreadAttrs              attribute spread for &attributes(...)
//	xmlText, xmlAttr         XML escaping for XML output mode
//
// safeHTML is needed by any template that uses an unescaped form. The
// arithmetic helpers are compiler helpers: the compiler also emits the
// html/template built-ins eq, ne, lt, le, gt, ge, and, or, not, index, slice
// and len, so those need no entry here. Comparisons and boolean logic
// therefore use Go template semantics (including Go template truthiness and
// short-circuiting), never JavaScript coercion.
//
// Merge this map into the html/template FuncMap before parsing emitted source:
//
//	tmpl := template.New(name).Funcs(jade.RuntimeFuncMap()).Funcs(appFuncs)
//
// The map is fresh on every call, so a caller can add or override entries
// without changing another template set. Arithmetic helpers return an error
// for mixed or unsupported types: Go does not coerce int to int64 or int to
// float64, and neither does the compiler.
func FuncMap() template.FuncMap {
	return template.FuncMap{
		"safeHTML":    SafeHTML,
		"add":         arithAdd,
		"sub":         arithSub,
		"mul":         arithMul,
		"div":         arithDiv,
		"mod":         arithMod,
		"neg":         negValue,
		"pos":         posValue,
		"ternary":     ternaryValue,
		"list":        listValues,
		"spreadAttrs": spreadAttrs,
		"xmlText":     xmlTextValue,
		"xmlAttr":     xmlAttrValue,
	}
}

// spreadAttrs implements Pug `&attributes(...)`: it merges a tag's own
// attributes and one or more attribute maps into attribute text and returns
// template.HTMLAttr so the emitter can place the result in tag context.
// baseAttrs is a flat slice of (name, value, mode) triples built by the emitter
// with the `list` helper, where mode is "dynamic", "lit" (escaped static
// literal), "raw" (static != literal), "unesc" (dynamic != value treated as
// trusted HTML in attribute context) or "interp" (bound interpolated value
// supplied as per-segment literal/escaped/trusted descriptors). Tag class
// values come first and spread
// class values follow in spread order, joined with spaces; a spread id
// overrides the tag's id and a later spread id overrides an earlier one
// (nil/false removes it); other attributes are last-write-wins, as in Pug, so
// no duplicate HTML attribute is emitted.
//
// The supported spread value is a Go map with string keys (including
// map[string]string, map[string]any and named string key types). A bool true
// value renders boolean-style as `name="name"` like a literal Pug boolean
// attribute, while false and nil omit the attribute. Scalar values use the same
// attribute-context classification and escaping as html/template, and a
// []string (or string slice) class value is flattened. Output order is
// deterministic: class, id, then the remaining keys sorted. Non-map values,
// non-string keys, invalid attribute names and unsupported value kinds return
// an error so execution fails loudly instead of emitting wrong HTML.
func spreadAttrs(baseAttrs []any, maps ...any) (template.HTMLAttr, error) {
	var (
		classFrags []string
		classSeen  bool
		idVal      any
		idPresent  bool
		idMode     string
		attrs      = map[string]spreadAttrValue{}
	)
	if len(baseAttrs)%3 != 0 {
		return "", fmt.Errorf("&attributes: malformed base attribute list")
	}
	for i := 0; i < len(baseAttrs); i += 3 {
		name, ok := baseAttrs[i].(string)
		if !ok {
			return "", fmt.Errorf("&attributes: malformed base attribute name")
		}
		if !validSpreadAttrName(name) {
			return "", fmt.Errorf("&attributes: invalid attribute name %q", name)
		}
		val := baseAttrs[i+1]
		mode, ok := baseAttrs[i+2].(string)
		if !ok {
			return "", fmt.Errorf("&attributes: malformed base attribute mode")
		}
		switch name {
		case "class":
			frags, seen, err := renderClassFragments(val, mode)
			if err != nil {
				return "", err
			}
			if seen {
				classSeen = true
				classFrags = append(classFrags, frags...)
			}
		case "id":
			if val == nil {
				idPresent = false
				idVal = nil
				idMode = ""
				continue
			}
			idPresent = true
			idVal = val
			idMode = mode
		default:
			attrs[name] = spreadAttrValue{val: val, mode: mode}
		}
	}
	for _, m := range maps {
		entries, err := spreadEntries(m)
		if err != nil {
			return "", err
		}
		for key, val := range entries {
			switch key {
			case "class":
				frags, seen, err := renderClassFragments(val, "")
				if err != nil {
					return "", err
				}
				if seen {
					classSeen = true
					classFrags = append(classFrags, frags...)
				}
			case "id":
				if val == nil || isFalseBool(val) {
					idPresent = false
					idVal = nil
					idMode = ""
					continue
				}
				idPresent = true
				idVal = val
				idMode = ""
			default:
				attrs[key] = spreadAttrValue{val: val}
			}
		}
	}

	var out strings.Builder
	if classSeen {
		clean := make([]string, 0, len(classFrags))
		for _, frag := range classFrags {
			if frag != "" {
				clean = append(clean, frag)
			}
		}
		out.WriteString(` class="`)
		out.WriteString(strings.Join(clean, " "))
		out.WriteByte('"')
	}
	if idPresent {
		attr, ok, err := renderSpreadID(idVal, idMode)
		if err != nil {
			return "", err
		}
		if ok {
			out.WriteString(attr)
		}
	}
	keys := make([]string, 0, len(attrs))
	for key := range attrs {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		entry := attrs[key]
		var (
			attr string
			ok   bool
			err  error
		)
		switch entry.mode {
		case "raw":
			attr = " " + key + `="` + fmt.Sprint(entry.val) + `"`
			ok = true
		case "lit":
			attr = " " + key + `="` + html.EscapeString(fmt.Sprint(entry.val)) + `"`
			ok = true
		case "unesc":
			attr = " " + key + `="` + unescapedSpreadAttr(key, entry.val) + `"`
			ok = true
		case "interp":
			rendered, err := renderInterpSegments(key, entry.val)
			if err != nil {
				return "", err
			}
			attr = " " + key + `="` + rendered + `"`
			ok = true
		default:
			attr, ok, err = renderSpreadAttr(key, entry.val)
			if err != nil {
				return "", err
			}
		}
		if ok {
			out.WriteString(attr)
		}
	}
	return template.HTMLAttr(out.String()), nil
}

// spreadAttrValue is one merged attribute before rendering. mode is empty for a
// spread value, "dynamic" for an ordinary tag expression, "lit" for a static
// quoted literal (HTML-escaped only, never URL-filtered, matching the
// compiler's opaque quoted attributes), "raw" for a static != literal emitted
// verbatim, and "unesc" for a dynamic != value treated as trusted HTML in
// attribute context.
type spreadAttrValue struct {
	val  any
	mode string
}

// renderClassFragments flattens and escapes one class value according to its
// source mode, keeping the merged class attribute byte-compatible with the
// non-spread attribute paths.
func renderClassFragments(v any, mode string) ([]string, bool, error) {
	if mode == "interp" {
		rendered, err := renderInterpSegments("class", v)
		if err != nil {
			return nil, false, err
		}
		return []string{rendered}, true, nil
	}
	frags, seen, err := classFragments(v)
	if err != nil || !seen {
		return nil, seen, err
	}
	out := make([]string, 0, len(frags))
	for _, frag := range frags {
		switch mode {
		case "raw":
			out = append(out, frag)
		case "lit":
			out = append(out, html.EscapeString(frag))
		case "unesc":
			out = append(out, unescapedSpreadAttr("class", frag))
		default:
			out = append(out, escapeSpreadAttrHTML(frag))
		}
	}
	return out, true, nil
}

func renderSpreadID(val any, mode string) (string, bool, error) {
	switch mode {
	case "raw":
		return " id=\"" + fmt.Sprint(val) + "\"", true, nil
	case "lit":
		return " id=\"" + html.EscapeString(fmt.Sprint(val)) + "\"", true, nil
	case "unesc":
		return " id=\"" + unescapedSpreadAttr("id", val) + "\"", true, nil
	case "interp":
		rendered, err := renderInterpSegments("id", val)
		if err != nil {
			return "", false, err
		}
		return " id=\"" + rendered + "\"", true, nil
	default:
		return renderSpreadAttr("id", val)
	}
}

// renderInterpSegments renders a bound interpolated base attribute passed to
// spreadAttrs in mode "interp". The value is a list of (kind, value) pairs:
// "lit" literal text HTML-escaped as static attribute text, "esc" an escaped
// #{...} segment escaped in the attribute's context, and "trust" a !{...}
// segment normalized/filtered as trusted attribute text. Keeping segments
// separate means a trusted segment cannot relax escaping for its siblings.
func renderInterpSegments(key string, v any) (string, error) {
	segs, ok := v.([]any)
	if !ok {
		return "", fmt.Errorf("attribute interpolation: malformed segment list")
	}
	kindAttr := spreadAttrKind(key)
	urlQuery := false
	var b strings.Builder
	for _, raw := range segs {
		seg, ok := raw.([]any)
		if !ok || len(seg) != 2 {
			return "", fmt.Errorf("attribute interpolation: malformed segment")
		}
		kind, ok := seg[0].(string)
		if !ok {
			return "", fmt.Errorf("attribute interpolation: malformed segment kind")
		}
		switch kind {
		case "lit":
			lit, ok := seg[1].(string)
			if !ok {
				return "", fmt.Errorf("attribute interpolation: malformed literal segment")
			}
			if kindAttr == "url" && !urlQuery {
				for i := 0; i < len(lit); i++ {
					if lit[i] == '?' || lit[i] == '#' {
						urlQuery = true
						break
					}
				}
			}
			b.WriteString(html.EscapeString(lit))
		case "esc":
			if kindAttr == "url" {
				s := interpSegmentString(seg[1])
				if urlQuery {
					b.WriteString(escapeURLQuerySegment(s))
					continue
				}
				// html/template honours template.URL by skipping the scheme
				// filter, but still normalizes the URL; template.HTML is still
				// scheme-filtered in a URL attribute.
				if _, trusted := seg[1].(template.URL); !trusted {
					if !isSafeSpreadURL(s) {
						s = "#ZgotmplZ"
					}
				}
				b.WriteString(escapeSpreadAttrHTML(normalizeSpreadURL(s)))
				continue
			}
			if kindAttr == "plain" {
				if _, trusted := seg[1].(template.HTML); trusted {
					b.WriteString(unescapedSpreadAttr(key, seg[1]))
					continue
				}
			}
			b.WriteString(escapeSpreadValue(key, interpSegmentString(seg[1]), seg[1]))
		case "trust":
			if kindAttr == "url" {
				s := interpSegmentString(seg[1])
				if urlQuery {
					b.WriteString(escapeURLQuerySegment(s))
					continue
				}
				if !isSafeSpreadURL(s) {
					s = "#ZgotmplZ"
				}
				b.WriteString(escapeSpreadAttrHTML(normalizeSpreadURL(s)))
				continue
			}
			b.WriteString(unescapedSpreadAttr(key, seg[1]))
		default:
			return "", fmt.Errorf("attribute interpolation: unknown segment kind %q", kind)
		}
	}
	return b.String(), nil
}

// interpSegmentString formats one dynamic interpolation segment the way
// html/template renders an action value; nil renders as an empty attribute
// segment rather than fmt's "<nil>".
func interpSegmentString(v any) string {
	if v == nil {
		return ""
	}
	return fmt.Sprint(v)
}

// escapeURLQuerySegment mirrors html/template's URL query/fragment escaper for
// an action after a literal '?' or '#': only unreserved characters survive and
// all other bytes become lowercase percent escapes.
func escapeURLQuerySegment(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9',
			c == '-', c == '_', c == '.', c == '~':
			b.WriteByte(c)
		default:
			fmt.Fprintf(&b, "%%%02x", c)
		}
	}
	return b.String()
}

// unescapedSpreadAttr mirrors html/template's attribute-context handling of a
// trusted template.HTML value for the attribute's context: URL-bearing
// attributes still apply scheme filtering and URL normalization (an unsafe
// URL becomes #ZgotmplZ), on* handlers JSON/JS-escape the value so it stays a
// string, style/srcset use their filters, and plain attributes strip markup
// tags and normalize using html/template's attribute replacement table (which
// leaves existing entities' ampersands alone).
func unescapedSpreadAttr(key string, v any) string {
	if v == nil {
		return ""
	}
	s := fmt.Sprint(v)
	switch spreadAttrKind(key) {
	case "url":
		if !isSafeSpreadURL(s) {
			s = "#ZgotmplZ"
		} else {
			s = normalizeSpreadURL(s)
		}
		return escapeSpreadAttrHTML(s)
	case "js":
		if encoded, err := json.Marshal(s); err == nil {
			s = string(encoded)
		}
		return escapeSpreadAttrHTML(s)
	case "css":
		return escapeSpreadAttrHTML(filterSpreadCSS(s))
	case "srcset":
		return escapeSpreadAttrHTML(filterSpreadSrcset(s))
	default:
		return unescapedSpreadText(v)
	}
}

// unescapedSpreadText mirrors html/template's plain attribute-context handling
// of trusted template.HTML: strip markup tags and use the normalizing
// attribute replacement table (which leaves existing entities' ampersands
// alone).
func unescapedSpreadText(v any) string {
	if v == nil {
		return ""
	}
	return escapeSpreadNormAttrHTML(stripSpreadTags(fmt.Sprint(v)))
}

func escapeSpreadNormAttrHTML(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		switch r {
		case 0:
			b.WriteString("\uFFFD")
		case '"':
			b.WriteString("&#34;")
		case '\'':
			b.WriteString("&#39;")
		case '+':
			b.WriteString("&#43;")
		case '<':
			b.WriteString("&lt;")
		case '>':
			b.WriteString("&gt;")
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

// stripSpreadTags removes HTML tags and comments from trusted attribute text,
// matching the tag-stripping html/template applies to template.HTML in an
// attribute context. Angle brackets that do not open a tag are kept as text.
func stripSpreadTags(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); {
		if s[i] != '<' {
			b.WriteByte(s[i])
			i++
			continue
		}
		if strings.HasPrefix(s[i:], "<!--") {
			if j := strings.Index(s[i+4:], "-->"); j >= 0 {
				i += 4 + j + 3
				continue
			}
			return b.String()
		}
		j := i + 1
		if j >= len(s) || !(isSpreadASCIIAlpha(s[j]) || s[j] == '/' || s[j] == '!' || s[j] == '?') {
			b.WriteByte('<')
			i++
			continue
		}
		var quote byte
		closed := false
		for j < len(s) {
			c := s[j]
			if quote != 0 {
				if c == quote {
					quote = 0
				}
				j++
				continue
			}
			if c == '"' || c == '\'' {
				quote = c
				j++
				continue
			}
			if c == '>' {
				closed = true
				j++
				break
			}
			j++
		}
		if !closed {
			return b.String()
		}
		i = j
	}
	return b.String()
}

func isSpreadASCIIAlpha(c byte) bool {
	return ('a' <= c && c <= 'z') || ('A' <= c && c <= 'Z')
}

// spreadEntries validates one spread value and returns its string-keyed
// entries. A typed nil map is a valid empty spread; a nil interface is not a
// map and is an error rather than silently dropping the attributes.
func spreadEntries(m any) (map[string]any, error) {
	if m == nil {
		return nil, fmt.Errorf("&attributes expects a map with string keys, got nil")
	}
	rv := reflect.ValueOf(m)
	if rv.Kind() != reflect.Map {
		return nil, fmt.Errorf("&attributes expects a map with string keys, got %T", m)
	}
	if rv.Type().Key().Kind() != reflect.String {
		return nil, fmt.Errorf("&attributes expects a map with string keys, got %T", m)
	}
	entries := make(map[string]any, rv.Len())
	iter := rv.MapRange()
	for iter.Next() {
		key := iter.Key().String()
		if !validSpreadAttrName(key) {
			return nil, fmt.Errorf("&attributes: invalid attribute name %q", key)
		}
		var val any
		if mv := iter.Value(); mv.IsValid() {
			val = mv.Interface()
		}
		entries[key] = val
	}
	return entries, nil
}

// classFragments flattens a class value into string fragments. false and nil
// contribute nothing and do not mark the class attribute present; an empty
// string marks it present so `class=""` remains observable like an ordinary
// attribute expression.
func classFragments(v any) (frags []string, seen bool, err error) {
	if v == nil {
		return nil, false, nil
	}
	rv := reflect.ValueOf(v)
	switch rv.Kind() {
	case reflect.Bool:
		if !rv.Bool() {
			return nil, false, nil
		}
		return []string{"true"}, true, nil
	case reflect.String:
		return []string{rv.String()}, true, nil
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr,
		reflect.Float32, reflect.Float64:
		return []string{fmt.Sprint(v)}, true, nil
	case reflect.Slice, reflect.Array:
		if rv.Kind() == reflect.Slice && rv.IsNil() {
			return nil, false, nil
		}
		var out []string
		for i := 0; i < rv.Len(); i++ {
			f, s, err := classFragments(rv.Index(i).Interface())
			if err != nil {
				return nil, false, err
			}
			if s {
				seen = true
			}
			out = append(out, f...)
		}
		return out, seen, nil
	default:
		return nil, false, fmt.Errorf("&attributes: class value has unsupported type %T", v)
	}
}

func isFalseBool(v any) bool {
	if v == nil {
		return false
	}
	rv := reflect.ValueOf(v)
	return rv.Kind() == reflect.Bool && !rv.Bool()
}

func renderSpreadAttr(key string, val any) (string, bool, error) {
	if val == nil {
		return "", false, nil
	}
	rv := reflect.ValueOf(val)
	switch rv.Kind() {
	case reflect.Bool:
		if !rv.Bool() {
			return "", false, nil
		}
		// Match the compiler's literal boolean attribute form: name="name".
		return " " + key + `="` + html.EscapeString(key) + `"`, true, nil
	case reflect.String:
		return " " + key + `="` + escapeSpreadValue(key, rv.String(), val) + `"`, true, nil
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr,
		reflect.Float32, reflect.Float64:
		return " " + key + `="` + escapeSpreadValue(key, fmt.Sprint(val), val) + `"`, true, nil
	default:
		return "", false, fmt.Errorf("&attributes: attribute %q has unsupported value type %T", key, val)
	}
}

// escapeSpreadValue escapes one dynamic/spread scalar value in attribute
// context. It mirrors html/template's attrType classification and escapers:
// plain attributes are HTML-attribute-escaped, URL-bearing and data-*/namespaced
// URI attributes are scheme-filtered and normalized, on* event handlers are
// JSON/JS-string-escaped so data cannot become executable statements, style
// attributes go through a conservative CSS value filter, and srcset candidates
// are filtered per URL. A template.URL/CSS/JS/Srcset value is explicitly
// trusted by the app.
func escapeSpreadValue(key, s string, raw any) string {
	switch spreadAttrKind(key) {
	case "url":
		if _, trusted := raw.(template.URL); !trusted {
			if !isSafeSpreadURL(s) {
				s = "#ZgotmplZ"
			} else {
				s = normalizeSpreadURL(s)
			}
		}
		return escapeSpreadAttrHTML(s)
	case "js":
		if js, trusted := raw.(template.JS); trusted {
			return escapeSpreadAttrHTML(string(js))
		}
		if jsStr, trusted := raw.(template.JSStr); trusted {
			return escapeSpreadAttrHTML(`"` + string(jsStr) + `"`)
		}
		encoded, err := json.Marshal(s)
		if err == nil {
			s = string(encoded)
		}
		return escapeSpreadAttrHTML(s)
	case "css":
		if _, trusted := raw.(template.CSS); !trusted {
			s = filterSpreadCSS(s)
		}
		return escapeSpreadAttrHTML(s)
	case "srcset":
		if _, trusted := raw.(template.Srcset); !trusted {
			s = filterSpreadSrcset(s)
		}
		return escapeSpreadAttrHTML(s)
	default:
		return escapeSpreadAttrHTML(s)
	}
}

// spreadAttrKind mirrors html/template's attrType classification for the
// contexts this runtime helper has to reproduce: URL, JS (on* handlers), CSS
// (style), srcset, or plain attribute text.
func spreadAttrKind(key string) string {
	name := strings.ToLower(key)
	if strings.HasPrefix(name, "data-") {
		name = name[len("data-"):]
	} else if prefix, short, ok := strings.Cut(name, ":"); ok {
		if prefix == "xmlns" {
			return "url"
		}
		name = short
	}
	switch name {
	case "action", "archive", "background", "cite", "classid", "codebase", "data",
		"formaction", "href", "icon", "longdesc", "manifest", "poster", "profile",
		"src", "usemap", "xmlns":
		return "url"
	case "style":
		return "css"
	case "srcset":
		return "srcset"
	}
	if strings.HasPrefix(name, "on") {
		return "js"
	}
	if strings.Contains(name, "src") || strings.Contains(name, "uri") || strings.Contains(name, "url") {
		return "url"
	}
	return "plain"
}

// escapeSpreadAttrHTML matches html/template's quoted-attribute replacement
// table so dynamic/spread values match the non-spread dynamic attribute path.
func escapeSpreadAttrHTML(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		switch r {
		case 0:
			b.WriteString("\uFFFD")
		case '"':
			b.WriteString("&#34;")
		case '&':
			b.WriteString("&amp;")
		case '\'':
			b.WriteString("&#39;")
		case '+':
			b.WriteString("&#43;")
		case '<':
			b.WriteString("&lt;")
		case '>':
			b.WriteString("&gt;")
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

// isSafeSpreadURL mirrors html/template's scheme policy: relative URLs and
// http, https and mailto are safe; other schemes are filtered.
func isSafeSpreadURL(s string) bool {
	if protocol, _, ok := strings.Cut(s, ":"); ok && !strings.Contains(protocol, "/") {
		if !strings.EqualFold(protocol, "http") &&
			!strings.EqualFold(protocol, "https") &&
			!strings.EqualFold(protocol, "mailto") {
			return false
		}
	}
	return true
}

// normalizeSpreadURL mirrors html/template's URL normalizer: it percent-encodes
// bytes outside the allowed URL set and leaves existing valid escapes intact.
func normalizeSpreadURL(s string) string {
	var b strings.Builder
	written := 0
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch c {
		case '!', '#', '$', '&', '*', '+', ',', '/', ':', ';', '=', '?', '@', '[', ']',
			'-', '.', '_', '~':
			continue
		case '%':
			if i+2 < len(s) && isSpreadHex(s[i+1]) && isSpreadHex(s[i+2]) {
				continue
			}
		default:
			if ('a' <= c && c <= 'z') || ('A' <= c && c <= 'Z') || ('0' <= c && c <= '9') {
				continue
			}
		}
		b.WriteString(s[written:i])
		fmt.Fprintf(&b, "%%%02x", c)
		written = i + 1
	}
	b.WriteString(s[written:])
	return b.String()
}

func isSpreadHex(c byte) bool {
	return ('0' <= c && c <= '9') || ('a' <= c && c <= 'f') || ('A' <= c && c <= 'F')
}

// filterSpreadCSS mirrors html/template's conservative CSS value filter: it
// rejects characters that can break declaration boundaries or invoke legacy
// scriptable CSS values. A template.CSS value bypasses this filter as trusted.
func filterSpreadCSS(s string) string {
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case 0, '"', '\'', '(', ')', '/', ';', '@', '[', '\\', ']', '`', '{', '}', '<', '>':
			return "ZgotmplZ"
		case '-':
			if i != 0 && s[i-1] == '-' {
				return "ZgotmplZ"
			}
		}
	}
	lower := strings.ToLower(s)
	if strings.Contains(lower, "expression") || strings.Contains(lower, "mozbinding") {
		return "ZgotmplZ"
	}
	return s
}

// filterSpreadSrcset mirrors html/template's srcset sanitizer: each comma
// separated candidate is URL-filtered and normalized, and a candidate with an
// unsafe URL or invalid metadata becomes #ZgotmplZ.
func filterSpreadSrcset(s string) string {
	var b strings.Builder
	written := 0
	for i := 0; i < len(s); i++ {
		if s[i] == ',' {
			filterSpreadSrcsetElement(s, written, i, &b)
			b.WriteByte(',')
			written = i + 1
		}
	}
	filterSpreadSrcsetElement(s, written, len(s), &b)
	return b.String()
}

func filterSpreadSrcsetElement(s string, left, right int, b *strings.Builder) {
	start := left
	for start < right && isSpreadHTMLSpace(s[start]) {
		start++
	}
	end := right
	for i := start; i < right; i++ {
		if isSpreadHTMLSpace(s[i]) {
			end = i
			break
		}
	}
	url := s[start:end]
	if isSafeSpreadURL(url) {
		metadataOK := true
		for i := end; i < right; i++ {
			if !isSpreadHTMLSpace(s[i]) && !isSpreadASCIIAlnum(s[i]) {
				metadataOK = false
				break
			}
		}
		if metadataOK {
			b.WriteString(s[left:start])
			b.WriteString(normalizeSpreadURL(url))
			b.WriteString(s[end:right])
			return
		}
	}
	b.WriteString("#ZgotmplZ")
}

func isSpreadHTMLSpace(c byte) bool {
	switch c {
	case ' ', '\t', '\n', '\f', '\r':
		return true
	}
	return false
}

func isSpreadASCIIAlnum(c byte) bool {
	return ('a' <= c && c <= 'z') || ('A' <= c && c <= 'Z') || ('0' <= c && c <= '9')
}

func validSpreadAttrName(name string) bool {
	if name == "" {
		return false
	}
	for _, r := range name {
		if r <= 0x20 || r == 0x7f {
			return false
		}
		switch r {
		case '"', '\'', '>', '<', '/', '=', '`':
			return false
		}
	}
	return true
}

// listValues builds the template-data slice bound to a rest mixin parameter. A
// call with no trailing arguments yields an empty non-nil slice, so `len rest`,
// `each` and `if rest` behave consistently.
func listValues(args ...any) []any {
	if len(args) == 0 {
		return []any{}
	}
	return args
}

func arithAdd(a, b any) (any, error) { return arithOp("+", a, b) }
func arithSub(a, b any) (any, error) { return arithOp("-", a, b) }
func arithMul(a, b any) (any, error) { return arithOp("*", a, b) }
func arithDiv(a, b any) (any, error) { return arithOp("/", a, b) }
func arithMod(a, b any) (any, error) { return arithOp("%", a, b) }

// ternaryValue implements the simple ternary. The condition must be a Go bool;
// a non-boolean value is a template execution error instead of JavaScript
// truthiness.
func ternaryValue(cond bool, yes, no any) any {
	if cond {
		return yes
	}
	return no
}

// arithOp applies op to two operands of the same Go type. Go's untyped
// constants become int or float64 in html/template, and data values keep
// their declared type, so same-type arithmetic is exactly Go arithmetic.
func arithOp(op string, a, b any) (any, error) {
	av, bv := reflect.ValueOf(a), reflect.ValueOf(b)
	if !av.IsValid() || !bv.IsValid() {
		return nil, fmt.Errorf("%s: nil operand", opName(op))
	}
	if av.Type() != bv.Type() {
		return nil, fmt.Errorf("%s: mismatched types %T and %T (Go does not coerce)", opName(op), a, b)
	}

	switch av.Kind() {
	case reflect.String:
		if op != "+" {
			return nil, fmt.Errorf("%s: operator %s is not defined for %T", opName(op), op, a)
		}
		out := reflect.New(av.Type()).Elem()
		out.SetString(av.String() + bv.String())
		return out.Interface(), nil

	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		x, y := av.Int(), bv.Int()
		var z int64
		switch op {
		case "+":
			z = x + y
		case "-":
			z = x - y
		case "*":
			z = x * y
		case "/":
			if y == 0 {
				return nil, fmt.Errorf("div: integer divide by zero")
			}
			z = x / y
		case "%":
			if y == 0 {
				return nil, fmt.Errorf("mod: integer divide by zero")
			}
			z = x % y
		default:
			return nil, fmt.Errorf("%s: unsupported operator", opName(op))
		}
		return intValue(av.Type(), z), nil

	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		x, y := av.Uint(), bv.Uint()
		var z uint64
		switch op {
		case "+":
			z = x + y
		case "-":
			z = x - y
		case "*":
			z = x * y
		case "/":
			if y == 0 {
				return nil, fmt.Errorf("div: integer divide by zero")
			}
			z = x / y
		case "%":
			if y == 0 {
				return nil, fmt.Errorf("mod: integer divide by zero")
			}
			z = x % y
		default:
			return nil, fmt.Errorf("%s: unsupported operator", opName(op))
		}
		return uintValue(av.Type(), z), nil

	case reflect.Float32:
		if op == "%" {
			return nil, fmt.Errorf("mod: operator %% is not defined for %T (Go has no float modulo)", a)
		}
		// Compute in float32 so rounding matches Go's float32 arithmetic.
		x, y := float32(av.Float()), float32(bv.Float())
		var z float32
		switch op {
		case "+":
			z = x + y
		case "-":
			z = x - y
		case "*":
			z = x * y
		case "/":
			z = x / y
		default:
			return nil, fmt.Errorf("%s: unsupported operator", opName(op))
		}
		return floatValue(av.Type(), float64(z)), nil

	case reflect.Float64:
		if op == "%" {
			return nil, fmt.Errorf("mod: operator %% is not defined for %T (Go has no float modulo)", a)
		}
		x, y := av.Float(), bv.Float()
		var z float64
		switch op {
		case "+":
			z = x + y
		case "-":
			z = x - y
		case "*":
			z = x * y
		case "/":
			z = x / y
		default:
			return nil, fmt.Errorf("%s: unsupported operator", opName(op))
		}
		return floatValue(av.Type(), z), nil

	default:
		return nil, fmt.Errorf("%s: %T is not a number", opName(op), a)
	}
}

// negValue applies Go unary minus. Unsigned values wrap, as they do in Go.
func negValue(a any) (any, error) {
	v := reflect.ValueOf(a)
	if !v.IsValid() {
		return nil, fmt.Errorf("neg: nil operand")
	}
	switch v.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return intValue(v.Type(), -v.Int()), nil
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return uintValue(v.Type(), -v.Uint()), nil
	case reflect.Float32, reflect.Float64:
		return floatValue(v.Type(), -v.Float()), nil
	default:
		return nil, fmt.Errorf("neg: %T is not a number", a)
	}
}

// posValue applies Go unary plus: it accepts a number and returns it unchanged.
func posValue(a any) (any, error) {
	v := reflect.ValueOf(a)
	if !v.IsValid() {
		return nil, fmt.Errorf("pos: nil operand")
	}
	switch v.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr,
		reflect.Float32, reflect.Float64:
		return a, nil
	default:
		return nil, fmt.Errorf("pos: %T is not a number", a)
	}
}

func opName(op string) string {
	switch op {
	case "+":
		return "add"
	case "-":
		return "sub"
	case "*":
		return "mul"
	case "/":
		return "div"
	case "%":
		return "mod"
	}
	return op
}

func intValue(t reflect.Type, v int64) any {
	out := reflect.New(t).Elem()
	out.SetInt(v)
	return out.Interface()
}

func uintValue(t reflect.Type, v uint64) any {
	out := reflect.New(t).Elem()
	out.SetUint(v)
	return out.Interface()
}

func floatValue(t reflect.Type, v float64) any {
	out := reflect.New(t).Elem()
	out.SetFloat(v)
	return out.Interface()
}
