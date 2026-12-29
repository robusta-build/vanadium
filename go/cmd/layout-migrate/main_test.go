package main

import (
	"bytes"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

const projectName = "atelier"

const untrackedEpic = "features/sketchbook"

const scratchNote = "features/pottery/ scratch note\n"

const fixtureStdout = `moved features -> vanadium/features
moved ubiquitous-language.md -> vanadium/ubiquitous-language/atelier.ul.md
moved vanadium.yaml -> vanadium/vanadium.yaml
written vanadium/ddd/domains.md
untracked vanadium/features/sketchbook/
rewritten README.md 5
rewritten config/paths.yml 2
rewritten docs/guide.md 2
rewritten vanadium/features/__done/kiln/kiln.story.md 1
rewritten vanadium/features/glazing/glazing.epic.md 1
rewritten vanadium/features/pottery/pottery.epic.md 2
rewritten vanadium/features/pottery/wheel/wheel.story.md 3
rewritten vanadium/features/sketchbook/sketchbook.epic.md 1
rewritten vanadium/ubiquitous-language/atelier.ul.md 3
rewritten vanadium/vanadium.yaml 1
code src/loader.go:3 features/pottery/wheel/wheel.design.md -> vanadium/features/pottery/wheel/wheel.design.md
code src/loader.go:6 features/ -> vanadium/features/
rooftop features: ./features/ -> ./vanadium/features/
rooftop ubiquitousLanguage: ubiquitous-language.md -> vanadium/ubiquitous-language/atelier.ul.md
left README.md:8 features/ghost/ghost.story.md
left src/loader.go:8 "features"
done: 3 moved, 12 files rewritten, nothing committed
`

func requireGit(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git absent")
	}
}

func gitOut(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-c", "commit.gpgsign=false", "-c", "core.hooksPath=/dev/null"}, args...)...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(),
		"GIT_AUTHOR_NAME=fixture", "GIT_AUTHOR_EMAIL=fixture@example.invalid",
		"GIT_COMMITTER_NAME=fixture", "GIT_COMMITTER_EMAIL=fixture@example.invalid")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return string(out)
}

func put(t *testing.T, path string, content []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, content, 0o644); err != nil {
		t.Fatal(err)
	}
}

