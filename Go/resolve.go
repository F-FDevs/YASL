package yasl

import (
	"os"
	"path/filepath"
	"strings"
)

func Resolve(doc *Document, baseDir string) (*Document, error) {
	expanded, err := expandIncludes(doc, baseDir, map[string]bool{})
	if err != nil {
		return nil, err
	}
	anchors := map[string]Node{}
	collectAnchors(expanded.Entries, anchors)
	replaceRefsDoc(expanded, anchors)
	expandEnvDoc(expanded)
	return expanded, nil
}

func expandIncludes(doc *Document, baseDir string, seen map[string]bool) (*Document, error) {
	abs, _ := filepath.Abs(baseDir)
	if seen[abs] {
		return nil, newError(0, 0, "include cycle detected")
	}
	nextSeen := map[string]bool{}
	for k, v := range seen {
		nextSeen[k] = v
	}
	nextSeen[abs] = true

	var out []Entry
	for _, e := range doc.Entries {
		if inc, ok := e.Value.(*IncludeNode); ok {
			full := filepath.Join(baseDir, inc.Path)
			data, err := os.ReadFile(full)
			if err != nil {
				return nil, newError(e.Line, e.Col, "include not found: "+full)
			}
			lex := NewLexer(string(data))
			tokens, err := lex.Tokenize()
			if err != nil {
				return nil, err
			}
			sub, err := NewParser(tokens).ParseDocument()
			if err != nil {
				return nil, err
			}
			exp, err := expandIncludes(sub, filepath.Dir(full), nextSeen)
			if err != nil {
				return nil, err
			}
			out = append(out, exp.Entries...)
		} else {
			if obj, ok := e.Value.(*ObjectNode); ok {
				subDoc := &Document{Entries: obj.Entries}
				exp, err := expandIncludes(subDoc, baseDir, map[string]bool{})
				if err != nil {
					return nil, err
				}
				obj.Entries = exp.Entries
			}
			out = append(out, e)
		}
	}
	return &Document{Entries: out, Comment: doc.Comment}, nil
}

func collectAnchors(entries []Entry, anchors map[string]Node) {
	for _, e := range entries {
		switch v := e.Value.(type) {
		case *AnchorNode:
			anchors[v.Name] = v.Value
		case *ObjectNode:
			collectAnchors(v.Entries, anchors)
		}
	}
}

func replaceRefsDoc(doc *Document, anchors map[string]Node) {
	for i := range doc.Entries {
		doc.Entries[i].Value = replaceRefs(doc.Entries[i].Value, anchors)
	}
}

func replaceRefs(node Node, anchors map[string]Node) Node {
	switch v := node.(type) {
	case *RefNode:
		if target, ok := anchors[v.Name]; ok {
			return target
		}
		return v
	case *AnchorNode:
		v.Value = replaceRefs(v.Value, anchors)
		return v
	case *ObjectNode:
		for i := range v.Entries {
			v.Entries[i].Value = replaceRefs(v.Entries[i].Value, anchors)
		}
		return v
	case *ArrayNode:
		for i := range v.Items {
			v.Items[i] = replaceRefs(v.Items[i], anchors)
		}
		return v
	}
	return node
}

func expandEnvDoc(doc *Document) {
	for i := range doc.Entries {
		doc.Entries[i].Value = expandEnv(doc.Entries[i].Value)
	}
}

func expandEnv(node Node) Node {
	switch v := node.(type) {
	case *StringNode:
		if v.Style != "`" {
			v.Value = expandEnvStr(v.Value)
		}
		return v
	case *ObjectNode:
		for i := range v.Entries {
			v.Entries[i].Value = expandEnv(v.Entries[i].Value)
		}
		return v
	case *ArrayNode:
		for i := range v.Items {
			v.Items[i] = expandEnv(v.Items[i])
		}
		return v
	}
	return node
}

func expandEnvStr(s string) string {
	var out strings.Builder
	runes := []rune(s)
	for i := 0; i < len(runes); i++ {
		if runes[i] == '$' && i+1 < len(runes) && runes[i+1] == '$' {
			out.WriteRune('$')
			i++
		} else if runes[i] == '$' && i+1 < len(runes) && runes[i+1] == '{' {
			j := i + 2
			for j < len(runes) && runes[j] != '}' {
				j++
			}
			if j < len(runes) {
				out.WriteString(os.Getenv(string(runes[i+2 : j])))
				i = j
			}
		} else if runes[i] == '$' && i+1 < len(runes) {
			j := i + 1
			for j < len(runes) && ((runes[j] >= 'A' && runes[j] <= 'Z') || (runes[j] >= 'a' && runes[j] <= 'z') || (runes[j] >= '0' && runes[j] <= '9') || runes[j] == '_') {
				j++
			}
			if j > i+1 {
				out.WriteString(os.Getenv(string(runes[i+1 : j])))
				i = j - 1
			} else {
				out.WriteRune(runes[i])
			}
		} else {
			out.WriteRune(runes[i])
		}
	}
	return out.String()
}


