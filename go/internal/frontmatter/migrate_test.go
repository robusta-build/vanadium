package frontmatter

import (
	"reflect"
	"strings"
	"testing"

	"github.com/robusta-build/vanadium/go/internal/formernames"
)

func migrate(t *testing.T, kind DocKind, text string) Migration {
	t.Helper()
	m, err := Migrate(kind, text, testVersion)
	if err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	return m
}

func TestMigrateMovesTheHeaderZoneIntoANewBlock(t *testing.T) {
	text := "# Story : x\n\n**Feature :** x\n**Infix :** X\n**Status :** DONE (2026-11-20, commit 4ba3c6a on main)\n\n## Goal\n\n**Infix :** Y\n"
	m := migrate(t, "story", text)
	want := "---\nvanadium: 0.1.0-rc.3\nfeature: x\ninfix: X\nstatus: DONE\nstatusDate: '2026-11-20'\ncommit: '4ba3c6a'\nbranch: 'main'\n---\n# Story : x\n\n\n## Goal\n\n**Infix :** Y\n"
	if !m.Changed || m.Text != want {
		t.Errorf("changed %v\n%q", m.Changed, m.Text)
	}
	if len(m.Repeated) != 0 || len(m.Conflicts) != 0 {
		t.Errorf("%v %v", m.Repeated, m.Conflicts)
	}
}

func TestMigrateStatusNoteReplacesTheStatusLine(t *testing.T) {
	m := migrate(t, "story", "# S\n**Infix :** X\n**Status :** ACTIVE (reopened: scope changed)\n## A\n")
	want := "---\nvanadium: 0.1.0-rc.3\ninfix: X\nstatus: ACTIVE\n---\n# S\nStatus note: reopened: scope changed\n## A\n"
	if m.Text != want {
		t.Errorf("%q", m.Text)
	}
}

func TestMigrateRepeatedMarkerStaysInTheBody(t *testing.T) {
	m := migrate(t, "story", "# S\n**Infix :** A\n**Infix :** B\n## A\n")
	if m.Text != "---\nvanadium: 0.1.0-rc.3\ninfix: A\n---\n# S\n**Infix :** B\n## A\n" {
		t.Errorf("%q", m.Text)
	}
	if !reflect.DeepEqual(m.Repeated, []MarkerLine{{Line: 3, Key: "infix"}}) {
		t.Errorf("%v", m.Repeated)
	}
}

func TestMigrateDateMarkerOfAStoryStaysInTheBody(t *testing.T) {
	text := "# S\n**Date :** 2026-01-01\n## A\n"
	m := migrate(t, "story", text)
	if m.Changed || m.Text != text {
		t.Errorf("%v %q", m.Changed, m.Text)
	}
}

func TestMigrateWithoutMarkerReturnsTheTextWhateverItsBlock(t *testing.T) {
	for _, text := range []string{"", "# S\n## A\n", "---\n# c\ninfix: X\n---\n# S\n", "\uFEFF---\ninfix:X\n---\n"} {
		m := migrate(t, "story", text)
		if m.Changed || m.Text != text {
			t.Errorf("%q: %v %q", text, m.Changed, m.Text)
		}
	}
}

func TestMigrateExistingBlockWins(t *testing.T) {
	m := migrate(t, "story", "---\ninfix: X\n---\n# S\n**Infix :** X\n**Feature :** f\n## A\n")
	if !m.Changed || m.Text != "---\nvanadium: 0.1.0-rc.3\nfeature: f\ninfix: X\n---\n# S\n## A\n" {
		t.Errorf("%q", m.Text)
	}
}

func TestMigrateConflictLeavesTheTextAndListsEveryConflict(t *testing.T) {
	text := "---\nstatus: SUBMITTED\ninfix: X\n---\n# S\n**Infix :** Y\n**Status :** DONE (2026-11-20)\n**Feature :** f\n"
	m := migrate(t, "story", text)
	if m.Changed || m.Text != text {
		t.Errorf("%v %q", m.Changed, m.Text)
	}
	want := []Conflict{{Line: 6, Key: "infix", Frontmatter: "X", Marker: "Y"}, {Line: 7, Key: "status", Frontmatter: "SUBMITTED", Marker: "DONE"}}
	if !reflect.DeepEqual(m.Conflicts, want) {
		t.Errorf("%v", m.Conflicts)
	}
}

