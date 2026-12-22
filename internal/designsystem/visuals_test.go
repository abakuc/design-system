package designsystem

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestVisualInventory(t *testing.T) {
	root := copyRoot(t)
	dir := filepath.Join(root, visualDir)
	index := filepath.Join(dir, "index.json")
	original := readText(index)
	stamp := func(file, body string) {
		t.Helper()
		if err := os.WriteFile(file, []byte(body), 0644); err != nil {
			t.Fatal(err)
		}
	}
	stamp(filepath.Join(dir, "private.svg"), "not listed")
	for _, entry := range visualEntries(root) {
		if entry.Name == "visuals/private.svg" {
			t.Fatal("published unlisted asset")
		}
	}
	for _, pair := range [][2]string{{"mark-small.webp", "../mark-small.webp"}, {"mark-small", "mark"}} {
		stamp(index, strings.ReplaceAll(original, pair[0], pair[1]))
		expectClass(t, raises(func() { visualEntries(root) }), "ValueError", "visual")
	}
	stamp(index, original)
	stamp(filepath.Join(dir, "mark-small.webp"), "altered")
	expectClass(t, raises(func() { visualEntries(root) }), "ValueError", "digest mismatch")
}
