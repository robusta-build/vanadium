package harness

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// Scenario of reference (R-BOSSUPDATE-21 to R-BOSSUPDATE-24): epic `ep` holds stories `s1` and `s2`
// and its fix document; a source file and another epic sit beside. Every file is committed, then edited.
func epicScene(t *testing.T) string {
	t.Helper()
	dir := repoDir(t)
	gitIn(t, dir, "checkout", "-q", "-b", "main")
	for _, name := range []string{
		"vanadium/features/ep/ep.epic.md", "vanadium/features/ep/ep.fix.md", "vanadium/features/ep/ep.bulk.md",
		"vanadium/features/ep/s1/s1.story.md", "vanadium/features/ep/s1/s1.brainstorm.md", "vanadium/features/ep/s1/s1.design.md", "vanadium/features/ep/s1/notes.md",
		"vanadium/features/ep/s2/s2.story.md", "vanadium/features/ep/s2/s2.fix.md",
		"vanadium/features/ep/__done/old/old.story.md", "vanadium/features/ep/__cancelled/gone/gone.story.md", "vanadium/features/ep/.hidden/h.story.md",
		"vanadium/features/other/other.epic.md", "vanadium/features/other/o/o.story.md",
		"vanadium/features/solo/solo.story.md", "vanadium/features/solo/solo.fix.md",
		"src/main.go",
	} {
		mkdirPut(t, dir, name, "x\n")
	}
	commitAll(t, dir)
	return dir
}

func dirty(t *testing.T, dir string, names ...string) {
	t.Helper()
	for _, name := range names {
		mkdirPut(t, dir, name, "changed\n")
	}
}

func wantTarget(t *testing.T, dir string, targets []string, want ...string) {
	t.Helper()
	got, err := CheckClean(dir, targets...)
	if err != nil {
		t.Fatal(err)
	}
	wantLines(t, got, want...)
}

func TestCheckCleanStoryTargetToleratesItsDocumentsAndTheFixOfItsEpic(t *testing.T) {
	dir := epicScene(t)
	dirty(t, dir, "vanadium/features/ep/s1/s1.story.md", "vanadium/features/ep/s1/s1.brainstorm.md", "vanadium/features/ep/s1/s1.design.md", "vanadium/features/ep/ep.fix.md")
	wantTarget(t, dir, []string{"vanadium/features/ep/s1/s1.story.md"})
}

func TestCheckCleanStoryTargetRefusesTheOthersAndNamesOnlyThem(t *testing.T) {
	dir := epicScene(t)
	dirty(t, dir, "vanadium/features/ep/s1/s1.story.md", "vanadium/features/ep/s1/s1.brainstorm.md", "vanadium/features/ep/s1/notes.md",
		"vanadium/features/ep/s2/s2.story.md", "vanadium/features/ep/ep.epic.md", "vanadium/features/other/other.epic.md", "src/main.go", "vanadium/features/ep/ep.bulk.md")
	wantTarget(t, dir, []string{"vanadium/features/ep/s1/s1.story.md"},
		"src/main.go", "vanadium/features/ep/ep.bulk.md", "vanadium/features/ep/ep.epic.md", "vanadium/features/ep/s1/notes.md", "vanadium/features/ep/s2/s2.story.md", "vanadium/features/other/other.epic.md")
}

func TestCheckCleanStoryWithoutEpicToleratesItsOwnFix(t *testing.T) {
	dir := epicScene(t)
	dirty(t, dir, "vanadium/features/solo/solo.story.md", "vanadium/features/solo/solo.fix.md", "vanadium/features/ep/s2/s2.fix.md")
	wantTarget(t, dir, []string{"vanadium/features/solo/solo.story.md"}, "vanadium/features/ep/s2/s2.fix.md")
}

func TestCheckCleanEpicTargetToleratesEveryVanadiumDocumentUnderItsFolder(t *testing.T) {
	dir := epicScene(t)
	dirty(t, dir, "vanadium/features/ep/ep.epic.md", "vanadium/features/ep/ep.fix.md", "vanadium/features/ep/ep.bulk.md", "vanadium/features/ep/s1/s1.story.md",
		"vanadium/features/ep/s1/s1.brainstorm.md", "vanadium/features/ep/s1/s1.design.md", "vanadium/features/ep/s2/s2.fix.md")
	for _, target := range []string{"vanadium/features/ep", "vanadium/features/ep/ep.epic.md", "vanadium/features/ep/"} {
		wantTarget(t, dir, []string{target})
	}
}