func TestMigrateKeepsBOMAndTheEndingOfTheFirstLine(t *testing.T) {
	cases := []struct{ name, in, want string }{
		{"crlf", "# S\r\n**Infix :** X\n## A\n", "---\r\nvanadium: 0.1.0-rc.3\r\ninfix: X\r\n---\r\n# S\r\n## A\n"},
		{"lf then crlf", "# S\n**Infix :** X\r\n## A\r\n", "---\nvanadium: 0.1.0-rc.3\ninfix: X\n---\n# S\n## A\r\n"},
		{"bom", "\uFEFF# S\r\n**Infix :** X\r\n", "\uFEFF---\r\nvanadium: 0.1.0-rc.3\r\ninfix: X\r\n---\r\n# S\r\n"},
		{"no ending", "**Infix :** X", "---\nvanadium: 0.1.0-rc.3\ninfix: X\n---\n"},
		{"existing block crlf", "---\r\nfeature: f\r\n---\r\n# S\r\n**Infix :** X\r\n", "---\r\nvanadium: 0.1.0-rc.3\r\nfeature: f\r\ninfix: X\r\n---\r\n# S\r\n"},
		{"existing block with bom", "\uFEFF---\nfeature: f\n---\n**Infix :** X\n", "\uFEFF---\nvanadium: 0.1.0-rc.3\nfeature: f\ninfix: X\n---\n"},
	}
	for _, c := range cases {
		if m := migrate(t, "story", c.in); m.Text != c.want {
			t.Errorf("%s: %q, want %q", c.name, m.Text, c.want)
		}
	}
}

func TestMigrateAppliesAndListsTheRepairsOfTheBlock(t *testing.T) {
	m := migrate(t, "story", "---\n# a comment\ninfix: X\n---\n**Feature :** f\n")
	if m.Text != "---\nvanadium: 0.1.0-rc.3\nfeature: f\ninfix: X\n---\n" || len(m.Repairs) != 1 || m.Repairs[0].Kind != Comment {
		t.Errorf("%q %v", m.Text, m.Repairs)
	}
}

func TestMigrateDoesNotInventMissingKeysAndWritesLegacyStatusAsRead(t *testing.T) {
	m := migrate(t, "story", "# S\n**Status :** LANDED (2026-05-01, commit abc1234)\n")
	if m.Text != "---\nvanadium: 0.1.0-rc.3\nstatus: LANDED\nstatusDate: '2026-05-01'\ncommit: 'abc1234'\n---\n# S\n" {
		t.Errorf("%q", m.Text)
	}
}

func TestMigrateEmptyMarkerValueMigratesTheLineWithoutKey(t *testing.T) {
	m := migrate(t, "story", "# S\n**Infix :**\n**Feature :** f\n")
	if !m.Changed || m.Text != "---\nvanadium: 0.1.0-rc.3\nfeature: f\n---\n# S\n" {
		t.Errorf("%q", m.Text)
	}
}

func TestMigrateFailsOnAnUnreadableBlock(t *testing.T) {
	m, err := Migrate("story", "---\ninfix:\n  - a\n---\n**Feature :** f\n", testVersion)
	le, ok := err.(*LineError)
	if !ok || le.Reason != StructuredValue || le.Line != 2 || m.Changed {
		t.Errorf("%v %v", err, m)
	}
}

func TestMigrateIsIdempotent(t *testing.T) {
	first := migrate(t, "design", "# D\n**Last update :** 2026-11-28\n**Feature :** f\n**Infix :** F\n**Status :** APPROVED (2026-08-08 — ok)\n\n## G\n")
	second := migrate(t, "design", first.Text)
	if second.Changed || second.Text != first.Text {
		t.Errorf("%q", second.Text)
	}
	for _, f := range Check("design", "d.design.md", first.Text) {
		if f.Reason == BoldMarker || f.Reason == RepairedLine {
			t.Errorf("%v", f)
		}
	}
}

func TestMigrateKeepsEveryOtherBodyByte(t *testing.T) {
	body := "\xff\r\n\r\n\n## A\n\n**Status :** quoted\n"
	m := migrate(t, "story", "**Infix :** X\n"+body)
	if !strings.HasSuffix(m.Text, "---\n"+body) {
		t.Errorf("%q", m.Text)
	}
}

func TestMigrateLeavesAModuleMarkerAsBodyText(t *testing.T) {
	m, err := Migrate("epic", "# E\n\n**Module :** go\n", testVersion)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(m.Text, "module:") || !strings.Contains(m.Text, "**Module :** go") {
		t.Errorf("%q", m.Text)
	}
}

const testVersion = "0.1.0-rc.3"

func TestMigrateWritesTheVersionKeyFirstOnAChangedDocument(t *testing.T) {
	m := migrate(t, "story", "# S\n\n**Feature :** x\n\n## G\n")
	if !strings.HasPrefix(m.Text, "---\nvanadium: 0.1.0-rc.3\nfeature: x\n---\n") {
		t.Errorf("%q", m.Text)
	}
}

func TestMigrateReplacesAnyPreviousVersionKeyValueAndKeepsItFirstOnce(t *testing.T) {
	for _, old := range []string{"banana", "0.2.0"} {
		text := "---\ninfix: X\nfoo: bar\nvanadium: " + old + "\n---\n# S\n\n**Feature :** x\n"
		m := migrate(t, "story", text)
		want := "---\nvanadium: 0.1.0-rc.3\nfeature: x\ninfix: X\nfoo: bar\n---\n# S\n\n"
		if m.Text != want {
			t.Errorf("%s: %q", old, m.Text)
		}
	}
}

func TestMigrateLeavesAnUnchangedDocumentByteForByteVersionKeyIncluded(t *testing.T) {
	text := "---\nfeature: x\nvanadium: 0.0.1\n---\n# S\n"
	m := migrate(t, "story", text)
	if m.Changed || m.Text != text {
		t.Errorf("%v %q", m.Changed, m.Text)
	}
}

