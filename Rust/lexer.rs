use crate::errors::YASLParseError;

#[derive(Debug, Clone, PartialEq)]
pub enum TokenKind {
    Word, String, Number, Bool, Null,
    Anchor, Reference, Include,
    LBrace, RBrace, LBracket, RBracket, Colon, Comma, Newline,
    EOF,
}

#[derive(Debug, Clone)]
pub struct Token {
    pub kind: TokenKind,
    pub value: String,
    pub line: usize,
    pub col: usize,
}

pub struct Lexer {
    src: Vec<char>,
    pos: usize,
    line: usize,
    col: usize,
}

impl Lexer {
    pub fn new(src: &str) -> Self {
        Lexer {
            src: src.chars().collect(),
            pos: 0,
            line: 1,
            col: 1,
        }
    }

    fn peek(&self, offset: usize) -> char {
        *self.src.get(self.pos + offset).unwrap_or(&'\0')
    }

    fn advance(&mut self) -> char {
        let c = self.peek(0);
        self.pos += 1;
        if c == '\n' {
            self.line += 1;
            self.col = 1;
        } else {
            self.col += 1;
        }
        c
    }

    fn error(&self, msg: &str) -> YASLParseError {
        YASLParseError { line: self.line, col: self.col, msg: msg.to_string() }
    }

    fn skip_ws_and_comments(&mut self) -> Result<(), YASLParseError> {
        loop {
            let c = self.peek(0);
            if c == ' ' || c == '\t' || c == '\r' {
                self.advance();
            } else if c == '>' && self.peek(1) == '>' {
                self.advance(); self.advance();
                loop {
                    if self.peek(0) == '\0' {
                        return Err(self.error("unterminated comment"));
                    }
                    if self.peek(0) == '<' && self.peek(1) == '<' {
                        self.advance(); self.advance();
                        break;
                    }
                    self.advance();
                }
            } else {
                break;
            }
        }
        Ok(())
    }

    pub fn tokenize(&mut self) -> Result<Vec<Token>, YASLParseError> {
        let mut tokens = Vec::new();
        loop {
            self.skip_ws_and_comments()?;
            if self.pos >= self.src.len() {
                tokens.push(Token { kind: TokenKind::EOF, value: "".to_string(), line: self.line, col: self.col });
                return Ok(tokens);
            }

            let c = self.peek(0);
            let line = self.line;
            let col = self.col;

            if c == '\n' {
                self.advance();
                tokens.push(Token { kind: TokenKind::Newline, value: "\n".to_string(), line, col });
                continue;
            }

            let tok = match c {
                '{' => { self.advance(); Token { kind: TokenKind::LBrace, value: "{".into(), line, col } }
                '}' => { self.advance(); Token { kind: TokenKind::RBrace, value: "}".into(), line, col } }
                '[' => { self.advance(); Token { kind: TokenKind::LBracket, value: "[".into(), line, col } }
                ']' => { self.advance(); Token { kind: TokenKind::RBracket, value: "]".into(), line, col } }
                ':' => { self.advance(); Token { kind: TokenKind::Colon, value: ":".into(), line, col } }
                ',' => { self.advance(); Token { kind: TokenKind::Comma, value: ",".into(), line, col } }
                '&' => {
                    self.advance();
                    let word = self.read_word();
                    Token { kind: TokenKind::Anchor, value: word, line, col }
                }
                '*' => {
                    self.advance();
                    let word = self.read_word();
                    Token { kind: TokenKind::Reference, value: word, line, col }
                }
                '@' => {
                    self.advance();
                    let _word = self.read_word();
                    self.skip_ws_and_comments()?;
                    if self.peek(0) != '"' { return Err(self.error("expected string after @include")); }
                    let path = self.read_string()?;
                    Token { kind: TokenKind::Include, value: path, line, col }
                }
                '"' | '\'' | '`' => {
                    let s = self.read_string()?;
                    Token { kind: TokenKind::String, value: s, line, col }
                }
                _ if c.is_ascii_digit() || c == '-' || c == '+' => {
                    let num = self.read_number();
                    Token { kind: TokenKind::Number, value: num, line, col }
                }
                _ if c.is_alphabetic() || c == '_' || c == '$' => {
                    let word = self.read_word();
                    let kind = match word.as_str() {
                        "true" | "false" => TokenKind::Bool,
                        "null" => TokenKind::Null,
                        _ => TokenKind::Word,
                    };
                    Token { kind, value: word, line, col }
                }
                _ => return Err(self.error(&format!("unexpected character '{}'", c))),
            };
            tokens.push(tok);
        }
    }

    fn read_word(&mut self) -> String {
        let mut word = String::new();
        while self.pos < self.src.len() {
            let c = self.peek(0);
            if c.is_alphanumeric() || c == '_' || c == '-' || c == '/' || c == '.' || c == '$' {
                word.push(self.advance());
            } else {
                break;
            }
        }
        word
    }

    fn read_string(&mut self) -> Result<String, YASLParseError> {
        let quote = self.advance(); // consume quote
        let mut s = String::new();
        while self.pos < self.src.len() {
            let c = self.peek(0);
            if c == quote {
                self.advance();
                return Ok(s);
            }
            if c == '\\' {
                self.advance();
                let esc = self.advance();
                match esc {
                    'n' => s.push('\n'),
                    't' => s.push('\t'),
                    'r' => s.push('\r'),
                    '\\' => s.push('\\'),
                    '"' => s.push('"'),
                    '\'' => s.push('\''),
                    _ => return Err(self.error("unknown escape character")),
                }
            } else {
                s.push(self.advance());
            }
        }
        Err(self.error("unterminated string"))
    }

    fn read_number(&mut self) -> String {
        let mut num = String::new();
        if self.peek(0) == '-' || self.peek(0) == '+' {
            num.push(self.advance());
        }
        while self.pos < self.src.len() {
            let c = self.peek(0);
            if c.is_ascii_alphanumeric() || c == '.' || c == '_' || c == '+' || c == '-' {
                // allow e+10
                if (c == '+' || c == '-') && !num.ends_with('e') && !num.ends_with('E') {
                    break;
                }
                num.push(self.advance());
            } else {
                break;
            }
        }
        num
    }
}