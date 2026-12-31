package main

import (
	"errors"
	"strings"
)

type Line interface {
	Eval(vars map[string]Expr) error
}

type SumLine struct {
	exprs   []Expr
	out_var string
}

func (line SumLine) Eval(vars map[string]Expr) error {
	if len(line.exprs) == 0 {
		return errors.New("empty exprs")
	}

	switch line.exprs[0].(type) {
	case IntExpr:
		int_sum := 0
		for _, expr := range line.exprs {
			int_expr, is_int := expr.(IntExpr)
			if is_int {
				int_sum += int_expr.value
			} else {
				return errors.New("bad type")
			}
		}
		vars[line.out_var] = IntExpr{value: int_sum}
		return nil
	case FloatExpr:
		float_sum := 0.0
		for _, expr := range line.exprs {
			float_expr, is_float := expr.(FloatExpr)
			if is_float {
				float_sum += float_expr.value
			} else {
				return errors.New("bad type")
			}
		}
		vars[line.out_var] = FloatExpr{value: float_sum}
		return nil
	default:
		return errors.New("bad type")
	}
}

type ProductLine struct {
	exprs   []Expr
	out_var string
}

func (line ProductLine) Eval(vars map[string]Expr) error {
	if len(line.exprs) == 0 {
		return errors.New("empty exprs")
	}

	switch line.exprs[0].(type) {
	case IntExpr:
		int_product := 1
		for _, expr := range line.exprs {
			int_expr, is_int := expr.(IntExpr)
			if is_int {
				int_product *= int_expr.value
			} else {
				return errors.New("bad type")
			}
		}
		vars[line.out_var] = IntExpr{value: int_product}
		return nil
	case FloatExpr:
		float_product := 1.0
		for _, expr := range line.exprs {
			float_expr, is_float := expr.(FloatExpr)
			if is_float {
				float_product *= float_expr.value
			} else {
				return errors.New("bad type")
			}
		}
		vars[line.out_var] = FloatExpr{value: float_product}
		return nil
	default:
		return errors.New("bad type")
	}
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