func TestMigrateKeepsThirdPartyKeysBesideTheVersionKey(t *testing.T) {
	m := migrate(t, "story", "---\nproject: p\nmodule: m\n---\n**Feature :** x\n")
	if m.Text != "---\nvanadium: 0.1.0-rc.3\nfeature: x\nproject: p\nmodule: m\n---\n" {
		t.Errorf("%q", m.Text)
	}
}

func TestMigrateRepeatedVersionKeyLineKeepsTheFirstValueRepairedAndWritesOne(t *testing.T) {
	m := migrate(t, "story", "---\nvanadium: 1\nvanadium: 2\n---\n**Feature :** x\n")
	if strings.Count(m.Text, "vanadium:") != 1 || !strings.Contains(m.Text, "vanadium: 0.1.0-rc.3\n") {
		t.Errorf("%q", m.Text)
	}
	if len(m.Repairs) != 1 || m.Repairs[0].Kind != RepeatedKey || m.Repairs[0].Text != "vanadium: 2" {
		t.Errorf("%v", m.Repairs)
	}
}

func TestTheVersionKeyIsOptionalForEveryKindAndAnyValueIsValid(t *testing.T) {
	for _, kind := range []DocKind{"epic", "story", "design", "brainstorm", "fix"} {
		for _, status := range []string{"", "DONE", "DRAFT"} {
			if KeyPresence(kind, "vanadium", status) != Optional {
				t.Errorf("%s %s", kind, status)
			}
		}
		if _, ok := Validate(kind, "vanadium", "banana"); !ok {
			t.Errorf("%s: banana", kind)
		}
		for _, f := range Check(kind, "f", "---\nvanadium: banana\n---\n") {
			if f.Key == "vanadium" {
				t.Errorf("%s: %v", kind, f)
			}
		}
	}
}

func TestMigrateCancelledStoryMarkerReadsStatusAndStatusDate(t *testing.T) {
	m := migrate(t, "story", "# S\n**Status :** cancelled (2026-12-12)\n")
	if m.Text != "---\nvanadium: 0.1.0-rc.3\nstatus: cancelled\nstatusDate: '2026-12-12'\n---\n# S\n" {
		t.Errorf("%q", m.Text)
	}
}

func TestMigrateLegacyEpicStatusBecomesAnOutOfSetError(t *testing.T) {
	m := migrate(t, "epic", "# E\n**Epic :** e\n**Infix :** E\n**Version :** MVP\n**Status :** DONE\n")
	got := shorts(Check("epic", "e", m.Text))
	if len(got) != 1 || got[0].Reason != StatusOutOfSet {
		t.Errorf("%q %v", m.Text, got)
	}
}

func TestTheFormerVersionKeyIsNoLegacyName(t *testing.T) {
	former := formernames.Abbrev()
	if got := Aliases("vanadium"); !reflect.DeepEqual(got, []string{"vanadium"}) {
		t.Errorf("%v", got)
	}
	if v, ok := (Meta{{Key: former, Value: "0.1.0"}}).Lookup("vanadium"); ok {
		t.Errorf("the former key was read: %q", v)
	}
}

func TestMigrateKeepsTheFormerVersionKeyByteForByte(t *testing.T) {
	former := formernames.Abbrev() + ": 0.0.1\n"
	m := migrate(t, "story", "---\n"+former+"feature: x\n---\n# S\n**Infix :** X\n")
	if !strings.HasPrefix(m.Text, "---\nvanadium: 0.1.0-rc.3\n") || strings.Count(m.Text, "\n"+former) != 1 {
		t.Errorf("%q", m.Text)
	}
}

func TestMigrateLeavesTheFormerVersionKeyOfABlockWithNothingElseToMigrate(t *testing.T) {
	text := "---\n" + formernames.Abbrev() + ": 0.0.1\nvanadium: 0.0.9\nfeature: x\n---\n# S\n"
	if m := migrate(t, "story", text); m.Changed || m.Text != text {
		t.Errorf("%v %q", m.Changed, m.Text)
	}
}

func TestCheckGivesTheFormerVersionKeyTheFindingsOfNoVersionKeyPlusAnUnknownKey(t *testing.T) {
	former := formernames.Abbrev()
	body := "feature: x\ninfix: X\nstatus: ACTIVE\n---\n# S\n"
	without := reasonsOf(Check("story", "f", "---\n"+body))
	with := reasonsOf(Check("story", "f", "---\n"+former+": 0.1.0\n"+body))
	want := append(without, shortFinding{Sev: UnknownKey.Severity(), Reason: UnknownKey, Key: former})
	if !reflect.DeepEqual(with, want) {
		t.Errorf("without %v, with %v", without, with)
	}
}

// reasonsOf drops the lines: the former key shifts the lines of the findings after it.
func reasonsOf(fs []Finding) []shortFinding {
	out := shorts(fs)
	for i := range out {
		out[i].Line = 0
	}
	return out
}
