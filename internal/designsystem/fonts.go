package designsystem

import (
	"math/big"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/abakuc/design-system/internal/pyerr"
	"github.com/abakuc/design-system/internal/pyjson"
)

func full(pattern string) *regexp.Regexp { return regexp.MustCompile(`^(?:` + pattern + `)$`) }

var (
	reCommit        = full(`[a-f0-9]{40}`)
	reUpstreamName  = full(`Katagami(?:Sans|Mono|Text)(?:-Italic)?\.[a-f0-9]{64}\.woff2`)
	reAssetName     = full(`Katagami(?:Sans|Mono|Text)(?:-Italic)?(?:-common|-extended)?\.[a-f0-9]{64}\.woff2`)
	reUnicodeRange  = full(`U\+[A-F0-9]+(?:-[A-F0-9]+)?(?:,U\+[A-F0-9]+(?:-[A-F0-9]+)?)*`)
	reAlias         = full(`var\(--([a-z-]+)\)`)
	reTokenName     = full(`[a-z][a-z0-9]*(?:-[a-z0-9]+)*`)
	reTokenRejected = regexp.MustCompile(`[;{}\n]|url\(|@`)
)

// fullmatch is re.fullmatch(pattern, value) is not None; value must be a str.
func fullmatch(re *regexp.Regexp, value any) bool { return re.MatchString(pyjson.Str(value)) }

func idx(v any, key string) any { return pyjson.Index(v, key) }

func ne(a, b any) bool { return !pyjson.Equal(a, b) }

func i64(n int) *big.Int { return big.NewInt(int64(n)) }

