package main

import (
	"strconv"
)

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

func parse_num(expr_str string) Expr {
	if expr_str[len(expr_str)-1] == 'f' {
		expr_float_str := string(expr_str[:len(expr_str)-1])
		expr_float, _ := strconv.ParseFloat(expr_float_str, 64)
		return FloatExpr{value: expr_float}
	}
	expr_int, _ := strconv.Atoi(expr_str)
	return IntExpr{value: expr_int}
}

func parse_expr(expr_str string, is_nested bool) Expr {
	if !is_nested {
		return parse_num(expr_str)
	}
	return FloatExpr{value: 3.14}
}
