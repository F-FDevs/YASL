package yasl

import (
	"strconv"
	"strings"
)

type TokenKind string

const (
	TokWord      TokenKind = "WORD"
	TokString    TokenKind = "STRING"
	TokNumber    TokenKind = "NUMBER"
	TokBool      TokenKind = "BOOL"
	TokNull      TokenKind = "NULL"
	TokAnchor    TokenKind = "ANCHOR"
	TokRef       TokenKind = "REF"
	TokInclude   TokenKind = "INCLUDE"
	TokLBrace    TokenKind = "{"
	TokRBrace    TokenKind = "}"
	TokLBracket  TokenKind = "["
	TokRBracket  TokenKind = "]"
	TokColon     TokenKind = ":"
	TokComma     TokenKind = ","
	TokNewline   TokenKind = "NEWLINE"
	TokEOF       TokenKind = "EOF"
)

type Token struct {
	Kind    TokenKind
	StrVal  string
	IntVal  int64
	FltVal  float64
	BoolVal bool
	Style   string
	Line    int
	Col     int
	Comment string
}

type Lexer struct {
	src         []rune
	pos         int
	line        int
	col         int
	lastComment string
}

func NewLexer(src string) *Lexer {
	return &Lexer{src: []rune(src), line: 1, col: 1}
}

func (l *Lexer) peek(offset int) rune {
	i := l.pos + offset
	if i >= len(l.src) {
		return 0
	}
	return l.src[i]
}

func (l *Lexer) advance() rune {
	c := l.src[l.pos]
	l.pos++
	if c == '\n' {
		l.line++
		l.col = 1
	} else {
		l.col++
	}
	return c
}

func (l *Lexer) skipWsAndComments() error {
	for l.pos < len(l.src) {
		c := l.peek(0)
		if c == ' ' || c == '\t' || c == '\r' {
			l.advance()
		} else if c == '>' && l.peek(1) == '>' {
			if err := l.readComment(); err != nil {
				return err
			}
		} else {
			break
		}
	}
	return nil
}

func (l *Lexer) readComment() error {
	sl, sc := l.line, l.col
	l.advance(); l.advance()
	var buf strings.Builder
	for l.pos < len(l.src) {
		if l.peek(0) == '<' && l.peek(1) == '<' {
			l.advance(); l.advance()
			l.lastComment = strings.TrimSpace(buf.String())
			return nil
		}
		buf.WriteRune(l.advance())
	}
	return newError(sl, sc, "unterminated comment")
}

func (l *Lexer) Tokenize() ([]Token, error) {
	var tokens []Token
	for {
		if err := l.skipWsAndComments(); err != nil {
			return nil, err
		}
		if l.pos >= len(l.src) {
			tokens = append(tokens, Token{Kind: TokEOF, Line: l.line, Col: l.col})
			return tokens, nil
		}
		c := l.peek(0)
		line, col := l.line, l.col
		if c == '\n' {
			l.advance()
			tokens = append(tokens, Token{Kind: TokNewline, Line: line, Col: col, Comment: l.lastComment})
			l.lastComment = ""
			continue
		}
		tok, err := l.nextToken()
		if err != nil {
			return nil, err
		}
		tok.Comment = l.lastComment
		l.lastComment = ""
		tokens = append(tokens, tok)
	}
}

