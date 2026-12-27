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
}

const self = "go/internal/formernames/formernames_test.go"

var (
	selfPlace      = place{self, "the patterns of this search"}
	auditJournal   = place{"go/internal/audit/audit_test.go", "a journal line written under rbc: is never rewritten"}
	hookLetThrough = place{"go/internal/hook/rename_test.go", "an rbc: type is let through by every guard"}
	launcherBinary = place{"go/bin/rbc.exe", "the launcher binary: its error head rbc: sits next to the string rbc- in the string table"}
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
	{"RB Compound", regexp.MustCompile(`RB Compound`), []place{selfPlace}},
	{"Compound", regexp.MustCompile(`Compound`), append([]place{selfPlace}, bulkerCorpus...)},
	{"compound-routine", regexp.MustCompile(`compound-routine`), []place{selfPlace}},
	{"rbc:", regexp.MustCompile(`rbc:[a-z]`), []place{selfPlace, auditJournal, hookLetThrough, launcherBinary}},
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

// firstHit is the first line of content naming f outside a path into features/, or "file name" when the path itself names it.
func firstHit(f formerName, path string, content []byte) (string, bool) {
	if f.pattern.MatchString(featuresPath.ReplaceAllString(path, "")) {
		return "file name", true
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
