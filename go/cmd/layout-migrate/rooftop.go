package main

import (
	"bytes"
	"strings"
)

// keyChange is a rooftop.yaml key rewritten from old to new, or left holding old when new is empty.
type keyChange struct{ key, old, new string }

type rooftopResult struct {
	content       []byte
	changes, left []keyChange
}

const (
	featuresKey = "features"
	ulKey       = "ubiquitousLanguage"
	rooftopFile = "rooftop.yaml"
)

// rewriteRooftop rewrites the features key and the context ubiquitousLanguage key of rooftop.yaml, line by line.
func rewriteRooftop(content []byte, m pathMap) rooftopResult {
	var res rooftopResult
	var out bytes.Buffer
	inContext := false
	for _, line := range bytes.SplitAfter(content, []byte("\n")) {
		body := strings.TrimRight(string(line), "\r\n")
		trimmed := strings.TrimLeft(body, " \t")
		if body != "" && trimmed == body && !strings.HasPrefix(body, "#") {
			rest, ok := strings.CutPrefix(body, "context:")
			rest = strings.TrimSpace(rest)
			inContext = ok && (rest == "" || strings.HasPrefix(rest, "#"))
		}
		var key string
		var at int
		switch {
		case strings.HasPrefix(body, featuresKey+":"):
			key, at = featuresKey, len(featuresKey)+1
		case inContext && trimmed != body && strings.HasPrefix(trimmed, ulKey+":"):
			key, at = ulKey, len(body)-len(trimmed)+len(ulKey)+1
		}
		if key == "" {
			out.Write(line)
			continue
		}
		start, end := valueSpan(body, at)
		value := body[start:end]
		newValue, state := m.rooftopValue(key, value)
		switch state {
		case valueRewritten:
			res.changes = append(res.changes, keyChange{key: key, old: value, new: newValue})
			out.WriteString(body[:start] + newValue + string(line[end:]))
			continue
		case valueLeft:
			res.left = append(res.left, keyChange{key: key, old: value})
		}
		out.Write(line)
	}
	res.content = out.Bytes()
	return res
}

func valueSpan(body string, at int) (int, int) {
	for at < len(body) && (body[at] == ' ' || body[at] == '\t') {
		at++
	}
	if at < len(body) && (body[at] == '"' || body[at] == '\'') {
		if end := strings.IndexByte(body[at+1:], body[at]); end >= 0 {
			return at + 1, at + 1 + end
		}
	}
	end := len(body)
	for _, c := range []string{" #", "\t#"} {
		if k := strings.Index(body[at:], c); k >= 0 && at+k < end {
			end = at + k
		}
	}
	return at, len(strings.TrimRight(body[:end], " \t"))
}

type valueState int

const (
	valueKept valueState = iota
	valueRewritten
	valueLeft
)

func (m pathMap) rooftopValue(key, value string) (string, valueState) {
	dot, bare := "", value
	if v, ok := strings.CutPrefix(value, "./"); ok {
		dot, bare = "./", v
	}
	var old, current []string
	var moved bool
	var newPath string
	if key == featuresKey {
		old, current, moved = []string{featuresDir, featuresDir + "/"}, []string{vanadiumDir + "/" + featuresDir, vanadiumDir + "/" + featuresDir + "/"}, m.featuresMoved
		newPath = vanadiumDir + "/" + bare
	} else {
		old, current, moved = []string{rootUL}, []string{m.ulPath()}, m.ulMoved
		newPath = m.ulPath()
	}
	switch {
	case contains(current, bare):
		return "", valueKept
	case contains(old, bare) && moved:
		return dot + newPath, valueRewritten
	}
	return "", valueLeft
}

func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}
