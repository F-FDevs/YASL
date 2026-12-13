use crate::ast::*;
use crate::errors::YASLParseError;
use crate::lexer::{Lexer, Token, TokenKind};

pub struct Parser {
    tokens: Vec<Token>,
    pos: usize,
}

impl Parser {
    pub fn new(src: &str) -> Result<Self, YASLParseError> {
        let tokens = Lexer::new(src).tokenize()?;
        Ok(Parser { tokens, pos: 0 })
    }

    fn peek(&self) -> &Token {
        &self.tokens[self.pos]
    }

    fn advance(&mut self) -> Token {
        let tok = self.tokens[self.pos].clone();
        self.pos += 1;
        tok
    }

    fn expect(&mut self, kind: TokenKind) -> Result<Token, YASLParseError> {
        let tok = self.peek().clone();
        if tok.kind != kind {
            return Err(YASLParseError {
                line: tok.line, col: tok.col,
                msg: format!("expected {:?}, got {:?}", kind, tok.kind),
            });
        }
        Ok(self.advance())
    }

    fn skip_separators(&mut self) {
        while self.peek().kind == TokenKind::Newline || self.peek().kind == TokenKind::Comma {
            self.advance();
        }
    }

    pub fn parse_document(&mut self) -> Result<Document, YASLParseError> {
        let entries = self.parse_entries_until(TokenKind::EOF)?;
        Ok(Document { entries })
    }

    fn parse_entries_until(&mut self, end_kind: TokenKind) -> Result<Vec<Entry>, YASLParseError> {
        let mut entries = Vec::new();
        loop {
            self.skip_separators();
            if self.peek().kind == end_kind { break; }
            entries.push(self.parse_entry()?);
        }
        Ok(entries)
    }

    fn parse_entry(&mut self) -> Result<Entry, YASLParseError> {
        let tok = self.advance();
        
        if tok.kind == TokenKind::Include {
            return Ok(Entry { key: "".into(), value: Some(Node::Include(tok.value)) });
        }

        if tok.kind == TokenKind::Word || tok.kind == TokenKind::String {
            let key = tok.value;
            
            if self.peek().kind == TokenKind::LBrace {
                self.advance(); // {
                let entries = self.parse_entries_until(TokenKind::RBrace)?;
                self.expect(TokenKind::RBrace)?; // }
                return Ok(Entry { key, value: Some(Node::Object(entries)) });
            }

            self.expect(TokenKind::Colon)?;
            let val = self.parse_value()?;
            Ok(Entry { key, value: Some(val) })
        } else {
            Err(YASLParseError { line: tok.line, col: tok.col, msg: "expected key".into() })
        }
    }

    fn parse_value(&mut self) -> Result<Node, YASLParseError> {
        let tok = self.advance();
        match tok.kind {
            TokenKind::LBrace => {
                let entries = self.parse_entries_until(TokenKind::RBrace)?;
                self.expect(TokenKind::RBrace)?;
                Ok(Node::Object(entries))
            }
            TokenKind::LBracket => {
                let mut items = Vec::new();
                loop {
                    self.skip_separators();
                    if self.peek().kind == TokenKind::RBracket { break; }
                    items.push(self.parse_value()?);
                }
                self.expect(TokenKind::RBracket)?;
                Ok(Node::Array(items))
            }
            TokenKind::String => Ok(Node::String(tok.value)),
            TokenKind::Number => {
                if tok.value.contains('.') || tok.value.contains('e') || tok.value.contains('E') {
                    Ok(Node::Float(tok.value.parse().unwrap_or(0.0)))
                } else {
                    Ok(Node::Int(tok.value.parse().unwrap_or(0)))
                }
            }
            TokenKind::Bool => Ok(Node::Bool(tok.value == "true")),
            TokenKind::Null => Ok(Node::Null),
            TokenKind::Anchor => {
                let val = self.parse_value()?;
                Ok(Node::Anchor(tok.value, Box::new(val)))
            }
            TokenKind::Reference => Ok(Node::Reference(tok.value)),
            TokenKind::Word => Ok(Node::String(tok.value)), // bare string
            _ => Err(YASLParseError { line: tok.line, col: tok.col, msg: "expected value".into() }),
        }
    }
}