// VerifyFonts is design_system.verify_fonts: it checks the Katagami lock against the
// upstream lock, the retained bytes and the asset directory, and returns the lock.
func VerifyFonts(root string) any {
	p := filepath.Join(root, "typography/katagami")
	lock := readJSON(filepath.Join(p, "fonts.lock.json"))
	upstream := readJSON(filepath.Join(p, "upstream.lock.json"))
	if ne(idx(lock, "schema_version"), i64(1)) || ne(idx(lock, "license"), "OFL-1.1") {
		pyerr.Raise("ValueError", "unsupported font lock")
	}
	if !fullmatch(reCommit, idx(lock, "commit")) {
		pyerr.Raise("ValueError", "unpinned commit")
	}
	for _, key := range []string{"repository", "release", "commit", "license", "release_archive_sha256"} {
		if ne(idx(lock, key), idx(upstream, key)) {
			pyerr.Raise("ValueError", "upstream identity mismatch")
		}
	}
	if ne(Sha(readBytes(filepath.Join(p, "OFL.txt"))), idx(lock, "license_sha256")) {
		pyerr.Raise("ValueError", "license digest mismatch")
	}
	if ne(Sha(readBytes(filepath.Join(p, "upstream.css"))), idx(lock, "stylesheet_sha256")) {
		pyerr.Raise("ValueError", "stylesheet digest mismatch")
	}
	originals := map[string]any{}
	for _, f := range pyjson.Iter(idx(upstream, "assets")) {
		if !fullmatch(reUpstreamName, idx(f, "filename")) {
			pyerr.Raise("ValueError", "unsafe upstream path")
		}
		data := readBytes(filepath.Join(p, "upstream", idx(f, "filename").(string)))
		if ne(Sha(data), idx(f, "sha256")) || ne(i64(len(data)), idx(f, "bytes")) {
			pyerr.Raise("ValueError", "upstream digest mismatch")
		}
		key := pyjson.HashKey(idx(f, "source"))
		if _, ok := originals[key]; ok {
			pyerr.Raise("ValueError", "duplicate upstream source")
		}
		originals[key] = f
	}
	expected := map[string]bool{}
	seen := map[string]bool{}
	originDigest := Sha(readBytes(filepath.Join(p, "subset-origin.py")))
	for _, f := range pyjson.Iter(idx(lock, "assets")) {
		name := idx(f, "filename")
		if !fullmatch(reAssetName, name) {
			pyerr.Raise("ValueError", "unsafe asset path")
		}
		original, found := originals[pyjson.HashKey(idx(f, "source"))]
		if !found {
			pyerr.Raise("ValueError", "upstream metadata mismatch")
		}
		for _, k := range []string{"family", "style", "weight"} {
			if ne(idx(f, k), idx(original, k)) {
				pyerr.Raise("ValueError", "upstream metadata mismatch")
			}
		}
		weight := idx(f, "weight")
		top := int64(900)
		if pyjson.Equal(idx(f, "family"), "Katagami Mono") {
			top = 700
		}
		if ne(weight, []any{big.NewInt(100), big.NewInt(top)}) {
			pyerr.Raise("ValueError", "invalid weights")
		}
		if !fullmatch(reUnicodeRange, idx(f, "unicode_range")) {
			pyerr.Raise("ValueError", "invalid unicode range")
		}
		sha := idx(f, "sha256")
		if ne(pyjson.GetDefault(f, "source_sha256", sha), idx(original, "sha256")) {
			pyerr.Raise("ValueError", "source hash mismatch")
		}
		var partition any
		if t, ok := idx(f, "transformation").(*pyjson.Object); ok {
			if ne(idx(t, "script_sha256"), originDigest) {
				pyerr.Raise("ValueError", "transformation mismatch")
			}
			partition = idx(t, "partition")
			if !pyjson.Equal(partition, "common") && !pyjson.Equal(partition, "extended") {
				pyerr.Raise("ValueError", "unknown partition")
			}
		} else {
			partition = "whole"
			if ne(idx(f, "sha256"), idx(original, "sha256")) || ne(idx(f, "unicode_range"), idx(original, "unicode_range")) {
				pyerr.Raise("ValueError", "modified untransformed face")
			}
		}
		key := pyjson.HashKey(idx(f, "family")) + "\x00" + pyjson.HashKey(idx(f, "style")) + "\x00" + pyjson.HashKey(partition)
		nameStr := name.(string)
		if seen[key] || expected[nameStr] {
			pyerr.Raise("ValueError", "duplicate face")
		}
		seen[key] = true
		expected[nameStr] = true
		data := readBytes(filepath.Join(p, "assets", nameStr))
		if ne(Sha(data), idx(f, "sha256")) || !strings.Contains(nameStr, pyjson.Str(idx(f, "sha256"))) ||
			ne(i64(len(data)), idx(f, "bytes")) || len(data) < 4 || string(data[:4]) != "wOF2" {
			pyerr.Raise("ValueError", "font digest/size/signature mismatch")
		}
	}
	wanted := map[string]bool{}
	for _, family := range []string{"Katagami Sans", "Katagami Mono", "Katagami Text"} {
		for _, style := range []string{"normal", "italic"} {
			parts := []string{"whole"}
			if style == "normal" && family != "Katagami Text" {
				parts = []string{"common", "extended"}
			}
			for _, part := range parts {
				wanted[pyjson.HashKey(family)+"\x00"+pyjson.HashKey(style)+"\x00"+pyjson.HashKey(part)] = true
			}
		}
	}
	present := map[string]bool{}
	for _, n := range listNames(filepath.Join(p, "assets")) {
		present[n] = true
	}
	if !sameSet(seen, wanted) || !sameSet(present, expected) {
		pyerr.Raise("ValueError", "incomplete or unrecorded assets")
	}
	return lock
}

func sameSet(a, b map[string]bool) bool {
	if len(a) != len(b) {
		return false
	}
	for k := range a {
		if !b[k] {
			return false
		}
	}
	return true
}

// Resolve is design_system.resolve: follow var(--name) aliases to a value.
func Resolve(tokens any, name string, trail []string) string {
	for _, t := range trail {
		if t == name {
			pyerr.Raise("ValueError", "cyclic token alias")
		}
	}
	o, ok := tokens.(*pyjson.Object)
	if !ok {
		pyerr.Raisef("TypeError", "tokens must be a JSON object (got '%s')", pyjson.TypeName(tokens))
	}
	if !o.Has(name) {
		pyerr.Raise("ValueError", "unresolved token: "+name)
	}
	value, _ := o.Get(name)
	if m := reAlias.FindStringSubmatch(pyjson.Str(value)); m != nil {
		return Resolve(tokens, m[1], append(append([]string(nil), trail...), name))
	}
	return value.(string)
}

// pyStrip is str.strip() with Python's whitespace set.
func pyStrip(s string) string {
	return strings.TrimFunc(s, func(r rune) bool {
		switch {
		case r >= 0x09 && r <= 0x0d, r >= 0x1c && r <= 0x20, r == 0x85, r == 0xa0, r == 0x1680,
			r >= 0x2000 && r <= 0x200a, r == 0x2028, r == 0x2029, r == 0x202f, r == 0x205f, r == 0x3000:
			return true
		}
		return false
	})
}

