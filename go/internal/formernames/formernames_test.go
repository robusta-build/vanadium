package formernames

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

type place struct{ path, reason string }

type formerName struct {
	name    string
	pattern *regexp.Regexp
	places  []place
	// inBinary searches the bytes of go/bin/; nil searches their file names only.
	inBinary *regexp.Regexp
}

const self = "go/internal/formernames/formernames_test.go"

var (
	selfPlace      = place{self, "the patterns of this search"}
	auditJournal   = place{"go/internal/audit/audit_test.go", "a journal line written under rbc: is never rewritten"}
	hookLetThrough = place{"go/internal/hook/rename_test.go", "an rbc: type is let through by every guard"}
	bulkerCorpus   = []place{
		{"go/internal/bulker/testdata/corpus/better-bulkman/better-bulkman.design.md", "fixture copied from a document written before the rename"},
		{"go/internal/bulker/testdata/corpus/better-bulkman/better-bulkman.story.md", "fixture copied from a document written before the rename"},
		{"go/internal/bulker/testdata/corpus/design-pipeline-epic/roadmap-skill.design.md", "fixture copied from a document written before the rename"},
		{"go/internal/bulker/testdata/corpus/entry-key/entry-key.story.md", "fixture copied from a document written before the rename"},
		{"go/internal/bulker/testdata/resolve/in/design-pipeline-epic/roadmap-skill.design.md", "fixture copied from a document written before the rename"},
		{"go/internal/bulker/testdata/resolve/out/design-pipeline-epic/roadmap-skill.design.md", "fixture copied from a document written before the rename"},
	}
)

// featuresPath is a relative path into features/: a former name inside it names a file that keeps it.
var featuresPath = regexp.MustCompile("(\\.\\./)*features/[^\\s)\\]>'\"`,;|]*")

var formerNames = []formerName{
	{"RB Compound", regexp.MustCompile(`RB Compound`), []place{selfPlace}, nil},
	{"Compound", regexp.MustCompile(`Compound`), append([]place{selfPlace}, bulkerCorpus...), nil},
	{"compound-routine", regexp.MustCompile(`compound-routine`), []place{selfPlace}, nil},
	{"rbc:", regexp.MustCompile(`rbc:[a-z]`), []place{selfPlace, auditJournal, hookLetThrough}, nil},
	{"rbc", regexp.MustCompile(`\brbc\b`), append([]place{selfPlace, auditJournal, hookLetThrough}, formerExecutable...), nil},
	{"rb-compound", regexp.MustCompile(`rb-compound`), append([]place{selfPlace, hookLetThrough}, formerRepository...), nil},
	{"RBC", regexp.MustCompile(`\bRBC\b`), append([]place{selfPlace}, formerLicensePrefix...), regexp.MustCompile(`RBC`)},
}

// formerLicensePrefix are the places that check, test or explain the former license prefix, still accepted.
var formerLicensePrefix = []place{
	{"go/internal/hook/license.go", "the accepted prefixes and the prefix reason"},
	{"go/internal/hook/license_test.go", "license numbers issued with the former prefix"},
	{"go/internal/hook/hook_test.go", "a license number issued with the former prefix blocks the draw"},
	{"go/internal/hook/testdata/cases.json", "license numbers issued with the former prefix"},
	{"go/internal/hook/testdata/golden/lic-refused-prefix.json", "the prefix reason"},
	{".claude-plugin/plugin.json", "the license_number option says a former-prefix number stays valid"},
	{"README.md", "the License section says a former-prefix number stays valid, and quotes the reason of older versions"},
	{"vanadium.archi.md", "the license number accepts the former prefix"},
	{"go/bin/vanadium-darwin-amd64", "compiles the accepted prefixes and the prefix reason"},
	{"go/bin/vanadium-darwin-arm64", "compiles the accepted prefixes and the prefix reason"},
	{"go/bin/vanadium-linux-amd64", "compiles the accepted prefixes and the prefix reason"},
	{"go/bin/vanadium-windows-amd64.exe", "compiles the accepted prefixes and the prefix reason"},
	{"go/bin/vanadium-windows-arm64.exe", "compiles the accepted prefixes and the prefix reason"},
}

