package main

import (
	"strings"
)

type Line interface {
	Eval(vars *map[string]Expr)
}

type SumLine struct {
	exprs   []Expr
	out_var string
}

type ProductLine struct {
	exprs   []Expr
	out_var string
}

type Condition struct {
	expr        Expr
	true_lines  []Line
	false_lines []Line
}

func (condition Condition) Eval() {

}

func parse_line(line string) {
	parts := strings.Fields(line)

	switch parts[0] {

	}

}
