package yasl

import (
	"fmt"
	"strings"
)

const inlineThreshold = 60

func Serialize(doc *Document) string {
	var out strings.Builder
	if doc.Comment != "" {
		out.WriteString(">> " + doc.Comment + " <<\n")
	}
	out.WriteString(emitEntries(doc.Entries, 0))
	return out.String()
}

func emitEntries(entries []Entry, indent int) string {
	var out strings.Builder
	pad := strings.Repeat("  ", indent)
	maxKey := 0
	for _, e := range entries {
		if len(e.Key) > maxKey {
			maxKey = len(e.Key)
		}
	}
	for _, e := range entries {
		out.WriteString(emitEntry(e, indent, pad, maxKey))
	}
	return out.String()
}

func emitEntry(e Entry, indent int, pad string, keyLen int) string {
	var sb strings.Builder

	if inc, ok := e.Value.(*IncludeNode); ok {
		sb.WriteString(pad + "@include \"" + inc.Path + "\"")
		if e.Comment != "" {
			sb.WriteString("  >> " + e.Comment + " <<")
		}
		sb.WriteString("\n")
		return sb.String()
	}

	key := e.Key

	if anchor, ok := e.Value.(*AnchorNode); ok {
		if obj, ok := anchor.Value.(*ObjectNode); ok {
			sb.WriteString(pad + key + " &" + anchor.Name + " {\n")
			sb.WriteString(emitEntries(obj.Entries, indent+1))
			sb.WriteString(pad + "}\n")
			return sb.String()
		}
	}

	if obj, ok := e.Value.(*ObjectNode); ok {
		sb.WriteString(pad + key + " {\n")
		sb.WriteString(emitEntries(obj.Entries, indent+1))
		sb.WriteString(pad + "}\n")
		return sb.String()
	}

	val := emitValue(e.Value, indent, false)
	padLen := keyLen - len(key)
	if padLen < 1 {
		padLen = 1
	}
	line := pad + key + strings.Repeat(" ", padLen) + " : " + val
	if e.Comment != "" {
		line += "  >> " + e.Comment + " <<"
	}
	return line + "\n"
}

func emitValue(node Node, indent int, inline bool) string {
	switch v := node.(type) {
	case *StringNode:
		if v.Style == "bare" {
			return v.Value
		}
		return fmt.Sprintf("%q", v.Value)
	case *IntNode:
		return fmt.Sprintf("%d", v.Value)
	case *FloatNode:
		return fmt.Sprintf("%g", v.Value)
	case *BoolNode:
		if v.Value {
			return "true"
		}
		return "false"
	case *NullNode:
		return "null"
	case *AnchorNode:
		return "&" + v.Name + " " + emitValue(v.Value, indent, inline)
	case *RefNode:
		return "*" + v.Name
	case *IncludeNode:
		return fmt.Sprintf("@include %q", v.Path)
	case *ArrayNode:
		var parts []string
		for _, item := range v.Items {
			parts = append(parts, emitValue(item, indent, true))
		}
		return "[" + strings.Join(parts, ", ") + "]"
	case *ObjectNode:
		var parts []string
		for _, e := range v.Entries {
			parts = append(parts, e.Key+": "+emitValue(e.Value, indent, true))
		}
		return "{" + strings.Join(parts, ", ") + "}"
	}
	return "null"
}

