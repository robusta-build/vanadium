package main

import (
	"fmt"
	"sort"
	"strings"
)

type leftItem struct {
	path string
	line int
	text string
}

// report is the stdout of a run that moved: one section per kind of item, in the order of the CLI API.
type report struct {
	moved, written, kept, untracked, rewritten, code, rooftop []string
	left                                                      []leftItem
	movedCount, filesRewritten                                int
}

func (r report) String() string {
	var b strings.Builder
	section := func(label string, items []string) {
		for _, item := range items {
			b.WriteString(label + " " + item + "\n")
		}
	}
	section("moved", r.moved)
	section("written", r.written)
	section("kept", r.kept)
	section("untracked", r.untracked)
	section("rewritten", r.rewritten)
	section("code", r.code)
	section("rooftop", r.rooftop)
	sort.SliceStable(r.left, func(i, j int) bool {
		if r.left[i].path != r.left[j].path {
			return r.left[i].path < r.left[j].path
		}
		return r.left[i].line < r.left[j].line
	})
	for _, l := range r.left {
		b.WriteString("left " + l.text + "\n")
	}
	fmt.Fprintf(&b, "done: %d moved, %d files rewritten, nothing committed\n", r.movedCount, r.filesRewritten)
	return b.String()
}
