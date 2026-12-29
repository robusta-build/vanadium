package formernames

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// binaryProbe is the size git reads to tell a binary file by a NUL byte.
const binaryProbe = 8000

func tokens() []string { return []string{Abbrev(), Word()} }

// hit is the report of path when its name or its text content holds a former name, any case, as a plain substring.
func hit(path string, content []byte) (string, bool) {
	lowerPath := strings.ToLower(path)
	for _, token := range tokens() {
		if strings.Contains(lowerPath, token) {
			return path + ": file name", true
		}
	}
	if bytes.IndexByte(content[:min(len(content), binaryProbe)], 0) >= 0 {
		return "", false
	}
	for _, line := range bytes.Split(content, []byte("\n")) {
		lowerLine := bytes.ToLower(line)
		for _, token := range tokens() {
			if bytes.Contains(lowerLine, []byte(token)) {
				return path + ": " + excerpt(line), true
			}
		}
	}
	return "", false
}

func excerpt(line []byte) string {
	const width = 120
	if len(line) > width {
		line = line[:width]
	}
	return strings.TrimSpace(strings.ToValidUTF8(string(line), "?"))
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
		if p != "" && !strings.HasPrefix(p, "vanadium/features/") {
			paths = append(paths, p)
		}
	}
	return paths
}

func TestNoFormerNameOutsideFeatures(t *testing.T) {
	root := repositoryRoot(t)
	var hits []string
	for _, path := range trackedPaths(t, root) {
		content, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(path)))
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		if report, ok := hit(path, content); ok {
			hits = append(hits, report)
		}
	}
	if len(hits) > 0 {
		t.Fatalf("former names outside features/:\n%s", strings.Join(hits, "\n"))
	}
}

func TestHelpersSpellTheFormerNamesInLowerCase(t *testing.T) {
	if len(Abbrev()) != 3 || len(Word()) != 8 || Repository() != Abbrev()[0:2]+"-"+Word() {
		t.Errorf("%q %q %q", Abbrev(), Word(), Repository())
	}
	for _, name := range []string{Abbrev(), Word(), Repository()} {
		if name != strings.ToLower(name) {
			t.Errorf("%q is not lowercase", name)
		}
	}
}

func TestAHitInsideAWordIsReported(t *testing.T) {
	capitalized := strings.ToUpper(Abbrev()[:1]) + Abbrev()[1:]
	for _, text := range []string{"func newTraced(" + Abbrev() + "Yaml string)", "Is" + capitalized + "()", "a " + Word() + "ed name"} {
		if _, ok := hit("docs/x.md", []byte("ok\n"+text)); !ok {
			t.Errorf("%q missed", text)
		}
	}
}

func TestAHitInUpperCaseIsReported(t *testing.T) {
	upper := strings.ToUpper(Abbrev()[0:2] + "_" + Word())
	report, ok := hit("docs/x.md", []byte("infix: "+upper))
	if !ok || report != "docs/x.md: infix: "+upper {
		t.Errorf("%q %v", report, ok)
	}
	if _, ok := hit("docs/x.md", []byte(strings.ToUpper(Abbrev())+"-12345")); !ok {
		t.Error("an upper-case abbreviation was missed")
	}
}

func TestAHitInAPathIsReported(t *testing.T) {
	path := "go/bin/" + Abbrev() + "-linux-amd64"
	if report, ok := hit(path, []byte("\x00\x01")); !ok || report != path+": file name" {
		t.Errorf("%q %v", report, ok)
	}
	if _, ok := hit("docs/"+strings.ToUpper(Repository())+".md", nil); !ok {
		t.Error("an upper-case path was missed")
	}
}

func TestABinaryContentIsPassedOver(t *testing.T) {
	content := append([]byte("\x00\x01"), []byte(Abbrev()+" "+Word())...)
	if report, ok := hit("go/bin/vanadium-linux-amd64", content); ok {
		t.Errorf("the bytes of a binary were searched: %q", report)
	}
}

func TestAClearTextPasses(t *testing.T) {
	if report, ok := hit("docs/x.md", []byte("Welcome to Vanadium\nVAN-12345")); ok {
		t.Errorf("%q", report)
	}
}

func TestALongLineIsCutTo120Bytes(t *testing.T) {
	line := Word() + strings.Repeat("x", 200)
	if report, _ := hit("a", []byte(line)); report != "a: "+line[:120] {
		t.Errorf("%q", report)
	}
}