var requiredTokens = []string{"font-interface", "font-heading", "font-documentation", "font-code", "font-terminal", "font-financial", "font-telemetry", "font-editorial"}

var tokenRoles = [][2]string{
	{"font-interface", "interface"}, {"font-heading", "interface"}, {"font-code", "machine"},
	{"font-terminal", "machine"}, {"font-financial", "machine"}, {"font-telemetry", "machine"},
	{"font-documentation", "documentation"},
}

var familyOf = map[string]string{"Katagami Sans": "sans", "Katagami Mono": "mono", "Katagami Text": "text"}

// TokenCSS is design_system.token_css: validate tokens/typography.json and render
// the :root custom properties.
func TokenCSS(root string) string {
	document := readJSON(filepath.Join(root, "tokens/typography.json"))
	if ne(idx(document, "schema_version"), i64(1)) {
		pyerr.Raise("ValueError", "unsupported tokens")
	}
	tokens := idx(document, "tokens")
	VerifyFonts(root)
	for _, name := range requiredTokens {
		Resolve(tokens, name, nil)
	}
	for _, nr := range tokenRoles {
		first := pyStrip(strings.Split(Resolve(tokens, nr[0], nil), ",")[0])
		first = strings.Trim(first, `"`)
		family := familyOf[first]
		_, accepted := Step("typography", map[string]string{"selected": "no", "role": "interface", "family": "sans", "pinned": "no"},
			"Select", map[string]string{"role": nr[1], "family": family, "pinned": "yes"})
		if family == "" {
			accepted = false
		}
		if !accepted {
			pyerr.Raise("ValueError", "unapproved semantic font role: "+nr[0])
		}
	}
	o := tokens.(*pyjson.Object)
	for _, name := range o.Keys {
		value, _ := o.Get(name)
		s, isStr := value.(string)
		if !reTokenName.MatchString(name) || !isStr || reTokenRejected.MatchString(s) {
			pyerr.Raise("ValueError", "invalid token")
		}
		Resolve(tokens, name, nil)
	}
	keys := append([]string(nil), o.Keys...)
	sort.Strings(keys)
	var b strings.Builder
	b.WriteString(":root {\n")
	for _, k := range keys {
		v, _ := o.Get(k)
		b.WriteString("  --" + k + ": " + v.(string) + ";\n")
	}
	b.WriteString("}\n")
	return b.String()
}

// FontCSS is design_system.font_css.
func FontCSS(lock any) string {
	var b strings.Builder
	b.WriteString("/* Generated from the verified Katagami lock. */\n")
	for _, f := range pyjson.Iter(idx(lock, "assets")) {
		var weights []string
		for _, w := range pyjson.Iter(idx(f, "weight")) {
			weights = append(weights, pyjson.PyStr(w))
		}
		b.WriteString(`@font-face{font-family:"` + pyjson.PyStr(idx(f, "family")) +
			`";src:url("./fonts/` + pyjson.PyStr(idx(f, "filename")) +
			`") format("woff2");font-style:` + pyjson.PyStr(idx(f, "style")) +
			`;font-weight:` + strings.Join(weights, " ") +
			`;font-display:swap;unicode-range:` + pyjson.PyStr(idx(f, "unicode_range")) + "}\n")
	}
	return b.String()
}

// Verify is design_system.verify: the fonts and both generated stylesheets.
func Verify(root string) any {
	lock := VerifyFonts(root)
	expected := [][2]string{{"typography/fonts.css", FontCSS(lock)}, {"typography/tokens.css", TokenCSS(root)}}
	for _, e := range expected {
		if readText(filepath.Join(root, e[0])) != e[1] {
			pyerr.Raise("ValueError", "stale generated CSS: "+e[0])
		}
	}
	return lock
}

// GenerateTokens is scripts/generate-tokens: rewrite typography/fonts.css from the
// verified lock, then typography/tokens.css from the tokens.
func GenerateTokens(root string) {
	lock := VerifyFonts(root)
	writeFile(filepath.Join(root, "typography/fonts.css"), []byte(FontCSS(lock)))
	writeFile(filepath.Join(root, "typography/tokens.css"), []byte(TokenCSS(root)))
}
