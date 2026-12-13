pub mod ast;
pub mod errors;
pub mod lexer;
pub mod parser;
pub mod serialize;
pub mod resolve;

use ast::Document;
use errors::YASLParseError;
use parser::Parser;
use std::fs;

pub fn loads(src: &str) -> Result<Document, YASLParseError> {
    let doc = Parser::new(src)?.parse_document()?;
    resolve::resolve(doc, ".")
}

pub fn dumps(doc: &Document) -> String {
    serialize::serialize(doc)
}

pub fn load_file(path: &str) -> Result<Document, Box<dyn std::error::Error>> {
    let src = fs::read_to_string(path)?;
    let doc = loads(&src)?;
    Ok(doc)
}