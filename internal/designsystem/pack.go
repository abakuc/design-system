package designsystem

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/abakuc/design-system/internal/archive"
	"github.com/abakuc/design-system/internal/pyerr"
	"github.com/abakuc/design-system/internal/pyjson"
)

// Pack is pack.py: build, then write the release ZIP, the npm tarball and their
// checksums into root/artifacts. It returns the checksums text pack.py prints.
func Pack(root string) string {
	Build(root, "")
	pkg := loadJSON(filepath.Join(root, "package.json"))
	version := pyjson.PyStr(idx(pkg, "version"))
	out := filepath.Join(root, "artifacts")
	if info, err := os.Stat(out); err != nil {
		mkdir(out, false)
	} else if !info.IsDir() {
		panic(pyerr.OS(syscall.EEXIST, out))
	}
	dist := filepath.Join(root, "dist")
	files := rglobFiles(dist)

	var entries []archive.ZipEntry
	for _, rel := range files {
		entries = append(entries, archive.ZipEntry{Name: rel, Data: readBytes(filepath.Join(dist, filepath.FromSlash(rel))), ExternalAttr: 0o100644 << 16})
	}
	zipName := "design-system-" + version + ".zip"
	writeFile(filepath.Join(out, "visuals-"+version+".zip"), archive.Zip(visualEntries(root)))
	writeFile(filepath.Join(out, zipName), archive.Zip(entries))

	// sorted(files + [package.json, README.md, LICENSE]) over absolute paths under root.
	members := []string{"package.json", "README.md", "LICENSE"}
	for _, rel := range files {
		members = append(members, "dist/"+rel)
	}
	sortPaths(members)
	var tarEntries []archive.TarEntry
	for _, rel := range members {
		data := readBytes(filepath.Join(root, filepath.FromSlash(rel)))
		if rel == "package.json" {
			trimmed := pyjson.NewObject()
			o, ok := pkg.(*pyjson.Object)
			if !ok {
				pyerr.Raisef("AttributeError", "'%s' object has no attribute 'items'", pyjson.TypeName(pkg))
			}
			for _, k := range o.Keys {
				if k == "scripts" || k == "devDependencies" || k == "engines" {
					continue
				}
				v, _ := o.Get(k)
				trimmed.Set(k, v)
			}
			data = []byte(pyjson.Dumps(trimmed, pyjson.Options{SortKeys: true, Indent: 2}) + "\n")
		}
		tarEntries = append(tarEntries, archive.TarEntry{Name: "package/" + rel, Data: data, Mode: 0o644})
	}
	tgzName := "abakuc-design-system-" + version + ".tgz"
	writeFile(filepath.Join(out, tgzName), archive.Gzip(archive.Tar(tarEntries)))

	names := listNames(out)
	sortPaths(names)
	var sums strings.Builder
	for _, name := range names {
		if suffix(name) == ".zip" || suffix(name) == ".tgz" {
			sums.WriteString(Sha(readBytes(filepath.Join(out, name))) + "  " + name + "\n")
		}
	}
	writeFile(filepath.Join(out, "checksums.sha256"), []byte(sums.String()))
	return readText(filepath.Join(out, "checksums.sha256"))
}

// suffix is PurePath.suffix.
func suffix(name string) string {
	i := strings.LastIndex(name, ".")
	if i <= 0 || i == len(name)-1 {
		return ""
	}
	return name[i:]
}

