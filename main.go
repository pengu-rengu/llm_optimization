package main

import (
	"fmt"
	"strconv"
	"strings"
)

type Line interface {
	Eval()
}

type Expr interface {
	Eval()
}

type DeclareVar struct {
	name  string
	value Expr
}

func (declareVar DeclareVar) Eval() {
}

type FloatExpr struct {
	value float64
}

func (floatExpr FloatExpr) Eval() {
	fmt.Printf("float: %v\n", floatExpr.value)
}

type IntExpr struct {
	value int
}

func (intExpr IntExpr) Eval() {
	fmt.Printf("int: %v\n", intExpr.value)
}

func parse_line(line string) Line {
	line_trimmed := strings.TrimSpace(line)
	parts, _ := parse_parts(line_trimmed)

	switch parts[0] {
	case "var":
		expr := parse_num(parts[2])
		return DeclareVar{name: parts[1], value: expr}
	}

	return DeclareVar{name: "sdf", value: FloatExpr{value: 12.0}}
}

func parse_declare_var(parts []string, nested []bool) Line {
	return DeclareVar{parts[1], nil}
}

func parse_expr(expr_str string, is_nested bool) Expr {
	if !is_nested {
		return parse_num(expr_str)
	}
	return FloatExpr{value: 3.14}
}

func parse_num(expr_str string) Expr {
	if expr_str[len(expr_str)-1] == 'f' {
		expr_float_str := string(expr_str[:len(expr_str)-1])
		expr_float, _ := strconv.ParseFloat(expr_float_str, 64)
		return FloatExpr{value: expr_float}
	}
	expr_int, _ := strconv.Atoi(expr_str)
	return IntExpr{value: expr_int}
}

func main() {
	s := "12.2f"
	fmt.Println(s)
	expr := parse_num(s)
	expr.Eval()
}
