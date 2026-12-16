package main

import "fmt"

func main() {
	src := `>> app config <<
name    : myapp
port    : 8080
debug   : true

defaults : &base {
  timeout : 30
}

prod : *base
`
	tokens, err := NewLexer(src).Tokenize()
	if err != nil {
		panic(err)
	}
	doc, err := NewParser(tokens).ParseDocument()
	if err != nil {
		panic(err)
	}
	doc, err = Resolve(doc, ".")
	if err != nil {
		panic(err)
	}
	fmt.Println(Serialize(doc))
}