// CheckPackage is check-package.py: pack twice (as separate processes, through
// runPack), confirm identical archive bytes, then check both archives against dist
// and the npm metadata. It returns the JSON line check-package.py prints.
func CheckPackage(root string, runPack func() error) string {
	pack := func() {
		if err := runPack(); err != nil {
			var e *pyerr.Exception
			if errors.As(err, &e) {
				panic(e)
			}
			panic(&pyerr.Exception{Class: "OSError", Msg: err.Error()})
		}
	}
	pack()
	a := filepath.Join(root, "artifacts")
	snapshot := func() *pyjson.Object {
		o := pyjson.NewObject()
		for _, name := range listNames(a) {
			o.Set(name, Sha(readBytes(filepath.Join(a, name))))
		}
		return o
	}
	before := snapshot()
	pack()
	if !pyjson.Equal(before, snapshot()) {
		pyerr.Raise("ValueError", "archive bytes changed")
	}
	version := pyjson.PyStr(idx(loadJSON(filepath.Join(root, "package.json")), "version"))
	tgzPath := filepath.Join(a, "abakuc-design-system-"+version+".tgz")
	zipPath := filepath.Join(a, "design-system-"+version+".zip")
	tarFiles := readTgz(tgzPath)
	zipFiles := readZip(zipPath)
	visualFiles := readZip(filepath.Join(a, "visuals-"+version+".zip"))
	expected := visualEntries(root)
	if len(visualFiles) != len(expected) {
		pyerr.Raise("ValueError", "visual archive inventory mismatch")
	}
	for _, entry := range expected {
		if !bytes.Equal(visualFiles[entry.Name], entry.Data) {
			pyerr.Raise("ValueError", "visual archive mismatch: "+entry.Name)
		}
	}
	pj, ok := tarFiles["package/package.json"]
	if !ok {
		pyerr.Raise("KeyError", "\"filename 'package/package.json' not found\"")
	}
	pkg := pyjson.Loads(decodeUTF8(pj), false)
	for _, k := range []string{"scripts", "dependencies", "devDependencies"} {
		if truthy(pyjson.GetDefault(pkg, k, nil)) {
			pyerr.Raise("ValueError", "unexpected npm install behavior")
		}
	}
	dist := filepath.Join(root, "dist")
	for _, rel := range rglobFiles(dist) {
		data := readBytes(filepath.Join(dist, filepath.FromSlash(rel)))
		t, ok := tarFiles["package/dist/"+rel]
		if !ok {
			pyerr.Raise("KeyError", pyerr.Repr("filename "+pyerr.Repr("package/dist/"+rel)+" not found"))
		}
		if !bytes.Equal(t, data) {
			pyerr.Raise("ValueError", "archive mismatch: "+rel)
		}
		z, ok := zipFiles[rel]
		if !ok {
			pyerr.Raise("KeyError", pyerr.Repr("There is no item named "+pyerr.Repr(rel)+" in the archive"))
		}
		if !bytes.Equal(z, data) {
			pyerr.Raise("ValueError", "archive mismatch: "+rel)
		}
	}
	result := pyjson.NewObject()
	result.Set("status", "pass")
	result.Set("archives", before)
	result.Set("scope", "reproducible archives; identical asset bytes; no npm lifecycle hooks")
	return pyjson.Dumps(result, pyjson.Options{Indent: -1})
}

func truthy(v any) bool {
	switch t := v.(type) {
	case nil:
		return false
	case bool:
		return t
	case string:
		return t != ""
	case []any:
		return len(t) > 0
	case *pyjson.Object:
		return t.Len() > 0
	case float64:
		return t != 0
	}
	if pyjson.Equal(v, pyjson.Int(0)) {
		return false
	}
	return true
}

func readTgz(path string) map[string][]byte {
	f, err := os.Open(path)
	if err != nil {
		panic(osErr(err, path))
	}
	defer f.Close()
	gz, err := gzip.NewReader(f)
	if err != nil {
		pyerr.Raise("tarfile.ReadError", "file could not be opened successfully")
	}
	tr := tar.NewReader(gz)
	files := map[string][]byte{}
	for {
		h, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			pyerr.Raise("tarfile.ReadError", err.Error())
		}
		data, err := io.ReadAll(tr)
		if err != nil {
			pyerr.Raise("tarfile.ReadError", err.Error())
		}
		files[h.Name] = data
	}
	return files
}

func readZip(path string) map[string][]byte {
	r, err := zip.OpenReader(path)
	if err != nil {
		pyerr.Raise("zipfile.BadZipFile", "File is not a zip file")
	}
	defer r.Close()
	files := map[string][]byte{}
	for _, f := range r.File {
		rc, err := f.Open()
		if err != nil {
			pyerr.Raise("zipfile.BadZipFile", err.Error())
		}
		data, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			pyerr.Raise("zipfile.BadZipFile", "Bad CRC-32 for file "+pyerr.Repr(f.Name))
		}
		files[f.Name] = data
	}
	return files
}
