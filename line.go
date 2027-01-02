package main

import (
	"errors"
	"strings"
)

type Line interface {
	Eval(funcs map[string]Function, current_func string) error
}

type Function struct {
	name        string
	inner_lines []Line
	vars        map[string]Expr
}

type DeclareFuncLine struct {
	name        string
	inner_lines []Line
}

type SumLine struct {
	exprs   []Expr
	out_var string
}

func (line SumLine) Eval(funcs map[string]Function, current_func string) error {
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
		funcs[current_func].vars[line.out_var] = IntExpr{value: int_sum}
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
		funcs[current_func].vars[line.out_var] = FloatExpr{value: float_sum}
		return nil
	default:
		return errors.New("bad type")
	}
}

type ProductLine struct {
	exprs   []Expr
	out_var string
}

func (line ProductLine) Eval(funcs map[string]Function, current_func string) error {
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
		funcs[current_func].vars[line.out_var] = IntExpr{value: int_product}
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
		funcs[current_func].vars[line.out_var] = FloatExpr{value: float_product}
		return nil
	default:
		return errors.New("bad type")
	}
}

type ConditionLine struct {
	condition   Expr
	true_lines  []Line
	false_lines []Line
}

func (line ConditionLine) Eval(vars map[string]Expr) error {
	bool_expr, is_bool := line.condition.Eval(vars).(BoolExpr)
	if !is_bool {
		return errors.New("bad type")
	}

	if bool_expr.value {
		for _, true_line := range line.true_lines {
			true_line.Eval(vars)
		}
	} else {
		for _, false_line := range line.false_lines {
			false_line.Eval(vars)
		}
	}
	return nil
}

type LoopLine struct {
	max_count   int
	condition   Expr
	inner_lines []Line
}

func (line LoopLine) Eval(vars map[string]Expr) error {
	for range line.max_count {

		bool_expr, is_bool := line.condition.Eval(vars).(BoolExpr)
		if !is_bool {
			return errors.New("bad type")
		}

		if bool_expr.value {
			return nil
		}

		for _, inner_line := range line.inner_lines {
			inner_line.Eval(vars)
		}
	}
	return nil
}

func parse_line(line string) {
	parts := strings.Fields(line)

	switch parts[0] {

	}

}