// formerExecutable are the places that read or explain the former executable name, its project file and its version key.
var formerExecutable = []place{
	{"go/internal/version/version.go", "FormerKey, the former version key, read and never written"},
	{"go/internal/version/version_test.go", "asserts FormerKey"},
	{"go/internal/config/config.go", "FormerFile, the former project file, named and never read"},
	{"go/internal/config/config_test.go", "a former project file is never read, and its version key is valid"},
	{"go/internal/frontmatter/frontmatter.go", "the legacy name of the version key"},
	{"go/internal/frontmatter/migrate_test.go", "a block carrying the former version key is read, then rewritten with the version key"},
	{"go/internal/bulker/yamlform.go", "the root and entry reads of the former version key of a 0.2 bulk"},
	{"go/internal/bulker/yaml_test.go", "a 0.2 bulk and a source carrying the former version key"},
	{"go/internal/hook/levels.go", "the welcome message names the former plugin name"},
	{"go/internal/hook/audit_test.go", "a call to the former program name is not journaled"},
	{"go/cmd/vanadium/config_test.go", "config check and config init name a former project file"},
	{".claude-plugin/marketplace.json", "the renames entry of the marketplace"},
	{"go/internal/bulker/BULK-FORMAT.md", "explains the former version key of a 0.2 bulk"},
	{"skills/routine/references/frontmatter.md", "explains the former name of the version key"},
	{"skills/routine/references/ubiquitous-language.md", "explains the former version key and the renames entry of the marketplace"},
	{"docs/optimization/history.md", "the measures read the former names of transcripts"},
	{"docs/optimization/method.md", "the measures read the former prefixes of transcripts"},
	{"docs/optimization/measure.py", "strips the former prefixes of transcripts"},
}

// formerRepository are the places that keep the former repository name.
var formerRepository = []place{
	{"rooftop.yaml", "the project name keys the skyscraper registry and moves with the repository rename of rename-release"},
	{"docs/optimization/method.md", "the measures read the former prefixes of transcripts"},
	{"docs/optimization/measure.py", "strips the former prefixes of transcripts"},
}

func repositoryRoot(t *testing.T) string {
	t.Helper()
	out, err := exec.Command("git", "rev-parse", "--show-toplevel").Output()
	if err != nil {
		t.Skipf("git: %v", err)
	}
	return strings.TrimSpace(string(out))
}

func trackedPaths(t *testing.T, root string) []string {
	t.Helper()
	cmd := exec.Command("git", "ls-files", "-z")
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("git ls-files: %v", err)
	}
	var paths []string
	for _, p := range strings.Split(string(out), "\x00") {
		if p != "" && !strings.HasPrefix(p, "features/") {
			paths = append(paths, p)
		}
	}
	return paths
}

func placed(f formerName, path string) bool {
	for _, p := range f.places {
		if p.path == path {
			return true
		}
	}
	return false
}

// binaries are searched by file name, and by their bytes only for a name with an inBinary pattern: Go packs string data without separators, so a word boundary never holds there.
const binaries = "go/bin/"

// firstHit is the first line of content naming f outside a path into features/, or "file name" when the path itself names it.
func firstHit(f formerName, path string, content []byte) (string, bool) {
	if f.pattern.MatchString(featuresPath.ReplaceAllString(path, "")) {
		return "file name", true
	}
	if strings.HasPrefix(path, binaries) {
		if f.inBinary == nil {
			return "", false
		}
		if loc := f.inBinary.FindIndex(content); loc != nil {
			return excerpt(content, loc[0]), true
		}
		return "", false
	}
	for _, line := range bytes.Split(content, []byte("\n")) {
		kept := featuresPath.ReplaceAll(line, nil)
		if loc := f.pattern.FindIndex(kept); loc != nil {
			return excerpt(kept, loc[0]), true
		}
	}
	return "", false
}

// excerpt keeps a line readable: a line of a binary is cut to 120 bytes around the match.
func excerpt(line []byte, at int) string {
	const width = 120
	if len(line) > width {
		start := max(0, min(at-width/4, len(line)-width))
		line = line[start : start+width]
	}
	return strings.TrimSpace(strings.ToValidUTF8(string(line), "?"))
}

