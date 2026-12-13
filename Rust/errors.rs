use std::fmt;

#[derive(Debug)]
pub struct YASLParseError {
    pub line: usize,
    pub col: usize,
    pub msg: String,
}

impl fmt::Display for YASLParseError {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        write!(f, "line {}, col {}: {}", self.line, self.col, self.msg)
    }
}

impl std::error::Error for YASLParseError {}