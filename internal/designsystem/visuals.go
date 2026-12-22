package designsystem

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/abakuc/design-system/internal/archive"
	"github.com/abakuc/design-system/internal/pyerr"
)

// Publish only reviewed inventory entries, never a source directory or design boards.
const visualDir = "components/src/visuals"

func visualEntries(root string) []archive.ZipEntry {
	src := filepath.Join(root, visualDir)
	raw := readBytes(filepath.Join(src, "index.json"))
	var inventory struct {
		Schema int
		Source string
		Assets []struct {
			ID, Group, Label, File, SHA256 string
			Width, Height                  int
		}
	}
	if json.Unmarshal(raw, &inventory) != nil || inventory.Schema != 1 || inventory.Source == "" || len(inventory.Assets) == 0 {
		pyerr.Raise("ValueError", "invalid visual inventory")
	}
	entries := []archive.ZipEntry{{Name: "visuals/index.json", Data: raw, ExternalAttr: 0o100644 << 16}}
	valid := full("[a-z0-9]+(-[a-z0-9]+)*")
	seen := map[string]bool{}
	for _, asset := range inventory.Assets {
		if !valid.MatchString(asset.ID) || seen[asset.ID] || (asset.File != asset.ID+".svg" && asset.File != asset.ID+".webp") || asset.Group == "" || asset.Label == "" || asset.Width <= 0 || asset.Height <= 0 {
			pyerr.Raise("ValueError", "invalid visual asset")
		}
		seen[asset.ID] = true
		path := filepath.Join(src, asset.File)
		info, err := os.Lstat(path)
		if err != nil || !info.Mode().IsRegular() || info.Size() == 0 {
			pyerr.Raise("ValueError", "missing visual asset "+asset.ID)
		}
		data := readBytes(path)
		if Sha(data) != asset.SHA256 {
			pyerr.Raise("ValueError", "visual digest mismatch "+asset.ID)
		}
		entries = append(entries, archive.ZipEntry{Name: "visuals/" + asset.File, Data: data, ExternalAttr: 0o100644 << 16})
	}
	return entries
}
