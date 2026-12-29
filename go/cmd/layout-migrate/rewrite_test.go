package main

import (
	"reflect"
	"testing"
)

func atelierMap() pathMap {
	return newPathMap("atelier", []string{"pottery", "glazing", "__done", "__future", "sketchbook"}, true, true, true)
}

func rewriteText(t *testing.T, oldRel, newRel, content string, m pathMap) fileResult {
	t.Helper()
	return rewriteFile(oldRel, newRel, []byte(content), m)
}

func TestTokensAtTheRootOfAPathAreRewritten(t *testing.T) {
	got := rewriteText(t, "src/loader.go", "src/loader.go",
		"// Design: features/pottery/wheel/wheel.design.md\nconst root = \"features/\"\nconst local = \"./features/glazing\"\n", atelierMap())
	want := "// Design: vanadium/features/pottery/wheel/wheel.design.md\nconst root = \"vanadium/features/\"\nconst local = \"./vanadium/features/glazing\"\n"
	if string(got.content) != want {
		t.Fatalf("content:\n%s\nwant:\n%s", got.content, want)
	}
	wantRewrites := []finding{
		{line: 1, old: "features/pottery/wheel/wheel.design.md", new: "vanadium/features/pottery/wheel/wheel.design.md"},
		{line: 2, old: "features/", new: "vanadium/features/"},
		{line: 3, old: "./features/glazing", new: "./vanadium/features/glazing"},
	}
	if !reflect.DeepEqual(got.rewrites, wantRewrites) {
		t.Fatalf("rewrites %+v, want %+v", got.rewrites, wantRewrites)
	}
}

func TestLookAlikesStayAsTheyAre(t *testing.T) {
	text := "src/features/pottery/x.md\n../features/pottery/x.md\nvanadium/features/pottery/x.md\nskills/routine/references/ubiquitous-language.md\nmy_features/x\nfeatures\n"
	got := rewriteText(t, "notes.txt", "notes.txt", text, atelierMap())
	if string(got.content) != text || len(got.rewrites) != 0 || len(got.left) != 0 {
		t.Fatalf("changed: %q rewrites %+v left %+v", got.content, got.rewrites, got.left)
	}
}

func TestAnUnknownEpicIsLeftAndReported(t *testing.T) {
	text := "see features/ghost/ghost.story.md\n"
	got := rewriteText(t, "notes.md", "notes.md", text, atelierMap())
	if string(got.content) != text {
		t.Fatalf("changed: %q", got.content)
	}
	want := []finding{{line: 1, old: "features/ghost/ghost.story.md"}}
	if !reflect.DeepEqual(got.left, want) {
		t.Fatalf("left %+v, want %+v", got.left, want)
	}
}

func TestAQuotedFeaturesLiteralIsLeftOutsideMarkdownAndYaml(t *testing.T) {
	code := rewriteText(t, "src/a.go", "src/a.go", "dir := \"features\"\nalt := 'features'\n", atelierMap())
	want := []finding{{line: 1, old: "\"features\""}, {line: 2, old: "'features'"}}
	if !reflect.DeepEqual(code.left, want) {
		t.Fatalf("left %+v, want %+v", code.left, want)
	}
	doc := rewriteText(t, "a.md", "a.md", "the \"features\" folder\n", atelierMap())
	if len(doc.left) != 0 {
		t.Fatalf("markdown left %+v", doc.left)
	}
}

func TestNothingAboutFeaturesWhenFeaturesDidNotMove(t *testing.T) {
	m := newPathMap("atelier", nil, false, true, false)
	text := "features/ and \"features\" and features/ghost/x\n"
	got := rewriteText(t, "a.go", "a.go", text, m)
	if string(got.content) != text || len(got.left) != 0 {
		t.Fatalf("changed: %q left %+v", got.content, got.left)
	}
}