func TestCheckCleanEpicTargetRefusesOtherFilesSkippedFoldersAndOtherEpics(t *testing.T) {
	dir := epicScene(t)
	dirty(t, dir, "vanadium/features/ep/s1/notes.md", "vanadium/features/ep/__done/old/old.story.md", "vanadium/features/ep/__cancelled/gone/gone.story.md", "vanadium/features/ep/.hidden/h.story.md", "vanadium/features/other/o/o.story.md", "vanadium/features/ep/s1/s1.story.md")
	wantTarget(t, dir, []string{"vanadium/features/ep"},
		"vanadium/features/ep/.hidden/h.story.md", "vanadium/features/ep/__cancelled/gone/gone.story.md", "vanadium/features/ep/__done/old/old.story.md", "vanadium/features/ep/s1/notes.md", "vanadium/features/other/o/o.story.md")
}

func TestCheckCleanSeveralTargetsAndTargetsRelativeToTheWorkingDirectory(t *testing.T) {
	dir := epicScene(t)
	dirty(t, dir, "vanadium/features/ep/s1/s1.story.md", "vanadium/features/other/o/o.story.md", "src/main.go")
	wantTarget(t, dir, []string{"vanadium/features/ep/s1/s1.story.md", "vanadium/features/other/o/o.story.md"}, "src/main.go")
	got, err := CheckClean(filepath.Join(dir, "vanadium", "features", "ep"), "s1/s1.story.md")
	if err != nil {
		t.Fatal(err)
	}
	wantLines(t, got, "src/main.go", "vanadium/features/other/o/o.story.md")
}

func TestCheckCleanTargetsTolerateDeletionAndStagedChanges(t *testing.T) {
	dir := epicScene(t)
	if err := os.Remove(filepath.Join(dir, "vanadium/features/ep/s1/s1.design.md")); err != nil {
		t.Fatal(err)
	}
	dirty(t, dir, "vanadium/features/ep/s1/s1.story.md")
	gitIn(t, dir, "add", "vanadium/features/ep/s1/s1.story.md")
	wantTarget(t, dir, []string{"vanadium/features/ep/s1/s1.story.md"})
}

func TestCheckCleanAnUnmergedTargetDocumentIsRefused(t *testing.T) {
	dir := epicScene(t)
	gitIn(t, dir, "checkout", "-q", "-b", "other")
	mkdirPut(t, dir, "vanadium/features/ep/s1/s1.story.md", "other\n")
	commitAll(t, dir)
	gitIn(t, dir, "checkout", "-q", "main")
	mkdirPut(t, dir, "vanadium/features/ep/s1/s1.story.md", "main\n")
	commitAll(t, dir)
	_, _ = rawGit(dir, "merge", "other")
	wantTarget(t, dir, []string{"vanadium/features/ep/s1/s1.story.md"}, "vanadium/features/ep/s1/s1.story.md")
	wantTarget(t, dir, []string{"vanadium/features/ep"}, "vanadium/features/ep/s1/s1.story.md")
}

func TestCheckCleanRefusesATargetThatIsNoStoryNoEpicNoEpicFolder(t *testing.T) {
	dir := epicScene(t)
	for _, target := range []string{"src/main.go", "vanadium/features/ep/s1", "vanadium/features/ep/s1/s1.design.md", "vanadium/features/ep/ep.fix.md", "nope", ""} {
		_, err := CheckClean(dir, target)
		var fe *FieldError
		if !errors.As(err, &fe) || fe.Field != "target" {
			t.Errorf("%q: %v", target, err)
		}
	}
}

func TestCheckCleanWithTargetsOutsideARepository(t *testing.T) {
	if _, err := CheckClean(t.TempDir(), "x.story.md"); !errors.Is(err, ErrNotRepository) {
		t.Fatalf("%v", err)
	}
}
