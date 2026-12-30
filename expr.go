package main

import (
	"strconv"
	"strings"
)

type Expr interface {
	Eval() float64
}

type FloatExpr struct {
	value float64
}

func (expr FloatExpr) Eval() float64 {
	return expr.value
}

type SumExpr struct {
	value_exprs []Expr
}

func (expr SumExpr) Eval() float64 {
	result := expr.value_exprs[0].Eval()

	for _, value_expr := range expr.value_exprs[1:] {
		result += value_expr.Eval()
	}

	return result
}

type ProductExpr struct {
	value_exprs []Expr
}

func (expr ProductExpr) Eval() float64 {
	result := expr.value_exprs[0].Eval()

	for _, value_expr := range expr.value_exprs[1:] {
		result *= value_expr.Eval()
	}

	return result
}

func parse_expr(expr_str string) Expr {
	if strings.HasPrefix(expr_str, "(") {
		parts, _ := parse_parts(expr_str)
		if parts[0] == "+" || parts[0] == "*" {
			value_exprs := make([]Expr, 0, len(parts)-1)
			for _, part := range parts[1:] {
				value_expr := parse_expr(part)
				value_exprs = append(value_exprs, value_expr)
			}
			if parts[0] == "+" {
				return SumExpr{value_exprs: value_exprs}
			}
			return ProductExpr{value_exprs: value_exprs}
		}
	}
	expr_float, _ := strconv.ParseFloat(expr_str, 64)
	return FloatExpr{value: expr_float}
}