func TestRootFilesAreRewrittenOnlyWhenTheyMoved(t *testing.T) {
	text := "read ubiquitous-language.md and ./vanadium.yaml\n"
	moved := rewriteText(t, "a.txt", "a.txt", text, atelierMap())
	if want := "read vanadium/ubiquitous-language/atelier.ul.md and ./vanadium/vanadium.yaml\n"; string(moved.content) != want {
		t.Fatalf("got %q, want %q", moved.content, want)
	}
	unmoved := rewriteText(t, "a.txt", "a.txt", text, newPathMap("atelier", []string{"pottery"}, true, false, false))
	if string(unmoved.content) != text {
		t.Fatalf("got %q", unmoved.content)
	}
}

func TestLineEndingsAndOtherBytesAreKept(t *testing.T) {
	got := rewriteText(t, "a.yaml", "a.yaml", "a: features/pottery\r\nb: \xff\r\n", atelierMap())
	if want := "a: vanadium/features/pottery\r\nb: \xff\r\n"; string(got.content) != want {
		t.Fatalf("got %q, want %q", got.content, want)
	}
}

func TestMarkdownLinksFollowTheRelativeRule(t *testing.T) {
	m := atelierMap()
	cases := []struct {
		name, oldRel, newRel, in, out string
	}{
		{"root-anchored link from the root", "README.md", "README.md",
			"[w](features/pottery/wheel/wheel.story.md)\n", "[w](vanadium/features/pottery/wheel/wheel.story.md)\n"},
		{"unmoved document into the moved tree", "docs/guide.md", "docs/guide.md",
			"[w](../features/pottery/wheel/wheel.story.md#ac \"Wheel\")\n", "[w](../vanadium/features/pottery/wheel/wheel.story.md#ac \"Wheel\")\n"},
		{"angle destination", "docs/guide.md", "docs/guide.md",
			"![i](<../features/pottery/a b.png>)\n", "![i](<../vanadium/features/pottery/a b.png>)\n"},
		{"reference definition with trailing slash", "docs/guide.md", "docs/guide.md",
			"[g]: ../features/glazing/\n", "[g]: ../vanadium/features/glazing/\n"},
		{"moved document to a file outside the moved tree", "features/pottery/wheel/wheel.story.md", "vanadium/features/pottery/wheel/wheel.story.md",
			"[r](../../../README.md?x=1)\n", "[r](../../../../README.md?x=1)\n"},
		{"moved document to a sibling", "features/pottery/pottery.epic.md", "vanadium/features/pottery/pottery.epic.md",
			"[w](wheel/wheel.story.md) [s](./wheel/)\n", "[w](wheel/wheel.story.md) [s](./wheel/)\n"},
		{"moved root glossary", "ubiquitous-language.md", "vanadium/ubiquitous-language/atelier.ul.md",
			"[e](features/pottery/pottery.epic.md) [d](docs/guide.md)\n", "[e](../features/pottery/pottery.epic.md) [d](../../docs/guide.md)\n"},
		{"urls, fragments, absolute and outside the project", "docs/guide.md", "docs/guide.md",
			"[u](https://x.io/features/a) [f](#features) [a](/features/a) [o](../../features/a)\n", "[u](https://x.io/features/a) [f](#features) [a](/features/a) [o](../../features/a)\n"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := rewriteText(t, c.oldRel, c.newRel, c.in, m)
			if string(got.content) != c.out {
				t.Fatalf("got %q, want %q", got.content, c.out)
			}
		})
	}
}

func TestLinkTextIsATokenAndItsDestinationIsALink(t *testing.T) {
	got := rewriteText(t, "README.md", "README.md", "[features/glazing](features/glazing/glazing.epic.md)\n", atelierMap())
	if want := "[vanadium/features/glazing](vanadium/features/glazing/glazing.epic.md)\n"; string(got.content) != want {
		t.Fatalf("got %q, want %q", got.content, want)
	}
	if len(got.rewrites) != 2 {
		t.Fatalf("rewrites %+v, want 2", got.rewrites)
	}
}

func TestBinaryIsANulInTheFirst8000Bytes(t *testing.T) {
	if !isBinary([]byte("ab\x00features/pottery")) {
		t.Fatal("NUL not seen")
	}
	late := make([]byte, 8001)
	for i := range late {
		late[i] = 'a'
	}
	late[8000] = 0
	if isBinary(late) {
		t.Fatal("NUL beyond the probe counted")
	}
}
