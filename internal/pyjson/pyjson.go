// Package pyjson reproduces the parts of CPython's json module and object model the
// design-system scripts rely on: json.loads (with an optional duplicate-key hook),
// json.dumps with ensure_ascii, sort_keys and indent, ==, str() of scalars, and the
// hash equality of dict keys and set members.
//
// Values are nil (None), bool, *big.Int (int), float64 (float), string (str), []any
// (list) and *Object (dict, insertion ordered).
package pyjson

import (
	"fmt"
	"math"
	"math/big"
	"sort"
	"strconv"
	"strings"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/abakuc/design-system/internal/pyerr"
)

// Object is a dict with Python's insertion order: assigning an existing key keeps
// its position and replaces its value.
type Object struct {
	Keys   []string
	values map[string]any
}

func NewObject() *Object { return &Object{values: map[string]any{}} }

func (o *Object) Set(k string, v any) {
	if _, ok := o.values[k]; !ok {
		o.Keys = append(o.Keys, k)
	}
	o.values[k] = v
}

func (o *Object) Get(k string) (any, bool) {
	v, ok := o.values[k]
	return v, ok
}

func (o *Object) Has(k string) bool { _, ok := o.values[k]; return ok }

func (o *Object) Len() int { return len(o.Keys) }

// Delete removes k, keeping the order of the others.
func (o *Object) Delete(k string) {
	if _, ok := o.values[k]; !ok {
		return
	}
	delete(o.values, k)
	for i, key := range o.Keys {
		if key == k {
			o.Keys = append(o.Keys[:i:i], o.Keys[i+1:]...)
			break
		}
	}
}

// Int returns a Python int.
func Int(n int64) *big.Int { return big.NewInt(n) }

// TypeName is type(v).__name__.
func TypeName(v any) string {
	switch v.(type) {
	case nil:
		return "NoneType"
	case bool:
		return "bool"
	case *big.Int:
		return "int"
	case float64:
		return "float"
	case string:
		return "str"
	case []any:
		return "list"
	case *Object:
		return "dict"
	}
	return fmt.Sprintf("%T", v)
}

// Index is v[key] for a str key.
func Index(v any, key string) any {
	switch t := v.(type) {
	case *Object:
		if x, ok := t.Get(key); ok {
			return x
		}
		pyerr.Raise("KeyError", pyerr.Repr(key))
	case []any:
		pyerr.Raise("TypeError", "list indices must be integers or slices, not str")
	case string:
		pyerr.Raise("TypeError", "string indices must be integers, not 'str'")
	default:
		pyerr.Raisef("TypeError", "'%s' object is not subscriptable", TypeName(v))
	}
	return nil
}

// GetDefault is v.get(key, def) on a dict.
func GetDefault(v any, key string, def any) any {
	o, ok := v.(*Object)
	if !ok {
		pyerr.Raisef("AttributeError", "'%s' object has no attribute 'get'", TypeName(v))
	}
	if x, ok := o.Get(key); ok {
		return x
	}
	return def
}

// Iter is iter(v): list items, dict keys or the characters of a str.
func Iter(v any) []any {
	switch t := v.(type) {
	case []any:
		return t
	case *Object:
		out := make([]any, len(t.Keys))
		for i, k := range t.Keys {
			out[i] = k
		}
		return out
	case string:
		var out []any
		for _, r := range t {
			out = append(out, string(r))
		}
		return out
	}
	pyerr.Raisef("TypeError", "'%s' object is not iterable", TypeName(v))
	return nil
}

// Len is len(v).
func Len(v any) int {
	switch t := v.(type) {
	case []any:
		return len(t)
	case *Object:
		return t.Len()
	case string:
		return utf8.RuneCountInString(t)
	}
	pyerr.Raisef("TypeError", "object of type '%s' has no len()", TypeName(v))
	return 0
}

// Str requires a str, as re.fullmatch and friends do.
func Str(v any) string {
	s, ok := v.(string)
	if !ok {
		pyerr.Raisef("TypeError", "expected string or bytes-like object, got '%s'", TypeName(v))
	}
	return s
}

func numeric(v any) (*big.Rat, bool, bool) {
	switch t := v.(type) {
	case bool:
		if t {
			return big.NewRat(1, 1), true, false
		}
		return new(big.Rat), true, false
	case *big.Int:
		return new(big.Rat).SetInt(t), true, false
	case float64:
		if math.IsNaN(t) || math.IsInf(t, 0) {
			return nil, true, true
		}
		r := new(big.Rat)
		r.SetFloat64(t)
		return r, true, false
	}
	return nil, false, false
}