func TestFormerNamesStayInTheirPlaces(t *testing.T) {
	root := repositoryRoot(t)
	var hits []string
	for _, path := range trackedPaths(t, root) {
		content, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(path)))
		if err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		for _, f := range formerNames {
			if placed(f, path) {
				continue
			}
			if line, ok := firstHit(f, path, content); ok {
				hits = append(hits, fmt.Sprintf("%s: %s: %s", path, f.name, line))
			}
		}
	}
	if len(hits) > 0 {
		t.Fatalf("former names outside their places:\n%s", strings.Join(hits, "\n"))
	}
}

func TestEveryPlaceIsATrackedFileWithAReason(t *testing.T) {
	root := repositoryRoot(t)
	tracked := map[string]bool{}
	for _, p := range trackedPaths(t, root) {
		tracked[p] = true
	}
	for _, f := range formerNames {
		for _, p := range f.places {
			if !tracked[p.path] || p.reason == "" || strings.ContainsAny(p.path, "*?[") || strings.HasSuffix(p.path, "/") {
				t.Errorf("%s: place %q is not a tracked file with a reason", f.name, p.path)
			}
		}
	}
}

func TestAPathIntoFeaturesPasses(t *testing.T) {
	f := formerNames[2]
	if _, ok := firstHit(f, "docs/x.md", []byte("see [d](../features/e/s/compound-routine.md) and features/compound-routine/a.md")); ok {
		t.Error("a path into features/ was reported")
	}
	if line, ok := firstHit(f, "docs/x.md", []byte("ok\nload compound-routine now")); !ok || line != "load compound-routine now" {
		t.Errorf("%q %v", line, ok)
	}
	if line, ok := firstHit(formerNames[1], "docs/Compound.md", nil); !ok || line != "file name" {
		t.Errorf("%q %v", line, ok)
	}
}

func TestABinaryIsSearchedByItsFileNameOnly(t *testing.T) {
	rbc := formerNames[4]
	if _, ok := firstHit(rbc, "go/bin/vanadium.exe", []byte("rbc: no executable")); ok {
		t.Error("the bytes of a binary were searched")
	}
	if line, ok := firstHit(rbc, "go/bin/rbc-linux-amd64", nil); !ok || line != "file name" {
		t.Errorf("%q %v", line, ok)
	}
}

func TestRbcIsCaseSensitiveAndWordBounded(t *testing.T) {
	rbc := formerNames[4]
	for _, text := range []string{"RBC-12345", "herbcide", "rbcx", "Rbc"} {
		if _, ok := firstHit(rbc, "docs/x.md", []byte(text)); ok {
			t.Errorf("%q reported", text)
		}
	}
	for _, text := range []string{"go/bin/rbc", "rbc.yaml", "rbc bulker", "rbc-audit"} {
		if _, ok := firstHit(rbc, "docs/x.md", []byte(text)); !ok {
			t.Errorf("%q missed", text)
		}
	}
}

func named(t *testing.T, name string) formerName {
	t.Helper()
	for _, f := range formerNames {
		if f.name == name {
			return f
		}
	}
	t.Fatalf("no search for %q", name)
	return formerName{}
}

func TestUpperRBCIsCaseSensitiveWordBoundedAndSeparateFromRbc(t *testing.T) {
	upper := named(t, "RBC")
	for _, text := range []string{"rbc bulker", "Rbc", "RBCX", "XRBC", "go/bin/rbc"} {
		if _, ok := firstHit(upper, "docs/x.md", []byte(text)); ok {
			t.Errorf("%q reported", text)
		}
	}
	for _, text := range []string{"RBC-12345", "it does not start with RBC", "## RBC Documents"} {
		if _, ok := firstHit(upper, "docs/x.md", []byte(text)); !ok {
			t.Errorf("%q missed", text)
		}
	}
	if line, ok := firstHit(upper, "go/bin/RBC-linux-amd64", nil); !ok || line != "file name" {
		t.Errorf("%q %v", line, ok)
	}
	if _, ok := firstHit(upper, "go/bin/vanadium-linux-amd64", []byte("\x00\x01it starts with neither VAN nor RBC\x02")); !ok {
		t.Error("the bytes of a binary were not searched for RBC")
	}
	for _, p := range named(t, "rbc").places {
		if strings.HasPrefix(p.path, "go/internal/hook/license_test.go") || p.path == "go/internal/hook/testdata/cases.json" {
			t.Errorf("rbc still placed in %s", p.path)
		}
	}
}