func copyTree(t *testing.T, from, to string) {
	t.Helper()
	err := filepath.WalkDir(from, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(from, path)
		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		put(t, filepath.Join(to, rel), content)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// snapshot is every file of dir outside .git, by slash path.
func snapshot(t *testing.T, dir string) map[string]string {
	t.Helper()
	files := map[string]string{}
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if d.Name() == ".git" {
				return filepath.SkipDir
			}
			return nil
		}
		rel, _ := filepath.Rel(dir, path)
		content, err := os.ReadFile(path)
		files[filepath.ToSlash(rel)] = string(content)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}

// fixtureCopy is a committed git copy of testdata/project in a folder not named after the project, the untracked epic left out of git add, an ignored scratch note in an epic.
func fixtureCopy(t *testing.T, folder string) string {
	t.Helper()
	requireGit(t)
	dir := filepath.Join(t.TempDir(), folder)
	copyTree(t, filepath.Join("testdata", "project"), dir)
	put(t, filepath.Join(dir, ".gitignore"), []byte("*.scratch\n"))
	put(t, filepath.Join(dir, "features/pottery/wheel/draft.scratch"), []byte(scratchNote))
	gitOut(t, dir, "init", "-q")
	gitOut(t, dir, "add", "-A", "--", ".", ":!"+untrackedEpic)
	gitOut(t, dir, "commit", "-q", "-m", "fixture")
	return dir
}

func runTool(args ...string) (int, string, string) {
	var stdout, stderr bytes.Buffer
	code := run(args, &stdout, &stderr)
	return code, stdout.String(), stderr.String()
}

func TestFixtureMigratesToTheExpectedTree(t *testing.T) {
	dir := fixtureCopy(t, "atelier-wt-branch")
	head := gitOut(t, dir, "rev-parse", "HEAD")

	code, stdout, stderr := runTool(dir, projectName)
	if code != 0 {
		t.Fatalf("exit %d, stderr %s", code, stderr)
	}
	if stdout != fixtureStdout {
		t.Fatalf("stdout:\n%s\nwant:\n%s", stdout, fixtureStdout)
	}

	got := snapshot(t, dir)
	if got["vanadium/features/pottery/wheel/draft.scratch"] != scratchNote {
		t.Fatalf("ignored file not moved untouched: %q", got["vanadium/features/pottery/wheel/draft.scratch"])
	}
	delete(got, "vanadium/features/pottery/wheel/draft.scratch")
	delete(got, ".gitignore")
	want := snapshot(t, filepath.Join("testdata", "expected"))
	if !reflect.DeepEqual(got, want) {
		for path := range union(got, want) {
			if got[path] != want[path] {
				t.Errorf("%s:\ngot:\n%s\nwant:\n%s", path, got[path], want[path])
			}
		}
	}

	if gitOut(t, dir, "rev-parse", "HEAD") != head {
		t.Fatal("the tool committed")
	}
	if others := gitOut(t, dir, "ls-files", "--others", "--exclude-standard", "--directory"); others != "vanadium/ddd/\nvanadium/features/sketchbook/\n" {
		t.Fatalf("untracked after the run: %q", others)
	}

	gitOut(t, dir, "add", "-A", "--", ".", ":!vanadium/features/sketchbook")
	gitOut(t, dir, "commit", "-q", "-m", "migrate")
	history := gitOut(t, dir, "log", "--follow", "--format=%s", "--", "vanadium/features/pottery/wheel/wheel.story.md")
	if history != "migrate\nfixture\n" {
		t.Fatalf("history of the moved story: %q", history)
	}
}

func union(a, b map[string]string) map[string]bool {
	all := map[string]bool{}
	for k := range a {
		all[k] = true
	}
	for k := range b {
		all[k] = true
	}
	return all
}

func TestTwoCopiesGiveTheSameTreeAndStdoutThenASecondRunChangesNothing(t *testing.T) {
	first := fixtureCopy(t, "one")
	second := fixtureCopy(t, "atelier")
	_, out1, _ := runTool(first, projectName)
	_, out2, _ := runTool(second, projectName)
	if out1 != out2 || !reflect.DeepEqual(snapshot(t, first), snapshot(t, second)) {
		t.Fatal("two copies migrated differently")
	}

	before := snapshot(t, first)
	code, stdout, _ := runTool(first, projectName)
	if code != 0 || stdout != "already migrated: nothing to move nor rewrite\n" {
		t.Fatalf("second run: exit %d, stdout %q", code, stdout)
	}
	if !reflect.DeepEqual(before, snapshot(t, first)) {
		t.Fatal("second run changed the tree")
	}
}

func TestRefusalListsEveryCauseAndWritesNothing(t *testing.T) {
	dir := fixtureCopy(t, "refused")
	put(t, filepath.Join(dir, "README.md"), []byte("changed\n"))
	put(t, filepath.Join(dir, "docs/guide.md"), []byte("staged\n"))
	gitOut(t, dir, "add", "docs/guide.md")
	put(t, filepath.Join(dir, "vanadium/features/x.md"), []byte("there\n"))
	before := snapshot(t, dir)
	status := gitOut(t, dir, "status", "--porcelain")

	code, stdout, stderr := runTool(dir, projectName)
	if code != 1 || stdout != "" {
		t.Fatalf("exit %d, stdout %q", code, stdout)
	}
	want := "layout-migrate: refused: destination exists vanadium/features\nlayout-migrate: refused: modified README.md\nlayout-migrate: refused: staged docs/guide.md\n"
	if stderr != want {
		t.Fatalf("stderr:\n%s\nwant:\n%s", stderr, want)
	}
	if !reflect.DeepEqual(before, snapshot(t, dir)) || gitOut(t, dir, "status", "--porcelain") != status {
		t.Fatal("the refusal wrote")
	}
}

func TestAProjectAlreadyHoldingItsGlossaryKeepsItAndMovesFeatures(t *testing.T) {
	dir := fixtureCopy(t, "shape")
	gitOut(t, dir, "rm", "-q", "ubiquitous-language.md", "vanadium.yaml", "rooftop.yaml")
	domains := "# Domains\n\n- atelier — hand written\n"
	glossary := "# Atelier\n\nsee features/pottery/\n"
	put(t, filepath.Join(dir, "vanadium/ddd/domains.md"), []byte(domains))
	put(t, filepath.Join(dir, "vanadium/ubiquitous-language/atelier.ul.md"), []byte(glossary))
	gitOut(t, dir, "add", "-A", "--", ".", ":!"+untrackedEpic)
	gitOut(t, dir, "commit", "-q", "-m", "shape")

	code, stdout, stderr := runTool(dir, projectName)
	if code != 0 {
		t.Fatalf("exit %d, stderr %s", code, stderr)
	}
	for _, line := range []string{"moved features -> vanadium/features\n", "kept vanadium/ddd/domains.md\n", "kept vanadium/ubiquitous-language/atelier.ul.md\n"} {
		if !strings.Contains(stdout, line) {
			t.Errorf("stdout lacks %q:\n%s", line, stdout)
		}
	}
	if strings.Contains(stdout, "already migrated") || strings.Contains(stdout, "\nwritten ") || strings.Contains(stdout, "rooftop") {
		t.Errorf("stdout:\n%s", stdout)
	}
	got := snapshot(t, dir)
	if got["vanadium/ddd/domains.md"] != domains || got["vanadium/ubiquitous-language/atelier.ul.md"] != glossary {
		t.Fatal("a file already under vanadium/ was touched")
	}
}

func TestAProjectWithoutRootGlossaryGetsNoGlossaryNorDomains(t *testing.T) {
	dir := fixtureCopy(t, "bare")
	gitOut(t, dir, "rm", "-q", "ubiquitous-language.md")
	gitOut(t, dir, "commit", "-q", "-m", "no glossary")

	if code, _, stderr := runTool(dir, projectName); code != 0 {
		t.Fatalf("exit %d, stderr %s", code, stderr)
	}
	for _, path := range []string{"vanadium/ddd", "vanadium/ubiquitous-language"} {
		if _, err := os.Stat(filepath.Join(dir, path)); !os.IsNotExist(err) {
			t.Errorf("%s exists", path)
		}
	}
}

func TestRooftopKeyHoldingAnotherValueIsLeftAndReported(t *testing.T) {
	dir := fixtureCopy(t, "other")
	rooftop := "features: docs/stories\n"
	put(t, filepath.Join(dir, "rooftop.yaml"), []byte(rooftop))
	gitOut(t, dir, "commit", "-q", "-am", "other value")

	_, stdout, _ := runTool(dir, projectName)
	if !strings.Contains(stdout, "left rooftop.yaml features: docs/stories\n") {
		t.Fatalf("stdout:\n%s", stdout)
	}
	if snapshot(t, dir)["rooftop.yaml"] != rooftop {
		t.Fatal("rooftop.yaml changed")
	}
}

func TestABinaryFileIsNeverRewritten(t *testing.T) {
	dir := fixtureCopy(t, "binary")
	blob := []byte("PNG\x00 features/pottery/wheel/wheel.story.md\n")
	put(t, filepath.Join(dir, "assets/blob.bin"), blob)
	gitOut(t, dir, "add", "assets/blob.bin")
	gitOut(t, dir, "commit", "-q", "-m", "binary")

	runTool(dir, projectName)
	if snapshot(t, dir)["assets/blob.bin"] != string(blob) {
		t.Fatal("binary rewritten")
	}
}

func TestUsageErrorsExit2AndWriteNothing(t *testing.T) {
	dir := fixtureCopy(t, "usage")
	before := snapshot(t, dir)
	cases := [][]string{
		{dir},
		{dir, projectName, "extra"},
		{dir, "Atelier"},
		{dir, "-atelier"},
		{filepath.Join(dir, "docs"), projectName},
		{t.TempDir(), projectName},
	}
	for _, args := range cases {
		if code, stdout, stderr := runTool(args...); code != 2 || stdout != "" || stderr == "" {
			t.Errorf("%v: exit %d, stdout %q, stderr %q", args, code, stdout, stderr)
		}
	}
	if !reflect.DeepEqual(before, snapshot(t, dir)) {
		t.Fatal("a usage error wrote")
	}
}

func TestNothingToMoveSaysAlreadyMigrated(t *testing.T) {
	requireGit(t)
	dir := filepath.Join(t.TempDir(), "empty")
	put(t, filepath.Join(dir, "vanadium/ddd/domains.md"), []byte("# Domains\n"))
	gitOut(t, dir, "init", "-q")
	code, stdout, _ := runTool(dir, projectName)
	if code != 0 || stdout != "already migrated: nothing to move nor rewrite\n" {
		t.Fatalf("exit %d, stdout %q", code, stdout)
	}
}