// Equal is Python ==.
func Equal(a, b any) bool {
	ra, na, specialA := numeric(a)
	rb, nb, specialB := numeric(b)
	if na || nb {
		if !(na && nb) {
			return false
		}
		if specialA || specialB {
			fa, oka := a.(float64)
			fb, okb := b.(float64)
			return oka && okb && fa == fb
		}
		return ra.Cmp(rb) == 0
	}
	switch x := a.(type) {
	case nil:
		return b == nil
	case string:
		y, ok := b.(string)
		return ok && x == y
	case []any:
		y, ok := b.([]any)
		if !ok || len(x) != len(y) {
			return false
		}
		for i := range x {
			if !Equal(x[i], y[i]) {
				return false
			}
		}
		return true
	case *Object:
		y, ok := b.(*Object)
		if !ok || x.Len() != y.Len() {
			return false
		}
		for _, k := range x.Keys {
			yv, ok := y.Get(k)
			if !ok {
				return false
			}
			xv, _ := x.Get(k)
			if !Equal(xv, yv) {
				return false
			}
		}
		return true
	}
	return false
}

// HashKey returns a string that is equal for two values exactly when Python treats
// them as the same dict key or set member; unhashable values raise TypeError.
func HashKey(v any) string {
	if r, ok, special := numeric(v); ok {
		if special {
			return "f:" + strconv.FormatFloat(v.(float64), 'g', -1, 64)
		}
		return "n:" + r.RatString()
	}
	switch t := v.(type) {
	case nil:
		return "None"
	case string:
		return "s:" + t
	}
	pyerr.Raisef("TypeError", "unhashable type: '%s'", TypeName(v))
	return ""
}

// PyStr is str(v) for scalars and the repr of containers.
func PyStr(v any) string {
	switch t := v.(type) {
	case string:
		return t
	}
	return PyRepr(v)
}

// PyRepr is repr(v).
func PyRepr(v any) string {
	switch t := v.(type) {
	case nil:
		return "None"
	case bool:
		if t {
			return "True"
		}
		return "False"
	case *big.Int:
		return t.String()
	case float64:
		return FloatRepr(t)
	case string:
		return pyerr.Repr(t)
	case []any:
		parts := make([]string, len(t))
		for i, x := range t {
			parts[i] = PyRepr(x)
		}
		return "[" + strings.Join(parts, ", ") + "]"
	case *Object:
		parts := make([]string, len(t.Keys))
		for i, k := range t.Keys {
			x, _ := t.Get(k)
			parts[i] = pyerr.Repr(k) + ": " + PyRepr(x)
		}
		return "{" + strings.Join(parts, ", ") + "}"
	}
	return fmt.Sprint(v)
}

// FloatRepr is float.__repr__: the shortest round-tripping digits, positional when
// the decimal exponent is in [-4, 16) and scientific otherwise.
func FloatRepr(f float64) string {
	switch {
	case math.IsNaN(f):
		return "nan"
	case math.IsInf(f, 1):
		return "inf"
	case math.IsInf(f, -1):
		return "-inf"
	}
	e := strconv.FormatFloat(f, 'e', -1, 64)
	sign := ""
	if e[0] == '-' {
		sign, e = "-", e[1:]
	}
	mant, expStr, _ := strings.Cut(e, "e")
	exp, _ := strconv.Atoi(expStr)
	digits := strings.Replace(mant, ".", "", 1)
	decpt := exp + 1
	if -4 < decpt && decpt <= 16 {
		var s string
		switch {
		case decpt <= 0:
			s = "0." + strings.Repeat("0", -decpt) + digits
		case decpt >= len(digits):
			s = digits + strings.Repeat("0", decpt-len(digits)) + ".0"
		default:
			s = digits[:decpt] + "." + digits[decpt:]
		}
		return sign + s
	}
	m := digits[:1]
	if len(digits) > 1 {
		m += "." + digits[1:]
	}
	esign := "+"
	if exp < 0 {
		esign, exp = "-", -exp
	}
	return fmt.Sprintf("%s%se%s%02d", sign, m, esign, exp)
}

// Options are json.dumps keyword arguments.
type Options struct {
	SortKeys bool
	Indent   int // -1 for None
}

// Dumps is json.dumps(v, ensure_ascii=True, ...).
func Dumps(v any, o Options) string {
	var b strings.Builder
	dump(&b, v, o, 0)
	return b.String()
}

