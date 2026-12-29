package main

import (
	"reflect"
	"testing"
)

func TestRooftopBothOldKeysAreRewrittenAndEveryOtherLineKept(t *testing.T) {
	in := "# project\nfeatures: ./features/   # stories\r\ncontext:\n  # glossary\n\n  ubiquitousLanguage: \"ubiquitous-language.md\"\n  tone: plain\ndeploy:\n  ubiquitousLanguage: ubiquitous-language.md\n"
	want := "# project\nfeatures: ./vanadium/features/   # stories\r\ncontext:\n  # glossary\n\n  ubiquitousLanguage: \"vanadium/ubiquitous-language/atelier.ul.md\"\n  tone: plain\ndeploy:\n  ubiquitousLanguage: ubiquitous-language.md\n"
	got := rewriteRooftop([]byte(in), atelierMap())
	if string(got.content) != want {
		t.Fatalf("got:\n%q\nwant:\n%q", got.content, want)
	}
	wantChanges := []keyChange{
		{key: "features", old: "./features/", new: "./vanadium/features/"},
		{key: "ubiquitousLanguage", old: "ubiquitous-language.md", new: "vanadium/ubiquitous-language/atelier.ul.md"},
	}
	if !reflect.DeepEqual(got.changes, wantChanges) || len(got.left) != 0 {
		t.Fatalf("changes %+v left %+v", got.changes, got.left)
	}
}

func TestRooftopKeysAbsentOrAlreadyNewGiveNoLine(t *testing.T) {
	for _, in := range []string{
		"name: atelier\n",
		"features: vanadium/features\ncontext:\n  ubiquitousLanguage: './vanadium/ubiquitous-language/atelier.ul.md'\n",
	} {
		got := rewriteRooftop([]byte(in), atelierMap())
		if string(got.content) != in || len(got.changes) != 0 || len(got.left) != 0 {
			t.Fatalf("%q: content %q changes %+v left %+v", in, got.content, got.changes, got.left)
		}
	}
}

func TestRooftopAnotherValueOrAnUnmovedOldPathIsLeft(t *testing.T) {
	in := "features: docs/stories\ncontext:\n  ubiquitousLanguage: ubiquitous-language.md # glossary\n"
	got := rewriteRooftop([]byte(in), newPathMap("atelier", []string{"pottery"}, true, false, false))
	if string(got.content) != in {
		t.Fatalf("changed: %q", got.content)
	}
	want := []keyChange{{key: "features", old: "docs/stories"}, {key: "ubiquitousLanguage", old: "ubiquitous-language.md"}}
	if !reflect.DeepEqual(got.left, want) {
		t.Fatalf("left %+v, want %+v", got.left, want)
	}
}
