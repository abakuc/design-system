package main

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"math/big"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/abakuc/design-system/internal/pyjson"
)

// mutation is one seeded change to a case tree, applied before either run.
//
//	write      path, text | b64           replace the file (created with 0644)
//	append     path, text                 append to the file
//	replace    path, old, new             replace exactly one occurrence
//	delete     path                       remove a file or directory tree
//	mkdir      path                       create a directory
//	copy       path, from                 copy a file
//	json_set   path, pointer, raw         set a value (raw JSON, numbers kept as
//	                                      written) and rewrite with indent=2 when
//	                                      the file was indented, compact otherwise
//	json_del   path, pointer              delete a key or list item
//	seeded     path, kind, size, seed     generated content (see generate)
//	crlf       path                       convert LF line ends to CRLF
//	cr         path                       convert LF line ends to CR
//	proof      path, status               write a proof result whose digests are
//	                                      those of this tree's checker, lock and specs
type mutation struct {
	Op      string `json:"op"`
	Path    string `json:"path"`
	Text    string `json:"text,omitempty"`
	B64     string `json:"b64,omitempty"`
	Old     string `json:"old,omitempty"`
	New     string `json:"new,omitempty"`
	From    string `json:"from,omitempty"`
	Pointer []any  `json:"pointer,omitempty"`
	Raw     string `json:"raw,omitempty"`
	Kind    string `json:"kind,omitempty"`
	Size    int    `json:"size,omitempty"`
	Seed    uint64 `json:"seed,omitempty"`
	Status  string `json:"status,omitempty"`
}

func apply(m mutation, root string) error {
	p := filepath.Join(root, filepath.FromSlash(m.Path))
	switch m.Op {
	case "write":
		data := []byte(m.Text)
		if m.B64 != "" {
			var err error
			if data, err = base64.StdEncoding.DecodeString(m.B64); err != nil {
				return err
			}
		}
		os.MkdirAll(filepath.Dir(p), 0o755)
		return os.WriteFile(p, data, 0o644)
	case "append":
		f, err := os.OpenFile(p, os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0o644)
		if err != nil {
			return err
		}
		defer f.Close()
		_, err = f.WriteString(m.Text)
		return err
	case "replace":
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		if n := bytes.Count(b, []byte(m.Old)); n != 1 {
			return fmt.Errorf("%q occurs %d times", m.Old, n)
		}
		return os.WriteFile(p, bytes.Replace(b, []byte(m.Old), []byte(m.New), 1), 0o644)
	case "delete":
		return os.RemoveAll(p)
	case "mkdir":
		return os.MkdirAll(p, 0o755)
	case "copy":
		b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(m.From)))
		if err != nil {
			return err
		}
		return os.WriteFile(p, b, 0o644)
	case "json_set", "json_del":
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		doc := pyjson.Loads(string(b), false)
		var value any
		if m.Op == "json_set" {
			value = pyjson.Loads(m.Raw, false)
		}
		if doc, err = setPointer(doc, m.Pointer, value, m.Op == "json_del"); err != nil {
			return err
		}
		indent := -1
		if bytes.Contains(b, []byte("\n  ")) {
			indent = 2
		}
		out := pyjson.Dumps(doc, pyjson.Options{Indent: indent})
		if bytes.HasSuffix(b, []byte("\n")) {
			out += "\n"
		}
		return os.WriteFile(p, []byte(out), 0o644)
	case "seeded":
		return os.WriteFile(p, generate(m.Kind, m.Size, m.Seed), 0o644)
	case "cr":
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(p, bytes.ReplaceAll(b, []byte("\n"), []byte("\r")), 0o644)
	case "crlf":
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(p, bytes.ReplaceAll(b, []byte("\n"), []byte("\r\n")), 0o644)
	case "proof":
		digest := func(rel string) string {
			b, err := os.ReadFile(filepath.Join(root, rel))
			if err != nil {
				return "missing"
			}
			return "sha256:" + sum(b)
		}
		models := pyjson.NewObject()
		for _, model := range []string{"typography", "design-system"} {
			e := pyjson.NewObject()
			e.Set("rows", big.NewInt(1))
			e.Set("source_sha256", digest("specs/"+model+".allium"))
			e.Set("initial_sha256", digest("specs/"+model+".initial.json"))
			models.Set(model, e)
		}
		doc := pyjson.NewObject()
		doc.Set("status", m.Status)
		doc.Set("scope", "finite models only")
		doc.Set("models", models)
		doc.Set("checker_sha256", digest("proofs/check.py"))
		doc.Set("dependencies_sha256", digest("proofs/dependencies.lock.json"))
		os.MkdirAll(filepath.Dir(p), 0o755)
		return os.WriteFile(p, []byte(pyjson.Dumps(doc, pyjson.Options{Indent: 2})+"\n"), 0o644)
	}
	return fmt.Errorf("unknown mutation")
}

func setPointer(doc any, pointer []any, value any, del bool) (any, error) {
	if len(pointer) == 0 {
		return value, nil
	}
	parent := doc
	for _, k := range pointer[:len(pointer)-1] {
		switch key := k.(type) {
		case string:
			o, ok := parent.(*pyjson.Object)
			if !ok {
				return nil, fmt.Errorf("not an object at %v", k)
			}
			parent, _ = o.Get(key)
		case float64:
			l, ok := parent.([]any)
			if !ok || int(key) >= len(l) {
				return nil, fmt.Errorf("no item %v", k)
			}
			parent = l[int(key)]
		}
	}
	switch key := pointer[len(pointer)-1].(type) {
	case string:
		o, ok := parent.(*pyjson.Object)
		if !ok {
			return nil, fmt.Errorf("not an object at %v", key)
		}
		if del {
			o.Delete(key)
		} else {
			o.Set(key, value)
		}
	case float64:
		l, ok := parent.([]any)
		if !ok || int(key) >= len(l) {
			return nil, fmt.Errorf("no item %v", key)
		}
		if del {
			return nil, fmt.Errorf("deleting list items is not supported")
		}
		l[int(key)] = value
	}
	return doc, nil
}

// generate returns deterministic content: "text" (CSS-like words, with repeats),
// "binary" (uniform random bytes) or "mixed" (alternating runs of both).
func generate(kind string, size int, seed uint64) []byte {
	r := rand.New(rand.NewPCG(seed, seed^0x5851f42d4c957f2d))
	words := strings.Fields(".a{color:red} font-family: \"Katagami Sans\" var(--font-mono) @media (min-width:40rem) { } ; -- 0 1 2 3 x y z é → 中文 \t\n")
	var out []byte
	for len(out) < size {
		k := kind
		if kind == "mixed" {
			k = []string{"text", "binary"}[r.IntN(2)]
		}
		if k == "binary" {
			for i := 0; i < 1+r.IntN(3000); i++ {
				out = append(out, byte(r.Uint32()))
			}
			continue
		}
		for i := 0; i < 1+r.IntN(400); i++ {
			out = append(out, words[r.IntN(len(words))]...)
			out = append(out, " \n"[r.IntN(2)])
		}
		if len(out) > 600 && r.IntN(3) == 0 {
			s := r.IntN(len(out) - 300)
			out = append(out, out[s:s+3+r.IntN(290)]...)
		}
	}
	out = out[:size]
	if kind == "text" {
		for len(out) > 0 && !utf8.Valid(out) {
			out = out[:len(out)-1]
		}
	}
	return out
}
