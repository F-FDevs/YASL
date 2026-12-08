package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Parser struct {
	src         string
	pos         int
	line        int
	col         int
	lastComment string
}

func NewParser(src string) *Parser {
	return &Parser{src: src, pos: 0, line: 1, col: 1}
}

func (p *Parser) peek(n int) byte {
	if p.pos+n >= len(p.src) {
		return 0
	}
	return p.src[p.pos+n]
}

func (p *Parser) advance() byte {
	c := p.src[p.pos]
	p.pos++
	if c == '\n' {
		p.line++
		p.col = 1
	} else {
		p.col++
	}
	return c
}

func (p *Parser) skipWhitespace() {
	for p.pos < len(p.src) {
		c := p.peek(0)
		if c == ' ' || c == '\t' || c == '\r' || c == '\n' {
			p.advance()
		} else if c == '>' && p.peek(1) == '>' {
			p.readComment()
		} else {
			break
		}
	}
}

func (p *Parser) readComment() {
	p.advance(); p.advance() // >>
	start := p.pos
	for p.pos < len(p.src) {
		if p.peek(0) == '<' && p.peek(1) == '<' {
			p.lastComment = strings.TrimSpace(p.src[start:p.pos])
			p.advance(); p.advance() // <<
			return
		}
		p.advance()
	}
}

func (p *Parser) ParseDocument() Document {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("Error: Syntax error in YASL file near line %d, col %d.\n", p.line, p.col)
			os.Exit(1)
		}
	}()
	entries := p.parseEntries(false)
	return Document{Entries: entries, Comment: p.lastComment}
}

func (p *Parser) parseEntries(isBlock bool) []Entry {
	var entries []Entry
	for p.pos < len(p.src) {
		p.skipWhitespace()
		if p.pos >= len(p.src) || (isBlock && p.peek(0) == '}') {
			break
		}
		entry := p.parseEntry()
		if entry.Key != "" || entry.Value != nil {
			entries = append(entries, entry)
		}
	}
	return entries
}

func (p *Parser) parseEntry() Entry {
	line, col := p.line, p.col
	comment := p.lastComment
	p.lastComment = ""

	// Read Key
	var key strings.Builder
	for p.pos < len(p.src) {
		c := p.peek(0)
		if c == ':' || c == '{' || c == ' ' || c == '\n' || c == '\t' {
			break
		}
		key.WriteByte(p.advance())
	}
	p.skipWhitespace()

	if p.peek(0) == '{' {
		p.advance() // {
		objEntries := p.parseEntries(true)
		if p.peek(0) == '}' {
			p.advance() // }
		} else {
			fmt.Printf("Error: Missing closing '}' for block '%s' near line %d\n", key.String(), line)
			os.Exit(1)
		}
		return Entry{Key: key.String(), Value: &ObjectNode{Entries: objEntries}, Comment: comment, Line: line, Col: col}
	}

	if p.peek(0) == ':' {
		p.advance() // :
		p.skipWhitespace()
		val := p.parseValue()
		return Entry{Key: key.String(), Value: val, Comment: comment, Line: line, Col: col}
	}

	return Entry{Key: key.String(), Value: &NullNode{}, Comment: comment, Line: line, Col: col}
}

func (p *Parser) parseValue() Node {
	line, col := p.line, p.col
	c := p.peek(0)

	if c == '"' || c == '\'' || c == '`' {
		quote := p.advance()
		var buf strings.Builder
		for p.pos < len(p.src) && p.peek(0) != quote {
			buf.WriteByte(p.advance())
		}
		if p.pos >= len(p.src) {
			fmt.Printf("Error: Unterminated string near line %d, col %d\n", line, col)
			os.Exit(1)
		}
		p.advance() // closing quote
		return &StringNode{BaseNode: BaseNode{line, col}, Value: buf.String(), Style: string(quote)}
	}

	if c == '[' {
		p.advance()
		var items []Node
		for p.pos < len(p.src) {
			p.skipWhitespace()
			if p.peek(0) == ']' {
				break
			}
			items = append(items, p.parseValue())
			p.skipWhitespace()
			if p.peek(0) == ',' {
				p.advance()
			}
		}
		if p.peek(0) == ']' {
			p.advance() // ]
		} else {
			fmt.Printf("Error: Missing closing ']' for array near line %d, col %d\n", line, col)
			os.Exit(1)
		}
		return &ArrayNode{BaseNode: BaseNode{line, col}, Items: items}
	}

	if c == '&' {
		p.advance()
		name := p.readWord()
		p.skipWhitespace()
		val := p.parseValue()
		return &AnchorNode{BaseNode: BaseNode{line, col}, Name: name, Value: val}
	}

	if c == '*' {
		p.advance()
		return &RefNode{BaseNode: BaseNode{line, col}, Name: p.readWord()}
	}

	// Bare word or number
	word := p.readWord()
	if word == "true" {
		return &BoolNode{BaseNode{line, col}, true}
	}
	if word == "false" {
		return &BoolNode{BaseNode{line, col}, false}
	}
	if word == "null" {
		return &NullNode{BaseNode{line, col}}
	}

	if i, err := strconv.Atoi(word); err == nil {
		return &IntNode{BaseNode{line, col}, i}
	}
	if f, err := strconv.ParseFloat(word, 64); err == nil {
		return &FloatNode{BaseNode{line, col}, f}
	}

	return &StringNode{BaseNode: BaseNode{line, col}, Value: word, Style: "bare"}
}

func (p *Parser) readWord() string {
	start := p.pos
	for p.pos < len(p.src) {
		c := p.peek(0)
		if c == ' ' || c == '\n' || c == '\t' || c == ',' || c == ']' || c == '}' {
			break
		}
		p.advance()
	}
	return p.src[start:p.pos]
}

// Helper for flatten command
func flattenEntries(entries []Entry, prefix string) map[string]string {
	result := make(map[string]string)
	for _, e := range entries {
		key := e.Key
		if prefix != "" {
			key = prefix + "." + e.Key
		}
		
		if obj, ok := e.Value.(*ObjectNode); ok {
			subMap := flattenEntries(obj.Entries, key)
			for k, v := range subMap {
				result[k] = v
			}
		} else {
			result[key] = stringifyNode(e.Value)
		}
	}
	return result
}