func dump(b *strings.Builder, v any, o Options, level int) {
	switch t := v.(type) {
	case nil:
		b.WriteString("null")
	case bool:
		if t {
			b.WriteString("true")
		} else {
			b.WriteString("false")
		}
	case *big.Int:
		b.WriteString(t.String())
	case float64:
		switch {
		case math.IsNaN(t):
			b.WriteString("NaN")
		case math.IsInf(t, 1):
			b.WriteString("Infinity")
		case math.IsInf(t, -1):
			b.WriteString("-Infinity")
		default:
			b.WriteString(FloatRepr(t))
		}
	case string:
		b.WriteString(Quote(t))
	case []any:
		if len(t) == 0 {
			b.WriteString("[]")
			return
		}
		b.WriteByte('[')
		for i, x := range t {
			if i > 0 {
				b.WriteString(itemSep(o))
			}
			newline(b, o, level+1)
			dump(b, x, o, level+1)
		}
		newline(b, o, level)
		b.WriteByte(']')
	case *Object:
		if t.Len() == 0 {
			b.WriteString("{}")
			return
		}
		keys := append([]string(nil), t.Keys...)
		if o.SortKeys {
			sort.Strings(keys)
		}
		b.WriteByte('{')
		for i, k := range keys {
			if i > 0 {
				b.WriteString(itemSep(o))
			}
			newline(b, o, level+1)
			b.WriteString(Quote(k))
			b.WriteString(": ")
			x, _ := t.Get(k)
			dump(b, x, o, level+1)
		}
		newline(b, o, level)
		b.WriteByte('}')
	default:
		panic(fmt.Sprintf("pyjson: cannot encode %T", v))
	}
}

func itemSep(o Options) string {
	if o.Indent >= 0 {
		return ","
	}
	return ", "
}

func newline(b *strings.Builder, o Options, level int) {
	if o.Indent >= 0 {
		b.WriteByte('\n')
		b.WriteString(strings.Repeat(" ", o.Indent*level))
	}
}

// Quote is the ensure_ascii string encoder.
func Quote(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch r {
		case '"':
			b.WriteString(`\"`)
		case '\\':
			b.WriteString(`\\`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		case '\b':
			b.WriteString(`\b`)
		case '\f':
			b.WriteString(`\f`)
		default:
			switch {
			case r >= ' ' && r <= '~':
				b.WriteRune(r)
			case r > 0xffff:
				r1, r2 := utf16.EncodeRune(r)
				fmt.Fprintf(&b, `\u%04x\u%04x`, r1, r2)
			default:
				fmt.Fprintf(&b, `\u%04x`, r)
			}
		}
	}
	b.WriteByte('"')
	return b.String()
}

// DecodeError is json.JSONDecodeError. Its messages differ between CPython
// versions, so callers compare the class only.
const DecodeError = "json.decoder.JSONDecodeError"

type parser struct {
	s      string
	i      int
	unique bool
}

// Loads is json.loads(s). With unique, an object whose pairs repeat a key raises
// ValueError('duplicate JSON key: '+key) when it closes, as read_json's
// object_pairs_hook does.
func Loads(s string, unique bool) any {
	p := &parser{s: s, unique: unique}
	if strings.HasPrefix(s, "\ufeff") {
		p.fail("Unexpected UTF-8 BOM (decode using utf-8-sig)")
	}
	p.ws()
	v := p.value()
	p.ws()
	if p.i != len(p.s) {
		p.fail("Extra data")
	}
	return v
}

func (p *parser) fail(msg string) {
	line := strings.Count(p.s[:p.i], "\n") + 1
	col := utf8.RuneCountInString(p.s[strings.LastIndex(p.s[:p.i], "\n")+1:p.i]) + 1
	pyerr.Raisef(DecodeError, "%s: line %d column %d (char %d)", msg, line, col, utf8.RuneCountInString(p.s[:p.i]))
}

func (p *parser) ws() {
	for p.i < len(p.s) {
		switch p.s[p.i] {
		case ' ', '\t', '\n', '\r':
			p.i++
		default:
			return
		}
	}
}

func (p *parser) value() any {
	if p.i >= len(p.s) {
		p.fail("Expecting value")
	}
	rest := p.s[p.i:]
	switch c := p.s[p.i]; {
	case c == '"':
		p.i++
		return p.str()
	case c == '{':
		p.i++
		return p.object()
	case c == '[':
		p.i++
		return p.array()
	case strings.HasPrefix(rest, "null"):
		p.i += 4
		return nil
	case strings.HasPrefix(rest, "true"):
		p.i += 4
		return true
	case strings.HasPrefix(rest, "false"):
		p.i += 5
		return false
	case strings.HasPrefix(rest, "NaN"):
		p.i += 3
		return math.NaN()
	case strings.HasPrefix(rest, "Infinity"):
		p.i += 8
		return math.Inf(1)
	case strings.HasPrefix(rest, "-Infinity"):
		p.i += 9
		return math.Inf(-1)
	case c == '-' || (c >= '0' && c <= '9'):
		return p.number()
	}
	p.fail("Expecting value")
	return nil
}

func isDigit(c byte) bool { return c >= '0' && c <= '9' }

