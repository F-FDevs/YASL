package yasl

type Parser struct {
	tokens []Token
	i      int
}

func NewParser(tokens []Token) *Parser {
	return &Parser{tokens: tokens}
}

func (p *Parser) peek() Token {
	return p.tokens[p.i]
}

func (p *Parser) advance() Token {
	tok := p.tokens[p.i]
	p.i++
	return tok
}

func (p *Parser) expect(kind TokenKind) (Token, error) {
	tok := p.peek()
	if tok.Kind != kind {
		return Token{}, newError(tok.Line, tok.Col, "expected "+string(kind)+", got "+string(tok.Kind))
	}
	return p.advance(), nil
}

func (p *Parser) skipSeparators() {
	for p.peek().Kind == TokNewline || p.peek().Kind == TokComma {
		p.advance()
	}
}

func (p *Parser) ParseDocument() (*Document, error) {
	doc := &Document{}
	
	// Capture root comment if it's attached to the first token or newline
	if p.peek().Comment != "" {
		doc.Comment = p.peek().Comment
		p.tokens[p.i].Comment = ""
	}

	p.skipSeparators()
	entries, err := p.parseEntriesUntil(TokEOF)
	if err != nil {
		return nil, err
	}
	doc.Entries = entries
	return doc, nil
}

func (p *Parser) parseEntriesUntil(end TokenKind) ([]Entry, error) {
	var entries []Entry
	for p.peek().Kind != end {
		p.skipSeparators()
		if p.peek().Kind == end {
			break
		}
		e, err := p.parseEntry()
		if err != nil {
			return nil, err
		}
		entries = append(entries, e)
	}
	return entries, nil
}

func (p *Parser) parseEntry() (Entry, error) {
	tok := p.advance()
	line, col, comment := tok.Line, tok.Col, tok.Comment

	if tok.Kind == TokInclude {
		return Entry{Value: &IncludeNode{Path: tok.StrVal, Line: line, Col: col}, Comment: comment, Line: line, Col: col}, nil
	}

	if tok.Kind == TokWord || tok.Kind == TokString {
		key := tok.StrVal
		style := tok.Style
		if style == "" {
			style = "bare"
		}

		if p.peek().Kind == TokLBrace {
			p.advance()
			entries, err := p.parseEntriesUntil(TokRBrace)
			if err != nil {
				return Entry{}, err
			}
			if _, err := p.expect(TokRBrace); err != nil {
				return Entry{}, err
			}
			return Entry{Key: key, KeyStyle: style, Value: &ObjectNode{Entries: entries, Line: line, Col: col}, Comment: comment, Line: line, Col: col}, nil
		}

		if _, err := p.expect(TokColon); err != nil {
			return Entry{}, err
		}
		val, err := p.parseValue()
		if err != nil {
			return Entry{}, err
		}
		return Entry{Key: key, KeyStyle: style, Value: val, Comment: comment, Line: line, Col: col}, nil
	}

	return Entry{}, newError(line, col, "expected key or @include")
}

func (p *Parser) parseValue() (Node, error) {
	tok := p.advance()
	switch tok.Kind {
	case TokLBrace:
		entries, err := p.parseEntriesUntil(TokRBrace)
		if err != nil {
			return nil, err
		}
		if _, err := p.expect(TokRBrace); err != nil {
			return nil, err
		}
		return &ObjectNode{Entries: entries, Line: tok.Line, Col: tok.Col}, nil
	case TokLBracket:
		var items []Node
		for {
			p.skipSeparators()
			if p.peek().Kind == TokRBracket {
				break
			}
			item, err := p.parseValue()
			if err != nil {
				return nil, err
			}
			items = append(items, item)
		}
		p.advance()
		return &ArrayNode{Items: items, Line: tok.Line, Col: tok.Col}, nil
	case TokString:
		return &StringNode{Value: tok.StrVal, Style: tok.Style, Line: tok.Line, Col: tok.Col}, nil
	case TokNumber:
		if tok.Style == "float" {
			return &FloatNode{Value: tok.FltVal, Line: tok.Line, Col: tok.Col}, nil
		}
		return &IntNode{Value: tok.IntVal, Line: tok.Line, Col: tok.Col}, nil
	case TokBool:
		return &BoolNode{Value: tok.BoolVal, Line: tok.Line, Col: tok.Col}, nil
	case TokNull:
		return &NullNode{Line: tok.Line, Col: tok.Col}, nil
	case TokAnchor:
		val, err := p.parseValue()
		if err != nil {
			return nil, err
		}
		return &AnchorNode{Name: tok.StrVal, Value: val, Line: tok.Line, Col: tok.Col}, nil
	case TokRef:
		return &RefNode{Name: tok.StrVal, Line: tok.Line, Col: tok.Col}, nil
	case TokWord:
		return &StringNode{Value: tok.StrVal, Style: "bare", Line: tok.Line, Col: tok.Col}, nil
	default:
		return nil, newError(tok.Line, tok.Col, "expected value")
	}
}