func (l *Lexer) nextToken() (Token, error) {
	c := l.peek(0)
	line, col := l.line, l.col

	switch c {
	case '{':
		l.advance()
		return Token{Kind: TokLBrace, Line: line, Col: col}, nil
	case '}':
		l.advance()
		return Token{Kind: TokRBrace, Line: line, Col: col}, nil
	case '[':
		l.advance()
		return Token{Kind: TokLBracket, Line: line, Col: col}, nil
	case ']':
		l.advance()
		return Token{Kind: TokRBracket, Line: line, Col: col}, nil
	case ':':
		l.advance()
		return Token{Kind: TokColon, Line: line, Col: col}, nil
	case ',':
		l.advance()
		return Token{Kind: TokComma, Line: line, Col: col}, nil
	case '&':
		l.advance()
		return Token{Kind: TokAnchor, StrVal: l.readBareWord(), Line: line, Col: col}, nil
	case '*':
		l.advance()
		return Token{Kind: TokRef, StrVal: l.readBareWord(), Line: line, Col: col}, nil
	case '@':
		l.advance()
		word := l.readBareWord()
		if word != "include" {
			return Token{}, newError(line, col, "unknown directive '@"+word+"'")
		}
		if err := l.skipWsAndComments(); err != nil {
			return Token{}, err
		}
		tok, err := l.readString('"')
		if err != nil {
			return Token{}, err
		}
		tok.Kind = TokInclude
		return tok, nil
	case '"':
		return l.readString('"')
	case '\'':
		return l.readString('\'')
	case '`':
		return l.readRawString()
	}

	if c == '+' || c == '-' || (c >= '0' && c <= '9') {
		return l.readNumber()
	}
	if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || c == '_' || c == '$' {
		word := l.readBareWord()
		if word == "true" {
			return Token{Kind: TokBool, BoolVal: true, Line: line, Col: col}, nil
		}
		if word == "false" {
			return Token{Kind: TokBool, BoolVal: false, Line: line, Col: col}, nil
		}
		if word == "null" {
			return Token{Kind: TokNull, Line: line, Col: col}, nil
		}
		return Token{Kind: TokWord, StrVal: word, Line: line, Col: col}, nil
	}

	return Token{}, newError(line, col, "unexpected character '"+string(c)+"'")
}

func (l *Lexer) readBareWord() string {
	var sb strings.Builder
	for l.pos < len(l.src) {
		c := l.peek(0)
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') ||
			c == '_' || c == '-' || c == '/' || c == '.' || c == '$' {
			sb.WriteRune(l.advance())
		} else {
			break
		}
	}
	return sb.String()
}

func (l *Lexer) readString(quote rune) (Token, error) {
	line, col := l.line, l.col
	l.advance()
	var sb strings.Builder
	for l.pos < len(l.src) {
		c := l.peek(0)
		if c == quote {
			l.advance()
			return Token{Kind: TokString, StrVal: sb.String(), Style: string(quote), Line: line, Col: col}, nil
		}
		if c == '\\' {
			l.advance()
			esc := l.advance()
			switch esc {
			case 'n': sb.WriteRune('\n')
			case 't': sb.WriteRune('\t')
			case 'r': sb.WriteRune('\r')
			case '\\': sb.WriteRune('\\')
			case '"': sb.WriteRune('"')
			case '\'': sb.WriteRune('\'')
			default: return Token{}, newError(l.line, l.col, "unknown escape")
			}
		} else {
			sb.WriteRune(l.advance())
		}
	}
	return Token{}, newError(line, col, "unterminated string")
}

func (l *Lexer) readRawString() (Token, error) {
	line, col := l.line, l.col
	l.advance()
	var sb strings.Builder
	for l.pos < len(l.src) {
		c := l.peek(0)
		if c == '`' {
			l.advance()
			return Token{Kind: TokString, StrVal: sb.String(), Style: "`", Line: line, Col: col}, nil
		}
		sb.WriteRune(l.advance())
	}
	return Token{}, newError(line, col, "unterminated raw string")
}

func (l *Lexer) readNumber() (Token, error) {
	line, col := l.line, l.col
	var sb strings.Builder
	if l.peek(0) == '+' || l.peek(0) == '-' {
		sb.WriteRune(l.advance())
	}
	for l.pos < len(l.src) {
		c := l.peek(0)
		if (c >= '0' && c <= '9') || c == '.' || c == '_' || c == 'e' || c == 'E' {
			sb.WriteRune(l.advance())
		} else {
			break
		}
	}
	text := strings.ReplaceAll(sb.String(), "_", "")
	if strings.ContainsAny(text, ".eE") {
		f, err := strconv.ParseFloat(text, 64)
		if err != nil {
			return Token{}, newError(line, col, "invalid float")
		}
		return Token{Kind: TokNumber, FltVal: f, Style: "float", Line: line, Col: col}, nil
	}
	n, err := strconv.ParseInt(text, 10, 64)
	if err != nil {
		return Token{}, newError(line, col, "invalid int")
	}
	return Token{Kind: TokNumber, IntVal: n, Style: "int", Line: line, Col: col}, nil
}