func (p *parser) number() any {
	start := p.i
	if p.s[p.i] == '-' {
		p.i++
	}
	if p.i >= len(p.s) || !isDigit(p.s[p.i]) {
		p.i = start
		p.fail("Expecting value")
	}
	if p.s[p.i] == '0' {
		p.i++
	} else {
		for p.i < len(p.s) && isDigit(p.s[p.i]) {
			p.i++
		}
	}
	isFloat := false
	if p.i+1 < len(p.s) && p.s[p.i] == '.' && isDigit(p.s[p.i+1]) {
		isFloat = true
		p.i += 2
		for p.i < len(p.s) && isDigit(p.s[p.i]) {
			p.i++
		}
	}
	if p.i < len(p.s) && (p.s[p.i] == 'e' || p.s[p.i] == 'E') {
		j := p.i + 1
		if j < len(p.s) && (p.s[j] == '+' || p.s[j] == '-') {
			j++
		}
		if j < len(p.s) && isDigit(p.s[j]) {
			for j < len(p.s) && isDigit(p.s[j]) {
				j++
			}
			isFloat = true
			p.i = j
		}
	}
	text := p.s[start:p.i]
	if isFloat {
		f, err := strconv.ParseFloat(text, 64)
		if err != nil && !strings.Contains(err.Error(), "range") {
			panic(err)
		}
		return f
	}
	n, _ := new(big.Int).SetString(text, 10)
	return n
}

func (p *parser) str() string {
	start := p.i - 1
	var b strings.Builder
	for {
		if p.i >= len(p.s) {
			p.i = start
			p.fail("Unterminated string starting at")
		}
		c := p.s[p.i]
		switch {
		case c == '"':
			p.i++
			return b.String()
		case c == '\\':
			p.i++
			if p.i >= len(p.s) {
				p.i = start
				p.fail("Unterminated string starting at")
			}
			e := p.s[p.i]
			p.i++
			switch e {
			case '"', '\\', '/':
				b.WriteByte(e)
			case 'b':
				b.WriteByte('\b')
			case 'f':
				b.WriteByte('\f')
			case 'n':
				b.WriteByte('\n')
			case 'r':
				b.WriteByte('\r')
			case 't':
				b.WriteByte('\t')
			case 'u':
				r := p.hex4()
				if r >= 0xd800 && r <= 0xdbff && strings.HasPrefix(p.s[p.i:], `\u`) {
					save := p.i
					p.i += 2
					r2 := p.hex4()
					if r2 >= 0xdc00 && r2 <= 0xdfff {
						r = utf16.DecodeRune(r, r2)
					} else {
						p.i = save
					}
				}
				// Lone surrogates are outside the comparison domain.
				b.WriteRune(r)
			default:
				p.i -= 2
				p.fail("Invalid \\escape")
			}
		case c < 0x20:
			p.fail("Invalid control character at")
		default:
			b.WriteByte(c)
			p.i++
		}
	}
}

func (p *parser) hex4() rune {
	if p.i+4 > len(p.s) {
		p.i -= 2
		p.fail("Invalid \\uXXXX escape")
	}
	v, err := strconv.ParseUint(p.s[p.i:p.i+4], 16, 32)
	if err != nil || strings.ContainsAny(p.s[p.i:p.i+4], "+-xX_") {
		p.i -= 2
		p.fail("Invalid \\uXXXX escape")
	}
	p.i += 4
	return rune(v)
}

func (p *parser) object() *Object {
	o := NewObject()
	var pairs []string
	p.ws()
	if p.i < len(p.s) && p.s[p.i] == '}' {
		p.i++
		return o
	}
	for {
		if p.i >= len(p.s) || p.s[p.i] != '"' {
			p.fail("Expecting property name enclosed in double quotes")
		}
		p.i++
		key := p.str()
		p.ws()
		if p.i >= len(p.s) || p.s[p.i] != ':' {
			p.fail("Expecting ':' delimiter")
		}
		p.i++
		p.ws()
		v := p.value()
		o.Set(key, v)
		pairs = append(pairs, key)
		p.ws()
		if p.i < len(p.s) && p.s[p.i] == '}' {
			p.i++
			break
		}
		if p.i >= len(p.s) || p.s[p.i] != ',' {
			p.fail("Expecting ',' delimiter")
		}
		p.i++
		p.ws()
	}
	if p.unique {
		seen := map[string]bool{}
		for _, k := range pairs {
			if seen[k] {
				pyerr.Raise("ValueError", "duplicate JSON key: "+k)
			}
			seen[k] = true
		}
	}
	return o
}

func (p *parser) array() []any {
	out := []any{}
	p.ws()
	if p.i < len(p.s) && p.s[p.i] == ']' {
		p.i++
		return out
	}
	for {
		p.ws()
		out = append(out, p.value())
		p.ws()
		if p.i < len(p.s) && p.s[p.i] == ']' {
			p.i++
			return out
		}
		if p.i >= len(p.s) || p.s[p.i] != ',' {
			p.fail("Expecting ',' delimiter")
		}
		p.i++
	}
}
