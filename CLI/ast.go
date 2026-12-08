package main

type Node interface {
	GetLine() int
	GetCol() int
}

type BaseNode struct {
	Line int
	Col  int
}

func (b BaseNode) GetLine() int { return b.Line }
func (b BaseNode) GetCol() int  { return b.Col }

type StringNode struct {
	BaseNode
	Value string
	Style string
}

type IntNode struct {
	BaseNode
	Value int
}

type FloatNode struct {
	BaseNode
	Value float64
}

type BoolNode struct {
	BaseNode
	Value bool
}

type NullNode struct{ BaseNode }

type AnchorNode struct {
	BaseNode
	Name  string
	Value Node
}

type RefNode struct {
	BaseNode
	Name string
}

type IncludeNode struct {
	BaseNode
	Path string
}

type ArrayNode struct {
	BaseNode
	Items []Node
}

type ObjectNode struct {
	BaseNode
	Entries []Entry
}

type Entry struct {
	Key      string
	KeyStyle string
	Value    Node
	Comment  string
	Line     int
	Col      int
}

type Document struct {
	Entries []Entry
	Comment string
}