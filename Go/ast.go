package yasl

type Node interface {
	isNode()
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

type StringNode struct {
	Value string
	Style string
	Line  int
	Col   int
}
func (*StringNode) isNode() {}

type IntNode struct {
	Value int64
	Line  int
	Col   int
}
func (*IntNode) isNode() {}

type FloatNode struct {
	Value float64
	Line  int
	Col   int
}
func (*FloatNode) isNode() {}

type BoolNode struct {
	Value bool
	Line  int
	Col   int
}
func (*BoolNode) isNode() {}

type NullNode struct {
	Line int
	Col  int
}
func (*NullNode) isNode() {}

type ArrayNode struct {
	Items []Node
	Line  int
	Col   int
}
func (*ArrayNode) isNode() {}

type ObjectNode struct {
	Entries []Entry
	Line    int
	Col     int
}
func (*ObjectNode) isNode() {}

type AnchorNode struct {
	Name  string
	Value Node
	Line  int
	Col   int
}
func (*AnchorNode) isNode() {}

type RefNode struct {
	Name string
	Line int
	Col  int
}
func (*RefNode) isNode() {}

type IncludeNode struct {
	Path string
	Line int
	Col  int
}
func (*IncludeNode) isNode() {}

