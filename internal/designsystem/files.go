package designsystem

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/abakuc/design-system/internal/pyerr"
	"github.com/abakuc/design-system/internal/pyjson"
)

// Module is the module path that marks the repository root.
const Module = "github.com/abakuc/design-system"

// Root is the repository root: the nearest directory at or above the working
// directory whose go.mod declares this module. The Python scripts derive it from
// their own location (Path(__file__).resolve().parents[1]); callers run both from
// the repository root.
func Root() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	if resolved, err := filepath.EvalSymlinks(dir); err == nil {
		dir = resolved
	}
	for {
		data, err := os.ReadFile(filepath.Join(dir, "go.mod"))
		if err == nil {
			for _, line := range strings.Split(string(data), "\n") {
				if strings.TrimSpace(line) == "module "+Module {
					return dir, nil
				}
			}
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", errors.New("design-system: run inside the abakuc/design-system checkout (no go.mod for " + Module + " above the working directory)")
		}
		dir = parent
	}
}

// Sha is design_system.sha: the lowercase hex SHA-256.
func Sha(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func readBytes(path string) []byte { return pyerr.ReadBytes(path) }

// decodeUTF8 is bytes.decode('utf-8') in strict mode.
func decodeUTF8(data []byte) string {
	for i := 0; i < len(data); {
		r, size := utf8.DecodeRune(data[i:])
		if r == utf8.RuneError && size <= 1 {
			pyerr.Raisef("UnicodeDecodeError", "'utf-8' codec can't decode byte 0x%02x in position %d: invalid start byte", data[i], i)
		}
		i += size
	}
	return string(data)
}

// readText is Path.read_text(): strict UTF-8 with universal newlines.
func readText(path string) string {
	s := decodeUTF8(readBytes(path))
	s = strings.ReplaceAll(s, "\r\n", "\n")
	return strings.ReplaceAll(s, "\r", "\n")
}

// readJSON is design_system.read_json: duplicate keys raise ValueError.
func readJSON(path string) any { return pyjson.Loads(readText(path), true) }

// loadJSON is json.loads(path.read_text()).
func loadJSON(path string) any { return pyjson.Loads(readText(path), false) }

// writeFile writes like Python's open(path, 'wb'/'w'): created 0666 & ~umask,
// truncated (keeping its mode) when it exists.
func writeFile(path string, data []byte) {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o666)
	if err != nil {
		panic(osErr(err, path))
	}
	defer f.Close()
	if _, err := f.Write(data); err != nil {
		panic(osErr(err, path))
	}
	if err := f.Close(); err != nil {
		panic(osErr(err, path))
	}
}

func osErr(err error, path string) *pyerr.Exception {
	var pe *fs.PathError
	if errors.As(err, &pe) {
		return pyerr.OS(pe.Err, path)
	}
	return pyerr.OS(err, path)
}

// copyFile is shutil.copyfile(src, dst).
func copyFile(src, dst string) {
	data := readBytes(src)
	writeFile(dst, data)
}

// copyTree is shutil.copytree(src, dst): directories and files keep their modes.
func copyTree(src, dst string) {
	info, err := os.Stat(src)
	if err != nil {
		panic(osErr(err, src))
	}
	entries, err := os.ReadDir(src)
	if err != nil {
		panic(osErr(err, src))
	}
	if err := os.Mkdir(dst, 0o777); err != nil {
		panic(osErr(err, dst))
	}
	for _, e := range entries {
		s, d := filepath.Join(src, e.Name()), filepath.Join(dst, e.Name())
		if e.IsDir() {
			copyTree(s, d)
			continue
		}
		fi, err := os.Stat(s)
		if err != nil {
			panic(osErr(err, s))
		}
		copyFile(s, d)
		if err := os.Chmod(d, fi.Mode().Perm()); err != nil {
			panic(osErr(err, d))
		}
	}
	if err := os.Chmod(dst, info.Mode().Perm()); err != nil {
		panic(osErr(err, dst))
	}
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func rmtree(path string) {
	if err := os.RemoveAll(path); err != nil {
		panic(osErr(err, path))
	}
}

func mkdir(path string, parents bool) {
	if parents {
		if err := os.MkdirAll(filepath.Dir(path), 0o777); err != nil {
			panic(osErr(err, path))
		}
	}
	if err := os.Mkdir(path, 0o777); err != nil {
		panic(osErr(err, path))
	}
}

// rglobFiles is sorted(p for p in root.rglob('*') if p.is_file()) as paths relative
// to root with '/' separators, ordered like pathlib (component by component).
func rglobFiles(root string) []string {
	var files []string
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if path == root {
			return nil
		}
		info, err := os.Stat(path)
		if err == nil && info.Mode().IsRegular() {
			rel, _ := filepath.Rel(root, path)
			files = append(files, filepath.ToSlash(rel))
		}
		return nil
	})
	if err != nil {
		panic(osErr(err, root))
	}
	sortPaths(files)
	return files
}

// sortPaths orders '/'-separated paths as pathlib.PurePosixPath comparison does.
func sortPaths(paths []string) {
	sort.SliceStable(paths, func(i, j int) bool { return pathLess(paths[i], paths[j]) })
}

func pathLess(a, b string) bool {
	pa, pb := strings.Split(a, "/"), strings.Split(b, "/")
	for k := 0; k < len(pa) && k < len(pb); k++ {
		if pa[k] != pb[k] {
			return pa[k] < pb[k]
		}
	}
	return len(pa) < len(pb)
}

// listNames is [p.name for p in dir.iterdir()] in directory order.
func listNames(dir string) []string {
	f, err := os.Open(dir)
	if err != nil {
		panic(osErr(err, dir))
	}
	defer f.Close()
	names, err := f.Readdirnames(-1)
	if err != nil {
		panic(osErr(err, dir))
	}
	return names
}
