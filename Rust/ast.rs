#[derive(Debug, Clone, PartialEq)]
pub struct Entry {
    pub key: String,
    pub value: Option<Node>,
}

#[derive(Debug, Clone, PartialEq)]
pub enum Node {
    String(String),
    Int(i64),
    Float(f64),
    Bool(bool),
    Null,
    Object(Vec<Entry>),
    Array(Vec<Node>),
    Anchor(String, Box<Node>),
    Reference(String),
    Include(String),
}

#[derive(Debug, Clone, PartialEq)]
pub struct Document {
    pub entries: Vec<Entry>,
}