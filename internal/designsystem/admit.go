package designsystem

import (
	"path/filepath"
	"regexp"

	"github.com/abakuc/design-system/internal/proofgate"
	"github.com/abakuc/design-system/internal/pyerr"
	"github.com/abakuc/design-system/internal/pyjson"
)

var reManifestDigest = regexp.MustCompile(`^[a-f0-9]{64}$`)

// AdmitMessage is what admit-release.py prints on admission.
const AdmitMessage = "Exact candidate admitted under workflow-dispatch review; not independent visual or production approval"

// AdmitDenied is admit-release.py's SystemExit message.
const AdmitDenied = "Release denied: stale version/manifest or missing exact checked proof"

// AdmitRelease is admit-release.py after argument parsing: the release is admitted
// only when the tag names the package version, the reviewed digest is the exact
// dist/manifest.json and the proof result is a checked run of this checker, lock
// and both models (the checker is cmd/proof-check: checker_sha256 is the digest
// of every source file it is built from, proofgate.CheckerDigest; proofs/check.py
// recorded the digest of itself). proofPath is used as given (relative to the working directory).
func AdmitRelease(root, reviewedManifest, tag, proofPath string) {
	pkg := loadJSON(filepath.Join(root, "package.json"))
	proofText := decodeUTF8(readBytes(proofPath))
	proof := pyjson.Loads(translateNewlines(proofText), false)

	version := idx(pkg, "version")
	vs, ok := version.(string)
	if !ok {
		pyerr.Raisef("TypeError", "can only concatenate str (not \"%s\") to str", pyjson.TypeName(version))
	}
	current := tag == "v"+vs && reManifestDigest.MatchString(reviewedManifest)
	reviewed := Sha(readBytes(filepath.Join(root, "dist/manifest.json"))) == reviewedManifest
	get := func(v any, key string) any { return pyjson.GetDefault(v, key, nil) }
	digest := func(rel string) string { return "sha256:" + Sha(readBytes(filepath.Join(root, rel))) }
	verified := pyjson.Equal(get(proof, "status"), "checked") &&
		pyjson.Equal(get(proof, "checker_sha256"), proofgate.CheckerDigest(root)) &&
		pyjson.Equal(get(proof, "dependencies_sha256"), digest("proofs/dependencies.lock.json"))
	for _, model := range []string{"typography", "design-system"} {
		evidence := pyjson.GetDefault(pyjson.GetDefault(proof, "models", pyjson.NewObject()), model, pyjson.NewObject())
		verified = verified &&
			pyjson.Equal(get(evidence, "source_sha256"), digest("specs/"+model+".allium")) &&
			pyjson.Equal(get(evidence, "initial_sha256"), digest("specs/"+model+".initial.json"))
	}
	flag := func(b bool) string {
		if b {
			return "yes"
		}
		return "no"
	}
	_, accepted := Step("design-system", map[string]string{"stage": "candidate", "current": "no", "verified": "no", "reviewed": "no"},
		"Admit", map[string]string{"current": flag(current), "verified": flag(verified), "reviewed": flag(reviewed)})
	if !accepted {
		pyerr.SystemExit(AdmitDenied)
	}
}

func translateNewlines(s string) string {
	out := make([]byte, 0, len(s))
	for i := 0; i < len(s); i++ {
		if s[i] == '\r' {
			out = append(out, '\n')
			if i+1 < len(s) && s[i+1] == '\n' {
				i++
			}
			continue
		}
		out = append(out, s[i])
	}
	return string(out)
}
