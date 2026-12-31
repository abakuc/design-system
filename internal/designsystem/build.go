package designsystem

import (
	"math/big"
	"path/filepath"
	"sort"
	"strings"

	"github.com/abakuc/design-system/internal/archive"
	"github.com/abakuc/design-system/internal/pyjson"
)

// Build is build.build(root, output): it verifies the sources and writes the
// distributable tree (output, or root/dist when empty). It returns the manifest as
// build.py's __main__ prints it, whose files include manifest.json itself.
func Build(root, output string) *pyjson.Object {
	lock := Verify(root)
	pkg := readJSON(filepath.Join(root, "package.json"))
	out := output
	if out == "" {
		out = filepath.Join(root, "dist")
	}
	if exists(out) {
		rmtree(out)
	}
	mkdir(filepath.Join(out, "fonts"), true)
	mkdir(filepath.Join(out, "licences"), false)
	typography := filepath.Join(root, "typography")
	var combined strings.Builder
	for _, name := range []string{"fonts.css", "tokens.css", "fallbacks.css", "utilities.css"} {
		combined.WriteString(readText(filepath.Join(typography, name)))
	}
	for _, name := range []string{"abakuc.css", "typography.css"} {
		writeFile(filepath.Join(out, name), []byte(combined.String()))
	}
	copyFile(filepath.Join(typography, "tokens.css"), filepath.Join(out, "tokens.css"))
	copyFile(filepath.Join(root, "tokens/typography.json"), filepath.Join(out, "tokens.json"))
	for _, f := range pyjson.Iter(idx(lock, "assets")) {
		name := idx(f, "filename").(string)
		copyFile(filepath.Join(typography, "katagami/assets", name), filepath.Join(out, "fonts", name))
	}
	copyFile(filepath.Join(typography, "katagami/OFL.txt"), filepath.Join(out, "licences/OFL.txt"))
	copyFile(filepath.Join(root, "LICENSE"), filepath.Join(out, "licences/ABAKUC.txt"))
	copyFile(filepath.Join(typography, "katagami/fonts.lock.json"), filepath.Join(out, "fonts.lock.json"))
	for _, rel := range []string{"src/Abakuc/Grid.elm", "src/bindings.json", "src/access.css", "src/code-block.html", "src/code-block.css", "src/code-block.js", "src/code-run.mjs", "src/code-run.css", "src/sphere.html", "src/sphere.css", "src/media.css", "src/ui.js", "src/grid.css", "src/surface.css", "LICENSE", "SHA256SUMS"} {
		dest := filepath.Join(out, "components", rel)
		if !exists(filepath.Dir(dest)) {
			mkdir(filepath.Dir(dest), true)
		}
		copyFile(filepath.Join(root, "components", rel), dest)
	}

	entries := visualEntries(root)
	mkdir(filepath.Join(out, visualDir), true)
	writeFile(filepath.Join(out, visualDir, "index.json"), entries[0].Data)
	files := pyjson.NewObject()
	for _, rel := range rglobFiles(out) {
		files.Set(rel, Sha(readBytes(filepath.Join(out, filepath.FromSlash(rel)))))
	}
	manifest := pyjson.NewObject()
	manifest.Set("schema_version", big.NewInt(1))
	manifest.Set("name", idx(pkg, "name"))
	manifest.Set("version", idx(pkg, "version"))
	manifest.Set("font_release", idx(lock, "release"))
	manifest.Set("font_commit", idx(lock, "commit"))
	manifest.Set("files", files)
	manifestPath := filepath.Join(out, "manifest.json")
	writeFile(manifestPath, []byte(pyjson.Dumps(manifest, pyjson.Options{SortKeys: true, Indent: 2})+"\n"))
	files.Set("manifest.json", Sha(readBytes(manifestPath)))
	names := append([]string(nil), files.Keys...)
	sort.Strings(names)
	var sums strings.Builder
	for _, name := range names {
		digest, _ := files.Get(name)
		sums.WriteString(digest.(string) + "  " + name + "\n")
	}
	writeFile(filepath.Join(out, "checksums.sha256"), []byte(sums.String()))
	return manifest
}

// BuildPreview is build-preview.py: build, then export preview-dist with the
// specimen and the Pages headers.
func BuildPreview(root string) {
	Build(root, "")
	out := filepath.Join(root, "preview-dist")
	if exists(out) {
		rmtree(out)
	}
	mkdir(out, false)
	copyTree(filepath.Join(root, "dist"), filepath.Join(out, "assets"))
	entries := visualEntries(root)
	for _, entry := range entries {
		writeFile(filepath.Join(out, "assets/components/src", entry.Name), entry.Data)
	}
	writeFile(filepath.Join(out, "visuals.zip"), archive.Zip(entries))
	for _, ext := range []string{"html", "css", "js"} {
		copyFile(filepath.Join(root, "specimens/typography", "index."+ext), filepath.Join(out, "index."+ext))
	}
	copyFile(filepath.Join(root, "specimens/components/access.html"), filepath.Join(out, "access.html"))
	for _, name := range []string{"signal.webm", "visuals.js"} {
		copyFile(filepath.Join(root, "specimens/media", name), filepath.Join(out, name))
	}
	headers := "/*\n  Content-Security-Policy: default-src 'none'; script-src 'self'; style-src 'self'; font-src 'self'; connect-src 'self'; img-src 'self'; media-src 'self'; base-uri 'none'; frame-ancestors 'none'\n  X-Content-Type-Options: nosniff\n  Referrer-Policy: no-referrer\n"
	headers += "/assets/fonts/*\n  Cache-Control: public, max-age=31536000, immutable\n"
	for _, route := range []string{"/", "/index.html", "/access.html", "/index.css", "/index.js", "/catalogue.js", "/visuals.zip", "/signal.webm", "/visuals.js", "/assets/components/*", "/assets/*.css", "/assets/*.json", "/assets/checksums.sha256"} {
		headers += route + "\n  Cache-Control: public, no-transform, max-age=0, must-revalidate\n"
	}
	writeFile(filepath.Join(out, "_headers"), []byte(headers))
}
