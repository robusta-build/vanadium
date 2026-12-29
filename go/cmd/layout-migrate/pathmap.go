package main

import "strings"

// pathMap maps the paths a run moved to their new place.
type pathMap struct {
	name                              string
	entries                           map[string]bool
	featuresMoved, ulMoved, yamlMoved bool
}

const (
	featuresDir = "features"
	rootUL      = "ubiquitous-language.md"
	rootYAML    = "vanadium.yaml"
	vanadiumDir = "vanadium"
	movedYAML   = "vanadium/vanadium.yaml"
	domainsPath = "vanadium/ddd/domains.md"
	ulDir       = "vanadium/ubiquitous-language"
)

func newPathMap(name string, entries []string, featuresMoved, ulMoved, yamlMoved bool) pathMap {
	m := pathMap{name: name, entries: map[string]bool{}, featuresMoved: featuresMoved, ulMoved: ulMoved, yamlMoved: yamlMoved}
	for _, e := range entries {
		m.entries[e] = true
	}
	return m
}

func (m pathMap) ulPath() string { return ulDir + "/" + m.name + ".ul.md" }

func (m pathMap) moved() int {
	n := 0
	for _, b := range []bool{m.featuresMoved, m.ulMoved, m.yamlMoved} {
		if b {
			n++
		}
	}
	return n
}

// mapPath gives the new place of a project path when it equals or lies under a moved path.
func (m pathMap) mapPath(p string) (string, bool) {
	switch {
	case m.featuresMoved && (p == featuresDir || strings.HasPrefix(p, featuresDir+"/")):
		return vanadiumDir + "/" + p, true
	case m.ulMoved && p == rootUL:
		return m.ulPath(), true
	case m.yamlMoved && p == rootYAML:
		return movedYAML, true
	}
	return p, false
}

// oldPath gives the place a file held before the run.
func (m pathMap) oldPath(p string) string {
	switch {
	case m.featuresMoved && strings.HasPrefix(p, vanadiumDir+"/"+featuresDir+"/"):
		return strings.TrimPrefix(p, vanadiumDir+"/")
	case m.ulMoved && p == m.ulPath():
		return rootUL
	case m.yamlMoved && p == movedYAML:
		return rootYAML
	}
	return p
}
