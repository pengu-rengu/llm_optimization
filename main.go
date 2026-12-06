package main

import "fmt"

type Line interface {
	Eval()
}

type Expr interface {
	Eval()
}

type AssignVar struct {
	name  string
	value Expr
}

type FloatExpr struct {
	value float64
}

func main() {
	s := "(asdf (a b c) asdf)"
	fmt.Println(s)
	parse_parts(s)
}
