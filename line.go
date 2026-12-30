package main

import ()

type Line interface {
	Eval()
}

type DeclareVar struct {
	name  string
	value Expr
}

type MutateVar struct {
	name  string
	value Expr
}

func (declareVar DeclareVar) Eval() {
}

type Condition struct {
	expr        Expr
	true_lines  []Line
	false_lines []Line
}

func (condition Condition) Eval() {

}

func parse_line(line string) Line {
	parts, _ := parse_parts(line)

	switch parts[0] {
	case "var":
		expr := parse_expr(parts[2])
		return DeclareVar{name: parts[1], value: expr}
	case "if":
		expr := parse_expr(parts[2])
		return Condition{expr: expr, true_lines: nil, false_lines: nil}
	}

	return DeclareVar{name: "sdf", value: FloatExpr{value: 12.0}}
}
